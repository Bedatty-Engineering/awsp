package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	awspInstructionsStart = "<!-- awsp:agent-instructions:start -->"
	awspInstructionsEnd   = "<!-- awsp:agent-instructions:end -->"
)

type agentClient struct {
	name string
	bin  string
}

func setupAgentClients(args []string) error {
	selected := map[string]bool{}
	dryRun, explicit := false, false
	for _, arg := range args {
		switch arg {
		case "--help", "-h":
			fmt.Fprintln(os.Stdout, "Usage: awsp agent setup [--codex] [--claude] [--dry-run]")
			return nil
		case "--codex":
			selected["codex"], explicit = true, true
		case "--claude":
			selected["claude"], explicit = true, true
		case "--dry-run":
			dryRun = true
		default:
			return fmt.Errorf("unknown agent setup option %q (try: awsp agent setup --help)", arg)
		}
	}
	if !explicit {
		for _, name := range []string{"codex", "claude"} {
			if _, err := exec.LookPath(name); err == nil {
				selected[name] = true
			}
		}
	}
	if len(selected) == 0 {
		return errors.New("no supported AI agent CLI found; install Codex or Claude Code, or select one with --codex/--claude")
	}

	clients := make([]agentClient, 0, len(selected))
	for _, name := range []string{"codex", "claude"} {
		if !selected[name] {
			continue
		}
		bin, err := exec.LookPath(name)
		if err != nil {
			return fmt.Errorf("%s was selected but is not installed or not on PATH", name)
		}
		clients = append(clients, agentClient{name: name, bin: bin})
	}

	if dryRun {
		fmt.Println("AI agent setup preview (no files or agent settings will be changed)")
	} else {
		fmt.Println("Connecting AI agents to awsp")
	}
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find awsp executable: %w", err)
	}
	executable, err = filepath.Abs(executable)
	if err != nil {
		return fmt.Errorf("resolve awsp executable: %w", err)
	}
	for _, client := range clients {
		if err := registerProviderMCP(client, "awsp", []string{executable, "mcp"}, dryRun); err != nil {
			return err
		}
		path, err := agentInstructionsFile(client.name)
		if err != nil {
			return err
		}
		if dryRun {
			fmt.Printf("  %s instructions: would add or update %s\n", client.name, path)
			continue
		}
		if err := updateAgentInstructions(path, awspInstructions()); err != nil {
			return fmt.Errorf("update %s agent instructions: %w", client.name, err)
		}
		fmt.Printf("  %s instructions: updated %s\n", client.name, path)
	}
	if !dryRun {
		fmt.Println("\nSSO login remains disabled in the MCP. Restart the agent client to load awsp.")
	}
	return nil
}

func removeAgentClients(args []string) error {
	clients, dryRun, err := selectedAgentClients(args, "awsp agent remove")
	if err != nil {
		return err
	}
	for _, client := range clients {
		output, err := exec.Command(client.bin, "mcp", "get", "awsp").CombinedOutput()
		if err == nil {
			if dryRun {
				fmt.Printf("  %s: would remove MCP server awsp\n", client.name)
			} else {
				output, err = exec.Command(client.bin, "mcp", "remove", "awsp").CombinedOutput()
				if err != nil {
					return fmt.Errorf("remove awsp MCP from %s: %w: %s", client.name, err, strings.TrimSpace(string(output)))
				}
				fmt.Printf("  %s: removed MCP server awsp\n", client.name)
			}
		} else if !strings.Contains(strings.ToLower(string(output)), "no mcp server named") && !strings.Contains(strings.ToLower(string(output)), "not found") {
			return fmt.Errorf("inspect %s MCP settings for awsp: %w: %s", client.name, err, strings.TrimSpace(string(output)))
		}
		path, err := agentInstructionsFile(client.name)
		if err != nil {
			return err
		}
		if dryRun {
			fmt.Printf("  %s instructions: would remove managed awsp section from %s\n", client.name, path)
			continue
		}
		if err := removeAgentInstructions(path, awspInstructionsStart, awspInstructionsEnd); err != nil {
			return fmt.Errorf("remove %s agent instructions: %w", client.name, err)
		}
	}
	return nil
}

func selectedAgentClients(args []string, usage string) ([]agentClient, bool, error) {
	selected := map[string]bool{}
	dryRun, explicit := false, false
	for _, arg := range args {
		switch arg {
		case "--help", "-h":
			fmt.Fprintf(os.Stdout, "Usage: %s [--codex] [--claude] [--dry-run]\n", usage)
			return nil, false, nil
		case "--codex":
			selected["codex"], explicit = true, true
		case "--claude":
			selected["claude"], explicit = true, true
		case "--dry-run":
			dryRun = true
		default:
			return nil, false, fmt.Errorf("unknown agent option %q", arg)
		}
	}
	if !explicit {
		for _, name := range []string{"codex", "claude"} {
			if _, err := exec.LookPath(name); err == nil {
				selected[name] = true
			}
		}
	}
	clients := make([]agentClient, 0, len(selected))
	for _, name := range []string{"codex", "claude"} {
		if !selected[name] {
			continue
		}
		bin, err := exec.LookPath(name)
		if err != nil {
			return nil, false, fmt.Errorf("%s was selected but is not installed or not on PATH", name)
		}
		clients = append(clients, agentClient{name: name, bin: bin})
	}
	return clients, dryRun, nil
}

