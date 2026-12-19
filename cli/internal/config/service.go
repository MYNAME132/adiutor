package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

var (
	ConfigDir  = filepath.Join(os.Getenv("HOME"), ".ai-cli")
	ConfigPath = filepath.Join(os.Getenv("HOME"), ".ai-cli", "config.json")
	MemoryDir  = filepath.Join(os.Getenv("HOME"), ".ai-cli", "memory")
)

var defaultConfig = AppConfig{
	Model:              "qwen2.5-coder:7b-instruct",
	OllamaHost:         "http://localhost:11434",
	McpServers:         []McpServerConfig{},
	ToolResultMaxChars: 16000,
}

func Load() (AppConfig, error) {
	cfg := defaultConfig

	if err := os.MkdirAll(ConfigDir, 0o755); err != nil {
		return cfg, err
	}

	data, err := os.ReadFile(ConfigPath)
	if err == nil {
		var fileCfg AppConfig
		if jsonErr := json.Unmarshal(data, &fileCfg); jsonErr == nil {
			if fileCfg.Model != "" {
				cfg.Model = fileCfg.Model
			}
			if fileCfg.OllamaHost != "" {
				cfg.OllamaHost = fileCfg.OllamaHost
			}
			if fileCfg.RagAddr != "" {
				cfg.RagAddr = fileCfg.RagAddr
			}
			if fileCfg.ReasoningModel != "" {
				cfg.ReasoningModel = fileCfg.ReasoningModel
			}
			if fileCfg.ReasoningModelName != "" {
				cfg.ReasoningModelName = fileCfg.ReasoningModelName
			}
			if fileCfg.ReasoningHost != "" {
				cfg.ReasoningHost = fileCfg.ReasoningHost
			}
			if len(fileCfg.McpServers) > 0 {
				cfg.McpServers = fileCfg.McpServers
			}
			if fileCfg.ToolResultMaxChars > 0 {
				cfg.ToolResultMaxChars = fileCfg.ToolResultMaxChars
			}
		}
	}

	if v := os.Getenv("OLLAMA_HOST"); v != "" {
		cfg.OllamaHost = v
	}
	if v := os.Getenv("RAG_ADDR"); v != "" {
		cfg.RagAddr = v
	}
	if v := os.Getenv("OLLAMA_MODEL"); v != "" {
		cfg.Model = v
	}
	if v := os.Getenv("REASONING_MODEL"); v == "elguja" {
		cfg.ReasoningModel = v
	}
	if v := os.Getenv("REASONING_HOST"); v != "" {
		cfg.ReasoningHost = v
	}
	if v := os.Getenv("REASONING_MODEL_NAME"); v != "" {
		cfg.ReasoningModelName = v
	}

	return cfg, nil
}
