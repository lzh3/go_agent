package llm

import (
	"context"
	"fmt"

	"github.com/example/go-agent/internal/config"
	"github.com/example/go-agent/pkg/schema"
	"github.com/sashabaranov/go-openai"
)

// Client LLM 客户端接口
type Client interface {
	Chat(ctx context.Context, req schema.ChatRequest) (*schema.ChatResponse, error)
	ChatStream(ctx context.Context, req schema.ChatRequest) (<-chan schema.ChatStreamResponse, error)
}

// OpenAIClient OpenAI 兼容客户端
type OpenAIClient struct {
	client      *openai.Client
	model       string
	temperature float64
	maxTokens   int
}

// NewOpenAIClient 创建客户端
func NewOpenAIClient(cfg config.LLMConfig) (*OpenAIClient, error) {
	config := openai.DefaultConfig(cfg.APIKey)
	config.BaseURL = cfg.BaseURL
	// config.Timeout = cfg.Timeout

	return &OpenAIClient{
		client:      openai.NewClientWithConfig(config),
		model:       cfg.Model,
		temperature: cfg.Temperature,
		maxTokens:   cfg.MaxTokens,
	}, nil
}

// Chat 同步对话
func (c *OpenAIClient) Chat(ctx context.Context, req schema.ChatRequest) (*schema.ChatResponse, error) {
	messages := make([]openai.ChatCompletionMessage, len(req.Messages))
	for i, msg := range req.Messages {
		messages[i] = openai.ChatCompletionMessage{
			Role:    msg.Role,
			Content: msg.Content,
			Name:    msg.Name,
		}
	}

	openaiTools := make([]openai.Tool, len(req.Tools))
	for i, tool := range req.Tools {
		openaiTools[i] = openai.Tool{
			Type: "function",
			Function: &openai.FunctionDefinition{
				Name:        tool.Name,
				Description: tool.Description,
				Parameters:  tool.Parameters,
			},
		}
	}

	resp, err := c.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model:       c.model,
		Messages:    messages,
		Temperature: float32(c.temperature),
		MaxTokens:   c.maxTokens,
		Tools:       openaiTools,
		ToolChoice:  "auto",
	})
	if err != nil {
		return nil, fmt.Errorf("chat failed: %w", err)
	}

	result := &schema.ChatResponse{
		Model: resp.Model,
		ID:    resp.ID,
	}

	for _, choice := range resp.Choices {
		msg := schema.Message{
			Role:      choice.Message.Role,
			Content:   choice.Message.Content,
			ToolCalls: make([]schema.ToolCall, 0),
		}

		for _, tc := range choice.Message.ToolCalls {
			msg.ToolCalls = append(msg.ToolCalls, schema.ToolCall{
				ID:   tc.ID,
				Type: string(tc.Type),
				Function: schema.FunctionCall{
					Name:      tc.Function.Name,
					Arguments: tc.Function.Arguments,
				},
			})
		}

		result.Choices = append(result.Choices, schema.ChatChoice{
			Message:      msg,
			FinishReason: string(choice.FinishReason),
		})
	}

	return result, nil
}

// ChatStream 流式对话
func (c *OpenAIClient) ChatStream(ctx context.Context, req schema.ChatRequest) (<-chan schema.ChatStreamResponse, error) {
	messages := make([]openai.ChatCompletionMessage, len(req.Messages))
	for i, msg := range req.Messages {
		messages[i] = openai.ChatCompletionMessage{
			Role:    msg.Role,
			Content: msg.Content,
		}
	}

	openaiTools := make([]openai.Tool, len(req.Tools))
	for i, tool := range req.Tools {
		openaiTools[i] = openai.Tool{
			Type: "function",
			Function: &openai.FunctionDefinition{
				Name:        tool.Name,
				Description: tool.Description,
				Parameters:  tool.Parameters,
			},
		}
	}

	stream, err := c.client.CreateChatCompletionStream(ctx, openai.ChatCompletionRequest{
		Model:       c.model,
		Messages:    messages,
		Temperature: float32(c.temperature),
		MaxTokens:   c.maxTokens,
		Tools:       openaiTools,
	})
	if err != nil {
		return nil, fmt.Errorf("stream failed: %w", err)
	}

	ch := make(chan schema.ChatStreamResponse)
	go func() {
		defer close(ch)
		defer stream.Close()

		var currentChoice schema.ChatStreamChoice
		for {
			chunk, err := stream.Recv()
			if err != nil {
				break
			}

			for _, c := range chunk.Choices {
				currentChoice.Delta.Content += c.Delta.Content
				currentChoice.Delta.Role = c.Delta.Role

				for _, tc := range c.Delta.ToolCalls {
					currentChoice.Delta.ToolCalls = append(currentChoice.Delta.ToolCalls, schema.ToolCall{
						ID:   tc.ID,
						Type: string(tc.Type),
						Function: schema.FunctionCall{
							Name:      tc.Function.Name,
							Arguments: tc.Function.Arguments,
						},
					})
				}

				ch <- schema.ChatStreamResponse{
					ID:      chunk.ID,
					Model:   chunk.Model,
					Choices: []schema.ChatStreamChoice{currentChoice},
				}
			}
		}
	}()

	return ch, nil
}
