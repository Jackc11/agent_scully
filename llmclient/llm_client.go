package llmclient

import (
	"agent_scully/tools"
	"agent_scully/utils"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

var DefaultTools = []map[string]any{
	{
		"type": "function",
		"function": map[string]any{
			"name":        "read_file",
			"description": "Read the contents of a file at the given filepath.",
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"filepath": map[string]any{
						"type":        "string",
						"description": "Path to the file to read",
					},
				},
				"required": []string{"filepath"},
			},
		},
	},
	{
		"type": "function",
		"function": map[string]any{
			"name":        "write_file",
			"description": "Write or overwrite content to a file at the given filepath.",
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"filepath": map[string]any{
						"type":        "string",
						"description": "Path to the file to write",
					},
					"content": map[string]any{
						"type":        "string",
						"description": "Full content to write into the file",
					},
				},
				"required": []string{"filepath", "content"},
			},
		},
	},
	{
		"type": "function",
		"function": map[string]any{
			"name":        "run_shell",
			"description": "Execute a shell command on the host system and return its stdout and stderr.",
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"command": map[string]any{
						"type":        "string",
						"description": "The shell command to run (e.g., 'ls -l')",
					},
				},
				"required": []string{"command"},
			},
		},
	},
}

type Message struct {
	Role       string           `json:"role"`
	Content    string           `json:"content"`
	ToolCalls  []tools.ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string           `json:"tool_call_id,omitempty"`
}

func BuildRequestPayload(conf *utils.Config, messages []Message) ([]byte, error) {
	payload := map[string]any{
		"model":    conf.LLM.Model,
		"messages": messages,
		"tools":    DefaultTools,
		"stream":   false,
	}

	return json.Marshal(payload)
}

type ChatResponse struct {
	Message *Message `json:"message,omitempty"`
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices,omitempty"`
}

type toolArgs struct {
	Filepath string `json:"filepath,omitempty"`
	Content  string `json:"content,omitempty"`
	Command  string `json:"command,omitempty"`
}

type ApprovalFunc func(title, preview string) bool

type LLMClient struct {
	config     *utils.Config
	prompts    []Message
	httpClient *http.Client
	OnApproval ApprovalFunc
}

func CreateLLMClient(config *utils.Config) *LLMClient {
	return &LLMClient{
		config:     config,
		httpClient: &http.Client{
			// Timeout: 60 * time.Second,
		},
	}
}

func (c *LLMClient) SendChatRequest(body []byte) ([]byte, error) {
	req, err := http.NewRequest(http.MethodPost, c.config.LLM.URL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	if c.config.LLM.APIToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.config.LLM.APIToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	res, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("API error (%d): %s", resp.StatusCode, string(res))
	}

	return res, nil
}

func (c *LLMClient) SendPrompt(prompt string) (string, error) {
	c.prompts = append(c.prompts, Message{Role: "user", Content: prompt})

	for {
		body, err := BuildRequestPayload(c.config, c.prompts)
		if err != nil {
			return "", err
		}

		res, err := c.SendChatRequest(body)
		if err != nil {
			return "", err
		}

		reply, err := ExtractAssistantMessage(res)
		if err != nil {
			return "", err
		}

		if reply.Role == "" {
			reply.Role = "assistant"
		}

		c.prompts = append(c.prompts, reply)

		if len(reply.ToolCalls) == 0 {
			return reply.Content, nil
		}

		for _, tc := range reply.ToolCalls {
			toolResult := c.executeTool(tc)
			c.prompts = append(c.prompts, Message{
				Role:       "tool",
				Content:    toolResult,
				ToolCallID: tc.ID,
			})
		}
	}
}

func (c *LLMClient) ClearBuffer() {
	clear(c.prompts)
	c.prompts = c.prompts[:0]
}

func ExtractAssistantMessage(rawResp []byte) (Message, error) {
	var parsed ChatResponse
	if err := json.Unmarshal(rawResp, &parsed); err != nil {
		return Message{}, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(parsed.Choices) > 0 {
		return parsed.Choices[0].Message, nil
	}

	if parsed.Message != nil {
		return *parsed.Message, nil
	}

	return Message{}, fmt.Errorf("no assistant message found in response: %s", string(rawResp))
}

func (c *LLMClient) executeTool(tc tools.ToolCall) string {
	var args toolArgs
	raw := tc.Function.Arguments

	var unquoted string
	if err := json.Unmarshal(raw, &unquoted); err == nil {
		raw = []byte(unquoted)
	}

	if err := json.Unmarshal(raw, &args); err != nil {
		return fmt.Sprintf("Error parsing arguments: %v", err)
	}

	switch tc.Function.Name {
	case "read_file":
		data, err := tools.ReadFile(args.Filepath)
		if err != nil {
			return fmt.Sprintf("Error reading %s: %v", args.Filepath, err)
		}
		return data

	case "write_file":
		if c.OnApproval != nil {
			preview := fmt.Sprintf("File: %s\n\n%s", args.Filepath, args.Content)
			if !c.OnApproval("Write file", preview) {
				return "Error: User denied permission to write " + args.Filepath
			}
		}
		if err := tools.WriteFile(args.Filepath, args.Content); err != nil {
			return fmt.Sprintf("Error writing %s: %v", args.Filepath, err)
		}
		return fmt.Sprintf("Successfully wrote %s", args.Filepath)

	case "run_shell":
		if c.OnApproval != nil {
			if !c.OnApproval("Run shell command", args.Command) {
				return "Error: User denied permission to run command: " + args.Command
			}
		}
		out, err := tools.RunShell(args.Command)
		if err != nil {
			return fmt.Sprintf("Command failed (%v):\n%s", err, out)
		}
		if strings.TrimSpace(out) == "" {
			return "Command succeeded (no output)."
		}
		return out

	default:
		return fmt.Sprintf("Error: unknown tool %q", tc.Function.Name)
	}
}
