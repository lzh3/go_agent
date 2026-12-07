package config

import (
	"encoding/json"
	"os"
	"time"
)

// Config Agent 配置
type Config struct {
	LLM     LLMConfig     `json:"llm"`
	Memory  MemoryConfig  `json:"memory"`
	Tools   []ToolConfig  `json:"tools"`
	Server  ServerConfig  `json:"server"`
}

// Duration 从 JSON 读取时间间隔，支持 "60s" 这类字符串，也支持纳秒数字。
type Duration time.Duration

// UnmarshalJSON 解析时长字符串或数字。
func (d *Duration) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		return nil
	}
	if data[0] == '"' {
		var text string
		if err := json.Unmarshal(data, &text); err != nil {
			return err
		}
		parsed, err := time.ParseDuration(text)
		if err != nil {
			return err
		}
		*d = Duration(parsed)
		return nil
	}

	var nanos int64
	if err := json.Unmarshal(data, &nanos); err != nil {
		return err
	}
	*d = Duration(nanos)
	return nil
}

// LLMConfig LLM 配置
type LLMConfig struct {
	Provider    string   `json:"provider"`
	Model       string   `json:"model"`
	APIKey      string   `json:"api_key"`
	BaseURL     string   `json:"base_url"`
	Temperature float64  `json:"temperature"`
	MaxTokens   int      `json:"max_tokens"`
	Timeout     Duration `json:"timeout"`
}

// MemoryConfig 记忆配置
type MemoryConfig struct {
	MaxMessages int    `json:"max_messages"`
	WindowSize  int    `json:"window_size"`
	PersistPath string `json:"persist_path"`
}

// ToolConfig 工具配置
type ToolConfig struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Type        string `json:"type"`
	Endpoint    string `json:"endpoint"`
}

// ServerConfig 服务配置
type ServerConfig struct {
	Port int    `json:"port"`
	Host string `json:"host"`
}

// LoadConfig 加载配置
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// 设置默认值
	if cfg.LLM.Temperature == 0 {
		cfg.LLM.Temperature = 0.7
	}
	if cfg.LLM.MaxTokens == 0 {
		cfg.LLM.MaxTokens = 4096
	}
	if cfg.LLM.Timeout == 0 {
		cfg.LLM.Timeout = Duration(60 * time.Second)
	}
	if cfg.Memory.MaxMessages == 0 {
		cfg.Memory.MaxMessages = 40
	}
	if cfg.Memory.WindowSize == 0 {
		cfg.Memory.WindowSize = 20
	}

	return &cfg, nil
}
