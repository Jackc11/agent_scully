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

type ToolCall struct {
	ID       string           `json:"id,omitempty"`
	Type     string           `json:"type,omitempty"`
	Function ToolCallFunction `json:"function"`
}

type ToolCallFunction struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

type fileToolArgs struct {
	Filepath string `json:"filepath"`
	Content  string `json:"content,omitempty"`
}

func ReadFile(filepath string) (string, error) {
	fileData, err := os.ReadFile(filepath)
	return string(fileData), err
}

func WriteFile(filepath, content string) error {
	err := os.WriteFile(filepath, []byte(content[:]), 0644)
	return err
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
