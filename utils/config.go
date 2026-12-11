package utils

import (
	"encoding/json"
	"os"
)

type LLMConfig struct {
	ConnectionTimeOut int             `json:"connection_timeout"`
	Provider          string          `json:"provider"`
	URL               string          `json:"url"`
	APIToken          string          `json:"api_token,omitempty"`
	Model             string          `json:"model"`
	Stream            bool            `json:"stream"`
	Options           json.RawMessage `json:"options,omitempty"`
}

type AgentConfig struct {
	EnableWebSearch bool `json:"enable_web_search"`
}

type Config struct {
	LLM   LLMConfig   `json:"llm"`
	Agent AgentConfig `json:"agent"`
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
