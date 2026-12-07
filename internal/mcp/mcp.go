package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/example/go-agent/pkg/schema"
)

// JSONRPCRequest JSON-RPC 请求
type JSONRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
	ID      interface{}     `json:"id"`
}

// JSONRPCResponse JSON-RPC 响应
type JSONRPCResponse struct {
	JSONRPC string        `json:"jsonrpc"`
	Result  interface{}   `json:"result,omitempty"`
	Error   *JSONRPCError `json:"error,omitempty"`
	ID      interface{}   `json:"id"`
}

// JSONRPCError JSON-RPC 错误
type JSONRPCError struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// ToolDefinition MCP 工具定义
type ToolDefinition struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"inputSchema"`
}

// MCPServer MCP 服务器
type MCPServer struct {
	name    string
	version string
	tools   map[string]interface{}
}

// NewMCPServer 创建 MCP 服务器
func NewMCPServer(name, version string) *MCPServer {
	return &MCPServer{
		name:    name,
		version: version,
		tools:   make(map[string]interface{}),
	}
}

// ListTools 列出所有工具
func (s *MCPServer) ListTools() []ToolDefinition {
	defs := make([]ToolDefinition, 0, len(s.tools))
	for name, tool := range s.tools {
		if t, ok := tool.(ToolDefinition); ok {
			defs = append(defs, t)
		}
		fmt.Println(name)
	}
	return defs
}

// MCPClient MCP 客户端
type MCPClient struct {
	serverURL  string
	httpClient *http.Client
}

// NewMCPClient 创建 MCP 客户端
func NewMCPClient(serverURL string) *MCPClient {
	return &MCPClient{
		serverURL:  serverURL,
		httpClient: &http.Client{},
	}
}

// ListTools 获取服务器工具列表
func (c *MCPClient) ListTools(ctx context.Context) ([]ToolDefinition, error) {
	req := JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "tools/list",
		ID:      1,
	}

	resp, err := c.doRequest(ctx, req)
	if err != nil {
		return nil, err
	}

	if resp.Error != nil {
		return nil, fmt.Errorf("mcp error: %s", resp.Error.Message)
	}

	result := resp.Result.(map[string]interface{})
	toolsRaw := result["tools"].([]interface{})

	tools := make([]ToolDefinition, 0, len(toolsRaw))
	for _, t := range toolsRaw {
		tMap := t.(map[string]interface{})
		tools = append(tools, ToolDefinition{
			Name:        tMap["name"].(string),
			Description: tMap["description"].(string),
			InputSchema: tMap["inputSchema"].(map[string]interface{}),
		})
	}

	return tools, nil
}

// CallTool 调用工具
func (c *MCPClient) CallTool(ctx context.Context, name string, args map[string]interface{}) (string, error) {
	req := JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "tools/call",
		Params:  json.RawMessage(fmt.Sprintf(`{"name":"%s","arguments":%s}`, name, mustMarshal(args))),
		ID:      1,
	}

	resp, err := c.doRequest(ctx, req)
	if err != nil {
		return "", err
	}

	if resp.Error != nil {
		return "", fmt.Errorf("mcp error: %s", resp.Error.Message)
	}

	result := resp.Result.(map[string]interface{})
	content := result["content"].([]interface{})
	if len(content) > 0 {
		return content[0].(map[string]interface{})["text"].(string), nil
	}

	return "", nil
}

func (c *MCPClient) doRequest(ctx context.Context, req JSONRPCRequest) (*JSONRPCResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.serverURL, strings.NewReader(string(body)))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var mcpResp JSONRPCResponse
	if err := json.NewDecoder(resp.Body).Decode(&mcpResp); err != nil {
		return nil, err
	}

	return &mcpResp, nil
}

func mustMarshal(v interface{}) string {
	data, _ := json.Marshal(v)
	return string(data)
}

// ToSchemaTool 转换为 schema.Tool
func (t *ToolDefinition) ToSchemaTool() schema.Tool {
	return schema.Tool{
		Name:        t.Name,
		Description: t.Description,
		Parameters:  t.InputSchema,
	}
}
