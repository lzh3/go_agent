package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/example/go-agent/internal/config"
	"github.com/example/go-agent/internal/llm"
	"github.com/example/go-agent/internal/mcp"
	"github.com/example/go-agent/internal/memory"
	"github.com/example/go-agent/internal/tools"
	"github.com/example/go-agent/pkg/schema"
)

// Agent LLM Agent
type Agent struct {
	llmClient *llm.OpenAIClient
	memory    *memory.MemoryManager
	executor  *tools.ToolExecutor
	mcpClient *mcp.MCPClient
	config    *config.Config
}

// NewAgent 创建 Agent
func NewAgent(cfg *config.Config) (*Agent, error) {
	llmClient, err := llm.NewOpenAIClient(cfg.LLM)
	if err != nil {
		return nil, fmt.Errorf("create llm client failed: %w", err)
	}

	memStore := memory.NewInMemoryStore()
	mem := memory.NewMemoryManager(cfg.Memory, memStore)

	registry := tools.DefaultRegistry()
	executor := tools.NewToolExecutor(registry)

	var mcpClient *mcp.MCPClient
	for _, toolCfg := range cfg.Tools {
		if toolCfg.Type == "mcp" && toolCfg.Endpoint != "" {
			mcpClient = mcp.NewMCPClient(toolCfg.Endpoint)
		}
	}

	return &Agent{
		llmClient: llmClient,
		memory:    mem,
		executor:  executor,
		mcpClient: mcpClient,
		config:    cfg,
	}, nil
}

// Run 运行 Agent
func (a *Agent) Run(ctx context.Context, req schema.AgentRequest) (*schema.AgentResponse, error) {
	session, err := a.memory.GetOrCreateSession(req.SessionID)
	if err != nil {
		return nil, err
	}

	userMsg := schema.Message{Role: "user", Content: req.Message}
	if err := a.memory.AddMessage(session.ID, userMsg); err != nil {
		return nil, err
	}

	messages, err := a.memory.GetMessages(session.ID)
	if err != nil {
		return nil, err
	}

	chatReq := schema.ChatRequest{
		Messages: messages,
		Tools:    a.getAvailableTools(),
	}

	if req.System != "" {
		chatReq.System = req.System
	} else {
		chatReq.System = a.defaultSystemPrompt()
	}

	resp, err := a.llmClient.Chat(ctx, chatReq)
	if err != nil {
		return nil, fmt.Errorf("llm chat failed: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no response choices")
	}

	choice := resp.Choices[0]

	if len(choice.Message.ToolCalls) > 0 {
		assistantMsg := schema.Message{
			Role:      choice.Message.Role,
			Content:   choice.Message.Content,
			ToolCalls: choice.Message.ToolCalls,
		}
		a.memory.AddMessage(session.ID, assistantMsg)

		for _, tc := range choice.Message.ToolCalls {
			result, err := a.executeTool(ctx, tc)
			if err != nil {
				result = fmt.Sprintf("error: %v", err)
			}
			a.memory.AddToolResult(session.ID, tc.ID, result, err != nil)
		}

		return a.runWithContext(ctx, session.ID, req)
	}

	assistantMsg := schema.Message{
		Role:    choice.Message.Role,
		Content: choice.Message.Content,
	}
	a.memory.AddMessage(session.ID, assistantMsg)

	return &schema.AgentResponse{
		SessionID: session.ID,
		Content:   choice.Message.Content,
		Finished:  true,
		Usage:     resp.Usage,
	}, nil
}

