package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

type app struct {
	awsPath     string
	shellOutput string
	stdout      io.Writer
	stderr      io.Writer
	environment []string
}

func main() {
	a := &app{stdout: os.Stdout, stderr: os.Stderr, environment: os.Environ()}
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "--shell-output" {
		a.shellOutput = "bash"
		args = args[1:]
	} else if len(args) > 0 && strings.HasPrefix(args[0], "--shell-output=") {
		a.shellOutput = strings.TrimPrefix(args[0], "--shell-output=")
		args = args[1:]
		if a.shellOutput != "bash" && a.shellOutput != "powershell" {
			fmt.Fprintf(os.Stderr, "awsp: unsupported shell output %q (use bash or powershell)\n", a.shellOutput)
			os.Exit(2)
		}
	}
	if err := a.run(args); err != nil {
		fmt.Fprintf(a.stderr, "awsp: %v\n", err)
		os.Exit(1)
	}
}

func (a *app) run(args []string) error {
	command, rest := "select", args
	if len(args) > 0 {
		command, rest = args[0], args[1:]
	}
	if command == "help" || command == "-h" || command == "--help" {
		usage(a.stdout)
		return nil
	}
	if command == "agent" {
		if len(rest) == 0 {
			return errors.New("usage: awsp agent setup|remove [--codex] [--claude] [--dry-run]")
		}
		switch rest[0] {
		case "setup":
			return setupAgentClients(rest[1:])
		case "remove":
			return removeAgentClients(rest[1:])
		default:
			return errors.New("usage: awsp agent setup|remove [--codex] [--claude] [--dry-run]")
		}
	}

	path, err := exec.LookPath("aws")
	if err != nil {
		return errors.New("AWS CLI (aws) was not found in PATH")
	}
	a.awsPath = path

	switch command {
	case "select":
		profile, err := a.selectProfile()
		if err != nil {
			return err
		}
		return a.switchProfile(profile)
	case "use":
		if len(rest) == 0 || strings.TrimSpace(rest[0]) == "" {
			return errors.New("usage: awsp use <profile>")
		}
		return a.switchProfile(rest[0])
	case "list":
		out, err := a.aws("configure", "list-profiles")
		if err != nil {
			return err
		}
		_, err = a.stdout.Write(out)
		return err
	case "status":
		return a.status()
	case "login":
		profile := ""
		if len(rest) > 0 {
			profile = rest[0]
		} else {
			profile = os.Getenv("AWS_PROFILE")
		}
		if profile == "" {
			return errors.New("usage: awsp login <profile> (or set AWS_PROFILE first)")
		}
		return a.awsToTerminal("sso", "login", "--profile", profile)
	case "logout":
		if err := a.awsToTerminal("sso", "logout"); err != nil {
			return err
		}
		return a.emitClear()
	case "mcp":
		return a.serveMCP(rest)
	case "clear":
		return a.emitClear()
	default:
		return fmt.Errorf("unknown command: %s (try: awsp help)", command)
	}
}

func (a *app) aws(args ...string) ([]byte, error) {
	return a.awsCapture(true, args...)
}

func (a *app) awsQuiet(args ...string) ([]byte, error) {
	return a.awsCapture(false, args...)
}

func (a *app) awsCapture(reportError bool, args ...string) ([]byte, error) {
	cmd := exec.Command(a.awsPath, args...)
	cmd.Env = a.environment
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if reportError && stderr.Len() > 0 {
			_, _ = a.stderr.Write(stderr.Bytes())
		}
		return nil, err
	}
	return out, nil
}

func (a *app) awsToTerminal(args ...string) error {
	cmd := exec.Command(a.awsPath, args...)
	cmd.Env, cmd.Stdin, cmd.Stdout, cmd.Stderr = a.environment, os.Stdin, a.stderr, a.stderr
	return cmd.Run()
}

func (a *app) profileNames() ([]string, error) {
	out, err := a.aws("configure", "list-profiles")
	if err != nil {
		return nil, err
	}
	var profiles []string
	for _, line := range strings.Split(string(out), "\n") {
		if profile := strings.TrimSpace(line); profile != "" {
			profiles = append(profiles, profile)
		}
	}
	return profiles, nil
}

func (a *app) selectProfile() (string, error) {
	profiles, err := a.profileNames()
	if err != nil {
		return "", err
	}
	if len(profiles) == 0 {
		return "", errors.New("no AWS profiles are configured")
	}
	fzf, err := exec.LookPath("fzf")
	if err != nil {
		return "", errors.New("fzf was not found. Use: awsp use <profile>")
	}
	cmd := exec.Command(fzf,
		"--prompt=  ", "--header=AWS Profile Switcher", "--header-first",
		"--layout=reverse", "--height=~40%", "--min-height=10", "--border=rounded",
		"--border-label= awsp ", "--padding=1", "--margin=1", "--pointer=>",
		"--color=header:cyan:bold,border:cyan,label:cyan:bold,pointer:cyan:bold,prompt:cyan",
	)
	cmd.Stdin = strings.NewReader(strings.Join(profiles, "\n") + "\n")
	cmd.Stderr = a.stderr
	var selected bytes.Buffer
	cmd.Stdout = &selected
	if err := cmd.Run(); err != nil {
		return "", errors.New("no profile selected")
	}
	profile := strings.TrimSpace(selected.String())
	if profile == "" {
		return "", errors.New("no profile selected")
	}
	return profile, nil
}

