package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const (
	mcpProtocolVersion = "2025-03-26"
	version            = "dev"
)

type mcpRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type mcpResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *mcpError       `json:"error,omitempty"`
}

type mcpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type mcpToolResult struct {
	Content []map[string]string `json:"content"`
	IsError bool                `json:"isError,omitempty"`
}

func (a *app) serveMCP(args []string) error {
	allowAuth := false
	for _, arg := range args {
		switch arg {
		case "--allow-auth":
			allowAuth = true
		default:
			return fmt.Errorf("unknown MCP option %q (supported: --allow-auth)", arg)
		}
	}

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 4096), 4*1024*1024)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	for scanner.Scan() {
		var request mcpRequest
		if err := json.Unmarshal(scanner.Bytes(), &request); err != nil {
			if err := writeMCP(writer, mcpResponse{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &mcpError{Code: -32700, Message: "parse error"}}); err != nil {
				return err
			}
			continue
		}
		if request.Method == "notifications/initialized" || request.Method == "notifications/cancelled" {
			continue
		}
		response := a.handleMCP(request, allowAuth)
		if len(request.ID) == 0 || string(request.ID) == "null" {
			continue
		}
		if err := writeMCP(writer, response); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func writeMCP(writer *bufio.Writer, response mcpResponse) error {
	if err := json.NewEncoder(writer).Encode(response); err != nil {
		return err
	}
	return writer.Flush()
}

func (a *app) handleMCP(request mcpRequest, allowAuth bool) mcpResponse {
	response := mcpResponse{JSONRPC: "2.0", ID: request.ID}
	switch request.Method {
	case "initialize":
		response.Result = map[string]any{
			"protocolVersion": mcpProtocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]string{"name": "awsp", "version": version},
			"instructions":    "Use awsp.profiles.list and awsp.profile.status to inspect local AWS profiles. awsp.profile.prepare returns only non-secret environment values for a child command. SSO login is available only when the server is started with --allow-auth. This server cannot change the environment of its MCP client.",
		}
	case "ping":
		response.Result = map[string]any{}
	case "tools/list":
		response.Result = map[string]any{"tools": awspMCPTools(allowAuth)}
	case "tools/call":
		var params struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(request.Params, &params); err != nil {
			response.Error = &mcpError{Code: -32602, Message: "invalid tool call parameters"}
			return response
		}
		result, err := a.callMCPTool(params.Name, params.Arguments, allowAuth)
		if err != nil {
			response.Result = mcpToolResult{IsError: true, Content: []map[string]string{{"type": "text", "text": err.Error()}}}
		} else {
			encoded, marshalErr := json.Marshal(result)
			if marshalErr != nil {
				response.Result = mcpToolResult{IsError: true, Content: []map[string]string{{"type": "text", "text": marshalErr.Error()}}}
			} else {
				response.Result = mcpToolResult{Content: []map[string]string{{"type": "text", "text": string(encoded)}}}
			}
		}
	default:
		response.Error = &mcpError{Code: -32601, Message: "method not found: " + request.Method}
	}
	return response
}

func awspMCPTools(allowAuth bool) []map[string]any {
	tools := []map[string]any{
		{"name": "awsp.profiles.list", "description": "List configured AWS profiles with their region and whether SSO is configured. No credentials or secret values are returned.", "inputSchema": awspObjectSchema(nil), "annotations": awspReadOnlyAnnotations(false)},
		{"name": "awsp.profile.status", "description": "Check whether the current AWS profile can authenticate with AWS STS. Returns no account ID or ARN.", "inputSchema": awspObjectSchema(nil), "annotations": awspReadOnlyAnnotations(true)},
		{"name": "awsp.profile.prepare", "description": "Resolve a profile into non-secret AWS_PROFILE and region environment values for a child command. Does not change the MCP client's shell.", "inputSchema": awspObjectSchema(map[string]any{"profile": awspStringSchema("Configured AWS profile name.")}, "profile"), "annotations": awspReadOnlyAnnotations(false)},
	}
	if allowAuth {
		tools = append(tools, map[string]any{
			"name":        "awsp.profile.login",
			"description": "Start AWS SSO login for a configured profile. Opens the local browser when required and updates the local AWS SSO cache.",
			"inputSchema": awspObjectSchema(map[string]any{"profile": awspStringSchema("Configured SSO profile name.")}, "profile"),
			"annotations": map[string]bool{"readOnlyHint": false, "destructiveHint": false, "idempotentHint": false, "openWorldHint": true},
		})
	}
	return tools
}

