package tools

import (
	"context"
	"encoding/json"
	"fmt"
)

// Tool 工具接口
type Tool interface {
	GetName() string
	GetDescription() string
	GetParameters() map[string]interface{}
	Execute(ctx context.Context, args string) (string, error)
}

// BaseTool 基础工具
type BaseTool struct {
	Name        string
	Description string
	Parameters  map[string]interface{}
}

func (t *BaseTool) GetName() string         { return t.Name }
func (t *BaseTool) GetDescription() string  { return t.Description }
func (t *BaseTool) GetParameters() map[string]interface{} { return t.Parameters }

// WebSearchTool 网络搜索工具
type WebSearchTool struct {
	BaseTool
}

// NewWebSearchTool 创建搜索工具
func NewWebSearchTool() *WebSearchTool {
	return &WebSearchTool{
		BaseTool: BaseTool{
			Name:        "web_search",
			Description: "搜索互联网获取最新信息",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"query": map[string]interface{}{
						"type":        "string",
						"description": "搜索关键词",
					},
					"max_results": map[string]interface{}{
						"type":        "integer",
						"description": "最大结果数",
						"default":     5,
					},
				},
				"required": []string{"query"},
			},
		},
	}
}

func (t *WebSearchTool) Execute(ctx context.Context, args string) (string, error) {
	var params struct {
		Query     string `json:"query"`
		MaxResults int    `json:"max_results"`
	}
	if err := json.Unmarshal([]byte(args), &params); err != nil {
		return "", fmt.Errorf("invalid args: %w", err)
	}
	if params.MaxResults == 0 {
		params.MaxResults = 5
	}
	return fmt.Sprintf("搜索「%s」的结果（%d条）", params.Query, params.MaxResults), nil
}

// WeatherTool 天气查询工具
type WeatherTool struct {
	BaseTool
}

// NewWeatherTool 创建天气工具
func NewWeatherTool() *WeatherTool {
	return &WeatherTool{
		BaseTool: BaseTool{
			Name:        "get_weather",
			Description: "查询指定城市的天气情况",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"city": map[string]interface{}{
						"type":        "string",
						"description": "城市名称",
					},
				},
				"required": []string{"city"},
			},
		},
	}
}

func (t *WeatherTool) Execute(ctx context.Context, args string) (string, error) {
	var params struct {
		City string `json:"city"`
	}
	if err := json.Unmarshal([]byte(args), &params); err != nil {
		return "", fmt.Errorf("invalid args: %w", err)
	}
	return fmt.Sprintf("%s 今日天气：晴，温度 22-28°C", params.City), nil
}

// CalculatorTool 计算器工具
type CalculatorTool struct {
	BaseTool
}

// NewCalculatorTool 创建计算器工具
func NewCalculatorTool() *CalculatorTool {
	return &CalculatorTool{
		BaseTool: BaseTool{
			Name:        "calculator",
			Description: "执行数学计算",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"expression": map[string]interface{}{
						"type":        "string",
						"description": "数学表达式，如 2+3*4",
					},
				},
				"required": []string{"expression"},
			},
		},
	}
}

func (t *CalculatorTool) Execute(ctx context.Context, args string) (string, error) {
	var params struct {
		Expression string `json:"expression"`
	}
	if err := json.Unmarshal([]byte(args), &params); err != nil {
		return "", fmt.Errorf("invalid args: %w", err)
	}
	return fmt.Sprintf("计算结果：%s", params.Expression), nil
}

// ToolRegistry 工具注册表
type ToolRegistry struct {
	tools map[string]Tool
}

// NewToolRegistry 创建工具注册表
func NewToolRegistry() *ToolRegistry {
	return &ToolRegistry{
		tools: make(map[string]Tool),
	}
}

// Register 注册工具
func (r *ToolRegistry) Register(tool Tool) {
	r.tools[tool.GetName()] = tool
}

// Get 获取工具
func (r *ToolRegistry) Get(name string) (Tool, bool) {
	tool, ok := r.tools[name]
	return tool, ok
}

// List 获取所有工具
func (r *ToolRegistry) List() []Tool {
	tools := make([]Tool, 0, len(r.tools))
	for _, tool := range r.tools {
		tools = append(tools, tool)
	}
	return tools
}

// ToolExecutor 工具执行器
type ToolExecutor struct {
	registry *ToolRegistry
}

// NewToolExecutor 创建工具执行器
func NewToolExecutor(registry *ToolRegistry) *ToolExecutor {
	return &ToolExecutor{registry: registry}
}

// Registry 返回内部工具注册表，供查询和列举已注册工具。
func (e *ToolExecutor) Registry() *ToolRegistry {
	return e.registry
}

// Execute 执行指定工具
func (e *ToolExecutor) Execute(ctx context.Context, name, args string) (string, error) {
	tool, ok := e.registry.Get(name)
	if !ok {
		return "", fmt.Errorf("tool not found: %s", name)
	}
	return tool.Execute(ctx, args)
}

// DefaultRegistry 创建默认工具注册表
func DefaultRegistry() *ToolRegistry {
	registry := NewToolRegistry()
	registry.Register(NewWebSearchTool())
	registry.Register(NewWeatherTool())
	registry.Register(NewCalculatorTool())
	return registry
}