func registerProviderMCP(client agentClient, name string, command []string, dryRun bool) error {
	output, err := exec.Command(client.bin, "mcp", "get", name).CombinedOutput()
	if err == nil {
		fmt.Printf("  %s: MCP server %q already exists; left unchanged\n", client.name, name)
		return nil
	}
	message := strings.ToLower(string(output))
	if !strings.Contains(message, "no mcp server named") && !strings.Contains(message, "not found") {
		return fmt.Errorf("inspect %s MCP settings for %q: %w: %s", client.name, name, err, strings.TrimSpace(string(output)))
	}
	var addArgs []string
	switch client.name {
	case "codex":
		addArgs = append([]string{"mcp", "add", name, "--"}, command...)
	case "claude":
		addArgs = append([]string{"mcp", "add", "--transport", "stdio", "--scope", "user", name, "--"}, command...)
	default:
		return fmt.Errorf("unsupported agent client %q", client.name)
	}
	if dryRun {
		fmt.Printf("  %s: would run %s %q\n", client.name, client.bin, addArgs)
		return nil
	}
	output, err = exec.Command(client.bin, addArgs...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("register MCP server %q with %s: %w: %s", name, client.name, err, strings.TrimSpace(string(output)))
	}
	fmt.Printf("  %s: MCP server %q registered at user scope\n", client.name, name)
	return nil
}

func agentInstructionsFile(client string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	switch client {
	case "codex":
		return filepath.Join(home, ".codex", "AGENTS.md"), nil
	case "claude":
		return filepath.Join(home, ".claude", "CLAUDE.md"), nil
	default:
		return "", fmt.Errorf("unsupported agent client %q", client)
	}
}

func awspInstructions() string {
	return awspInstructionsStart + `
## awsp AWS profile manager

- Use the ` + "`awsp.profiles.list`" + ` MCP tool to inspect configured AWS profiles and their regions. Do not print credential values.
- Use ` + "`awsp.profile.status`" + ` to check the current profile's authentication state.
- Use ` + "`awsp.profile.prepare`" + ` to resolve a chosen profile into non-secret environment values for a child process.
- SSO login is an authentication action. Ask the user before running ` + "`awsp login`" + ` or ` + "`aws sso login`" + `; the default MCP does not expose login.
- ` + "`awsp`" + ` cannot change the environment of its parent shell. Use ` + "`ctx`" + ` when a prepared environment should include AWS and other project settings.
` + awspInstructionsEnd
}

func updateAgentInstructions(path, block string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	contents, err := os.ReadFile(path)
	mode := os.FileMode(0600)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if err == nil {
		if info, statErr := os.Stat(path); statErr == nil {
			mode = info.Mode().Perm()
		}
	}
	updated, err := replaceAgentInstructions(string(contents), block, awspInstructionsStart, awspInstructionsEnd)
	if err != nil {
		return err
	}
	if updated == string(contents) {
		return nil
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".awsp-instructions-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if _, err := tmp.WriteString(updated); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpPath, path)
}

func replaceAgentInstructions(contents, block, startMarker, endMarker string) (string, error) {
	start := strings.Index(contents, startMarker)
	end := strings.Index(contents, endMarker)
	if (start == -1) != (end == -1) || (start != -1 && end < start) {
		return "", errors.New("managed agent instruction markers are incomplete or out of order; edit the file manually")
	}
	if start >= 0 {
		end += len(endMarker)
		return contents[:start] + block + contents[end:], nil
	}
	if contents == "" {
		return block + "\n", nil
	}
	separator := "\n"
	if !strings.HasSuffix(contents, "\n") {
		separator = "\n\n"
	}
	return contents + separator + block + "\n", nil
}

func removeAgentInstructions(path, startMarker, endMarker string) error {
	contents, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	start := strings.Index(string(contents), startMarker)
	end := strings.Index(string(contents), endMarker)
	if (start == -1) != (end == -1) || (start != -1 && end < start) {
		return errors.New("managed agent instruction markers are incomplete or out of order; edit the file manually")
	}
	if start < 0 {
		return nil
	}
	end += len(endMarker)
	left, right := string(contents[:start]), string(contents[end:])
	left = strings.TrimRight(left, "\r\n")
	right = strings.TrimLeft(right, "\r\n")
	updated := left
	if left != "" && right != "" {
		updated += "\n\n"
	}
	updated += right
	if updated != "" {
		updated += "\n"
	}
	return os.WriteFile(path, []byte(updated), 0600)
}