// RunStream 流式运行 Agent
func (a *Agent) RunStream(ctx context.Context, req schema.AgentRequest) (<-chan schema.StreamEvent, error) {
	events := make(chan schema.StreamEvent)

	go func() {
		defer close(events)

		session, err := a.memory.GetOrCreateSession(req.SessionID)
		if err != nil {
			events <- schema.StreamEvent{Type: "error", Data: err.Error()}
			return
		}

		userMsg := schema.Message{Role: "user", Content: req.Message}
		a.memory.AddMessage(session.ID, userMsg)

		messages, _ := a.memory.GetMessages(session.ID)
		chatReq := schema.ChatRequest{
			Messages: messages,
			Tools:    a.getAvailableTools(),
		}
		if req.System != "" {
			chatReq.System = req.System
		} else {
			chatReq.System = a.defaultSystemPrompt()
		}

		stream, err := a.llmClient.ChatStream(ctx, chatReq)
		if err != nil {
			events <- schema.StreamEvent{Type: "error", Data: err.Error()}
			return
		}

		var fullContent strings.Builder
		var toolCalls []schema.ToolCall

		for resp := range stream {
			for _, choice := range resp.Choices {
				fullContent.WriteString(choice.Delta.Content)
				toolCalls = append(toolCalls, choice.Delta.ToolCalls...)
				events <- schema.StreamEvent{Type: "message", Data: choice.Delta.Content}
			}
		}

		if len(toolCalls) > 0 {
			events <- schema.StreamEvent{Type: "tool_call", Data: toolCalls}

			assistantMsg := schema.Message{Role: "assistant", Content: fullContent.String(), ToolCalls: toolCalls}
			a.memory.AddMessage(session.ID, assistantMsg)

			for _, tc := range toolCalls {
				result, err := a.executeTool(ctx, tc)
				if err != nil {
					result = fmt.Sprintf("error: %v", err)
				}
				events <- schema.StreamEvent{
					Type: "tool_result",
					Data: schema.ToolResult{ToolCallID: tc.ID, Content: result, IsError: err != nil},
				}
				a.memory.AddToolResult(session.ID, tc.ID, result, err != nil)
			}
		}

		assistantMsg := schema.Message{Role: "assistant", Content: fullContent.String()}
		a.memory.AddMessage(session.ID, assistantMsg)
		events <- schema.StreamEvent{Type: "done", Data: nil}
	}()

	return events, nil
}

func (a *Agent) runWithContext(ctx context.Context, sessionID string, req schema.AgentRequest) (*schema.AgentResponse, error) {
	messages, err := a.memory.GetMessages(sessionID)
	if err != nil {
		return nil, err
	}

	chatReq := schema.ChatRequest{
		Messages: messages,
		Tools:    a.getAvailableTools(),
	}

	resp, err := a.llmClient.Chat(ctx, chatReq)
	if err != nil {
		return nil, fmt.Errorf("llm chat failed: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no response choices")
	}

	choice := resp.Choices[0]

	if len(choice.Message.ToolCalls) > 0 {
		assistantMsg := schema.Message{Role: "assistant", Content: choice.Message.Content, ToolCalls: choice.Message.ToolCalls}
		a.memory.AddMessage(sessionID, assistantMsg)

		for _, tc := range choice.Message.ToolCalls {
			result, err := a.executeTool(ctx, tc)
			if err != nil {
				result = fmt.Sprintf("error: %v", err)
			}
			a.memory.AddToolResult(sessionID, tc.ID, result, err != nil)
		}

		return a.runWithContext(ctx, sessionID, schema.AgentRequest{SessionID: sessionID})
	}

	assistantMsg := schema.Message{Role: "assistant", Content: choice.Message.Content}
	a.memory.AddMessage(sessionID, assistantMsg)

	return &schema.AgentResponse{
		SessionID: sessionID,
		Content:   choice.Message.Content,
		Finished:  true,
	}, nil
}

func (a *Agent) executeTool(ctx context.Context, tc schema.ToolCall) (string, error) {
	if tool, ok := a.executor.Registry().Get(tc.Function.Name); ok {
		return tool.Execute(ctx, tc.Function.Arguments)
	}

	if a.mcpClient != nil {
		var args map[string]interface{}
		if err := json.Unmarshal([]byte(tc.Function.Arguments), &args); err != nil {
			return "", err
		}
		return a.mcpClient.CallTool(ctx, tc.Function.Name, args)
	}

	return "", fmt.Errorf("tool not found: %s", tc.Function.Name)
}

func (a *Agent) getAvailableTools() []schema.Tool {
	toolsList := make([]schema.Tool, 0)

	for _, tool := range a.executor.Registry().List() {
		toolsList = append(toolsList, schema.Tool{
			Name:        tool.GetName(),
			Description: tool.GetDescription(),
			Parameters:  tool.GetParameters(),
		})
	}

	if a.mcpClient != nil {
		mcpTools, err := a.mcpClient.ListTools(context.Background())
		if err == nil {
			for _, t := range mcpTools {
				toolsList = append(toolsList, t.ToSchemaTool())
			}
		}
	}

	return toolsList
}

func (a *Agent) defaultSystemPrompt() string {
	return `你是一个智能助手，可以帮助用户完成各种任务。

你可以使用的工具：
- web_search: 搜索互联网获取最新信息
- get_weather: 查询城市天气
- calculator: 执行数学计算

请根据用户的需求，选择合适的工具来回答问题。`
}
