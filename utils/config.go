package utils

import (
	"encoding/json"
	"fmt"
	"os"
)

type LLMConfig struct {
	Provider string          `json:"provider"`
	URL      string          `json:"url"`
	APIToken string          `json:"api_token,omitempty"`
	Model    string          `json:"model"`
	Stream   bool            `json:"stream"`
	Options  json.RawMessage `json:"options,omitempty"`
}

type AgentConfig struct {
	EnableWebSearch bool `json:"enable_web_search"`
}

type Config struct {
	LLM   LLMConfig   `json:"llm"`
	Agent AgentConfig `json:"agent"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func ReadConfigFile(filepath string) (*Config, error) {
	fileData, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}

	var conf Config
	err = json.Unmarshal(fileData, &conf)
	if err != nil {
		return nil, err
	}

	return &conf, nil
}

func BuildRequestPayload(conf *Config, msgs []Message) ([]byte, error) {
	payload := map[string]interface{}{
		"model":    conf.LLM.Model,
		"messages": msgs,
		"stream":   conf.LLM.Stream,
	}

	if len(conf.LLM.Options) > 0 {
		switch conf.LLM.Provider {
		case "ollama":
			payload["options"] = conf.LLM.Options

		case "vllm", "litellm", "openai":
			var opts map[string]interface{}
			if err := json.Unmarshal(conf.LLM.Options, &opts); err != nil {
				return nil, err
			}
			for k, v := range opts {
				payload[k] = v
			}

		default:
			return nil, fmt.Errorf("unsupported llm provider: %s", conf.LLM.Provider)
		}
	}

	return json.Marshal(payload)
}
