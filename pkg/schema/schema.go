package schema

// Message 消息结构
type Message struct {
	Role      string      `json:"role"`
	Content   string      `json:"content"`
	Name      string      `json:"name,omitempty"`
	ToolCalls []ToolCall  `json:"tool_calls,omitempty"`
}

// ToolCall 工具调用
type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function FunctionCall `json:"function"`
}

// FunctionCall 函数调用
type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// Tool 工具定义
type Tool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

// ChatRequest 聊天请求
type ChatRequest struct {
	Messages []Message `json:"messages"`
	Tools    []Tool    `json:"tools,omitempty"`
	System   string    `json:"system,omitempty"`
}

// ChatResponse 聊天响应
type ChatResponse struct {
	ID      string       `json:"id"`
	Model   string       `json:"model"`
	Choices []ChatChoice `json:"choices"`
	Usage   Usage        `json:"usage,omitempty"`
}

// ChatChoice 聊天选项
type ChatChoice struct {
	Message      Message `json:"message"`
	Index        int     `json:"index,omitempty"`
	FinishReason string  `json:"finish_reason"`
}

// Usage 使用量统计
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ChatStreamResponse 流式聊天响应
type ChatStreamResponse struct {
	ID      string             `json:"id"`
	Model   string             `json:"model"`
	Choices []ChatStreamChoice `json:"choices"`
}

// ChatStreamChoice 流式聊天选项
type ChatStreamChoice struct {
	Index        int     `json:"index,omitempty"`
	Delta        Message `json:"delta"`
	FinishReason string  `json:"finish_reason,omitempty"`
}

// ToolResult 工具执行结果
type ToolResult struct {
	ToolCallID string `json:"tool_call_id"`
	Content    string `json:"content"`
	IsError    bool   `json:"is_error,omitempty"`
}

// AgentRequest Agent 请求
type AgentRequest struct {
	SessionID string  `json:"session_id"`
	Message   string  `json:"message"`
	Tools     []Tool  `json:"tools"`
	System    string  `json:"system"`
}

// AgentResponse Agent 响应
type AgentResponse struct {
	SessionID  string      `json:"session_id"`
	Content    string      `json:"content"`
	ToolCalls  []ToolCall  `json:"tool_calls,omitempty"`
	Finished   bool        `json:"finished"`
	Usage      Usage       `json:"usage,omitempty"`
}

// StreamEvent 流式事件
type StreamEvent struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}