func awspReadOnlyAnnotations(openWorld bool) map[string]bool {
	return map[string]bool{"readOnlyHint": true, "destructiveHint": false, "idempotentHint": true, "openWorldHint": openWorld}
}

func awspObjectSchema(properties map[string]any, required ...string) map[string]any {
	if properties == nil {
		properties = map[string]any{}
	}
	schema := map[string]any{"type": "object", "properties": properties, "additionalProperties": false}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func awspStringSchema(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

func (a *app) callMCPTool(name string, args map[string]any, allowAuth bool) (any, error) {
	switch name {
	case "awsp.profiles.list":
		profiles, err := a.profileNames()
		if err != nil {
			return nil, err
		}
		items := make([]map[string]any, 0, len(profiles))
		for _, profile := range profiles {
			region, _ := a.awsQuiet("configure", "get", "region", "--profile", profile)
			items = append(items, map[string]any{
				"name":          profile,
				"region":        strings.TrimSpace(string(region)),
				"ssoConfigured": a.hasSSO(profile),
			})
		}
		return map[string]any{"profiles": items}, nil
	case "awsp.profile.status":
		profile := strings.TrimSpace(os.Getenv("AWS_PROFILE"))
		if profile == "" {
			profile = "default"
		}
		_, err := a.awsQuiet("sts", "get-caller-identity", "--query", "Arn", "--output", "text")
		return map[string]any{"profile": profile, "authenticated": err == nil}, nil
	case "awsp.profile.prepare":
		profile, err := awspRequiredString(args, "profile")
		if err != nil {
			return nil, err
		}
		profiles, err := a.profileNames()
		if err != nil {
			return nil, err
		}
		if !containsString(profiles, profile) {
			return nil, fmt.Errorf("profile not found: %s", profile)
		}
		region, _ := a.awsQuiet("configure", "get", "region", "--profile", profile)
		values := map[string]string{"AWS_PROFILE": profile}
		unset := []string{}
		if value := strings.TrimSpace(string(region)); value != "" {
			values["AWS_REGION"] = value
			values["AWS_DEFAULT_REGION"] = value
		} else {
			unset = []string{"AWS_REGION", "AWS_DEFAULT_REGION"}
		}
		return map[string]any{"profile": profile, "environment": values, "unset": unset}, nil
	case "awsp.profile.login":
		if !allowAuth {
			return nil, errors.New("SSO login is disabled; start the server with --allow-auth to enable it")
		}
		profile, err := awspRequiredString(args, "profile")
		if err != nil {
			return nil, err
		}
		profiles, err := a.profileNames()
		if err != nil {
			return nil, err
		}
		if !containsString(profiles, profile) {
			return nil, fmt.Errorf("profile not found: %s", profile)
		}
		if !a.hasSSO(profile) {
			return nil, fmt.Errorf("profile %q does not have SSO configured", profile)
		}
		cmd := exec.Command(a.awsPath, "sso", "login", "--profile", profile)
		cmd.Env, cmd.Stdout, cmd.Stderr = a.environment, a.stderr, a.stderr
		if err := cmd.Run(); err != nil {
			return nil, fmt.Errorf("AWS SSO login failed for %q", profile)
		}
		return map[string]any{"profile": profile, "authenticated": true}, nil
	default:
		return nil, fmt.Errorf("unknown tool %q", name)
	}
}

func awspRequiredString(args map[string]any, key string) (string, error) {
	value, ok := args[key].(string)
	value = strings.TrimSpace(value)
	if !ok || value == "" {
		return "", fmt.Errorf("%s is required", key)
	}
	return value, nil
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
