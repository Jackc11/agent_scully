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
	"time"
)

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
		"tools":    tools.ToolDefinitions,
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
	Filepath  string `json:"filepath,omitempty"`
	Content   string `json:"content,omitempty"`
	Command   string `json:"command,omitempty"`
	WebSearch string `json:"websearch,omitempty"`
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
		config: config,
		httpClient: &http.Client{
			Timeout: time.Duration(config.LLM.ConnectionTimeOut) * time.Second,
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
	args := tc.Function.ParsedArguments()

	switch tc.Function.Name {
	case "web_search":
		query, _ := args["query"].(string)
		out, err := tools.SearchWeb(query)
		if err != nil {
			return fmt.Sprintf("Failed to search the web %v", err)
		}
		return out

	case "read_file":
		filepath, _ := args["filepath"].(string)
		data, err := tools.ReadFile(filepath)
		if err != nil {
			return fmt.Sprintf("Error reading %s: %v", filepath, err)
		}
		return data

	case "write_file":
		filepath := args["filepath"].(string)
		content := args["content"].(string)
		if c.OnApproval != nil {
			preview := fmt.Sprintf("File: %s\n\n%s", filepath, content)
			if !c.OnApproval("Write file", preview) {
				return "Error: User denied permission to write " + args["filepath"].(string)
			}
		}
		if err := tools.WriteFile(filepath, content); err != nil {
			return fmt.Sprintf("Error writing %s: %v", filepath, err)
		}
		return fmt.Sprintf("Successfully wrote %s", filepath)

	case "run_shell":
		command := args["command"].(string)
		if c.OnApproval != nil {
			if !c.OnApproval("Run shell command", command) {
				return "Error: User denied permission to run command: " + command
			}
		}
		out, err := tools.RunShell(command)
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
