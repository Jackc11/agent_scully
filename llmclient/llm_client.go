package llmclient

import (
	"agent_scully/utils"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type ChatResponse struct {
	Message *utils.Message `json:"message,omitempty"`
	Choices []struct {
		Message utils.Message `json:"message"`
	} `json:"choices,omitempty"`
}

type LLMClient struct {
	config     *utils.Config
	prompts    []utils.Message
	httpClient *http.Client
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
	c.prompts = append(c.prompts, utils.Message{Role: "user", Content: prompt})

	body, err := utils.BuildRequestPayload(c.config, c.prompts)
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
	return reply.Content, nil
}

func (c *LLMClient) ClearBuffer() {
	clear(c.prompts)
	c.prompts = c.prompts[:0]
}

func ExtractAssistantMessage(rawResp []byte) (utils.Message, error) {
	var parsed ChatResponse
	if err := json.Unmarshal(rawResp, &parsed); err != nil {
		return utils.Message{}, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(parsed.Choices) > 0 {
		return parsed.Choices[0].Message, nil
	}

	if parsed.Message != nil {
		return *parsed.Message, nil
	}

	return utils.Message{}, fmt.Errorf("no assistant message found in response: %s", string(rawResp))
}