func (a *app) switchProfile(profile string) error {
	profiles, err := a.profileNames()
	if err != nil {
		return err
	}
	found := false
	for _, candidate := range profiles {
		if candidate == profile {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("profile not found: %s", profile)
	}
	region, _ := a.awsQuiet("configure", "get", "region", "--profile", profile)
	region = bytes.TrimSpace(region)
	if _, err := a.awsQuiet("sts", "get-caller-identity", "--profile", profile, "--query", "Arn", "--output", "text"); err != nil {
		if !a.hasSSO(profile) {
			return fmt.Errorf("credentials not ready for %q", profile)
		}
		fmt.Fprintf(a.stderr, "SSO session missing or expired. Logging in to %s...\n", profile)
		if err := a.awsToTerminal("sso", "login", "--profile", profile); err != nil {
			return err
		}
		if _, err := a.awsQuiet("sts", "get-caller-identity", "--profile", profile, "--query", "Arn", "--output", "text"); err != nil {
			return fmt.Errorf("AWS STS authentication failed for profile %q", profile)
		}
	}
	if err := a.emitProfile(profile, string(region)); err != nil {
		return err
	}
	if a.shellOutput != "" {
		fmt.Fprintf(a.stderr, "Switched to AWS profile: %s\n", profile)
	} else {
		fmt.Fprintf(a.stderr, "Profile selected: %s\n", profile)
		fmt.Fprintf(a.stderr, "To update this shell, source the awsp shell integration or run: eval \"$(awsp use %s)\"\n", shellQuote(profile))
	}
	return nil
}

func (a *app) hasSSO(profile string) bool {
	for _, key := range []string{"sso_start_url", "sso_session"} {
		value, err := a.awsQuiet("configure", "get", key, "--profile", profile)
		if err == nil && strings.TrimSpace(string(value)) != "" {
			return true
		}
	}
	return false
}

func (a *app) status() error {
	profile := os.Getenv("AWS_PROFILE")
	if profile == "" {
		fmt.Fprintln(a.stdout, "Current profile: default")
	} else {
		fmt.Fprintf(a.stdout, "Current profile: %s\n", profile)
	}
	out, err := a.awsQuiet("sts", "get-caller-identity", "--query", "Arn", "--output", "text")
	if err != nil {
		fmt.Fprintln(a.stdout, "STS: not authenticated (token missing/expired or profile invalid).")
		return errors.New("AWS STS authentication check failed")
	}
	fmt.Fprintf(a.stdout, "STS: authenticated as %s\n", strings.TrimSpace(string(out)))
	return nil
}

func (a *app) emitProfile(profile, region string) error {
	if a.shellOutput == "powershell" {
		if err := emitPowerShellSet(a.stdout, "AWS_PROFILE", profile); err != nil {
			return err
		}
		if region == "" {
			_, err := fmt.Fprintln(a.stdout, "Remove-Item Env:AWS_REGION, Env:AWS_DEFAULT_REGION -ErrorAction SilentlyContinue")
			return err
		}
		if err := emitPowerShellSet(a.stdout, "AWS_REGION", region); err != nil {
			return err
		}
		return emitPowerShellSet(a.stdout, "AWS_DEFAULT_REGION", region)
	}
	if err := emitExport(a.stdout, "AWS_PROFILE", profile); err != nil {
		return err
	}
	if region == "" {
		_, err := fmt.Fprintln(a.stdout, "unset AWS_REGION AWS_DEFAULT_REGION")
		return err
	}
	if err := emitExport(a.stdout, "AWS_REGION", region); err != nil {
		return err
	}
	return emitExport(a.stdout, "AWS_DEFAULT_REGION", region)
}

func (a *app) emitClear() error {
	statement := "unset AWS_PROFILE AWS_REGION AWS_DEFAULT_REGION"
	if a.shellOutput == "powershell" {
		statement = "Remove-Item Env:AWS_PROFILE, Env:AWS_REGION, Env:AWS_DEFAULT_REGION -ErrorAction SilentlyContinue"
	}
	if _, err := fmt.Fprintln(a.stdout, statement); err != nil {
		return err
	}
	if a.shellOutput == "" {
		fmt.Fprintln(a.stderr, "AWS profile cleared in this process; use the shell integration to clear the current shell.")
	}
	return nil
}

func emitExport(w io.Writer, name, value string) error {
	_, err := fmt.Fprintf(w, "export %s=%s\n", name, shellQuote(value))
	return err
}

func emitPowerShellSet(w io.Writer, name, value string) error {
	quoted := "'" + strings.ReplaceAll(value, "'", "''") + "'"
	_, err := fmt.Fprintf(w, "$env:%s = %s\n", name, quoted)
	return err
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}

func usage(w io.Writer) {
	fmt.Fprintln(w, `Usage:
  awsp                          Choose a profile with fzf
  awsp use <profile>            Switch to a specific profile
  awsp list                     List configured profiles
  awsp status                   Show current profile and STS auth status
  awsp login [profile]          Start SSO login for a profile
  awsp logout                   Log out of all AWS SSO sessions
  awsp clear                    Clear AWS_PROFILE and region variables
  awsp mcp [--allow-auth]       Start the MCP server (SSO login is opt-in)
  awsp agent setup [options]    Register the read-only MCP globally for Codex/Claude
  awsp agent remove [options]   Remove the MCP and managed global instructions
  awsp help                     Show this help

Run scripts/install.sh to configure shell integration; use awsp agent setup to register the global MCP.

Without shell integration, apply a switch with:
  eval "$(awsp use <profile>)"

AWS profile configuration and credentials stay in the AWS CLI config files.`)
}
