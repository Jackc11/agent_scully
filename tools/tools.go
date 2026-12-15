package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"
)

type FunctionCall struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

type ToolCall struct {
	ID       string       `json:"id,omitempty"`
	Type     string       `json:"type,omitempty"`
	Function FunctionCall `json:"function"`
}

type ToolDefinition struct {
	Type     string             `json:"type"`
	Function FunctionDefinition `json:"function"`
}

type FunctionDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

func (fc FunctionCall) ParsedArguments() map[string]interface{} {
	var args map[string]interface{}
	if len(fc.Arguments) == 0 {
		return args
	}
	if fc.Arguments[0] == '"' {
		var unquoted string
		if err := json.Unmarshal(fc.Arguments, &unquoted); err == nil {
			_ = json.Unmarshal([]byte(unquoted), &args)
			return args
		}
	}
	_ = json.Unmarshal(fc.Arguments, &args)
	return args
}

func ReadFile(filepath string) (string, error) {
	fileData, err := os.ReadFile(filepath)
	return string(fileData), err
}

func WriteFile(filepath, content string) error {
	return os.WriteFile(filepath, []byte(content), 0644)
}

func RunShell(command string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd", "/C", command)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", command)
	}

	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return string(out), fmt.Errorf("command timed out after 30s")
	}
	return string(out), err
}
