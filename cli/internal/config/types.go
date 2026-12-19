package config

type McpServerConfig struct {
	Name    string            `json:"name"`
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env,omitempty"`
}

type AppConfig struct {
	Model              string            `json:"model"`
	OllamaHost         string            `json:"ollamaHost"`
	RagAddr            string            `json:"ragAddr,omitempty"`
	ReasoningModel     string            `json:"reasoningModel,omitempty"`
	ReasoningModelName string            `json:"reasoningModelName,omitempty"`
	ReasoningHost      string            `json:"reasoningHost,omitempty"`
	McpServers         []McpServerConfig `json:"mcpServers"`
	TrustedFolders     []string          `json:"trustedFolders,omitempty"`
	ToolResultMaxChars int               `json:"toolResultMaxChars,omitempty"`
}
