# Go Agent 项目

一个通用的 Go 语言 LLM Agent 项目，支持对话、工具调用、记忆管理和 MCP 协议。

## 功能特性

- 🤖 **多模型支持**: OpenAI、火山引擎、阿里云等 OpenAI 兼容 API
- 🔧 **工具系统**: 内置工具 + MCP 协议扩展
- 💾 **记忆管理**: 会话历史、滑动窗口、持久化存储
- 📡 **流式响应**: 支持 SSE 流式输出
- 🌐 **MCP 协议**: 支持连接外部 MCP 服务器

## 项目结构

```
go-agent/
├── cmd/server/          # HTTP 服务入口
├── internal/
│   ├── agent/           # Agent 核心逻辑
│   ├── config/          # 配置管理
│   ├── llm/             # LLM 客户端
│   ├── memory/          # 记忆管理
│   ├── mcp/             # MCP 协议实现
│   └── tools/           # 工具定义
└── pkg/schema/          # 数据结构定义
```

## 快速开始

### 1. 安装依赖

```bash
cd go-agent
go mod tidy
```

### 2. 配置

创建 `config.json`:

```json
{
  "llm": {
    "provider": "openai",
    "model": "gpt-4o",
    "api_key": "your-api-key",
    "base_url": "https://api.openai.com/v1"
  },
  "server": {
    "port": 8080
  }
}
```

### 3. 运行

```bash
go run cmd/server/main.go
```

## API 接口

### 聊天接口

```bash
curl -X POST http://localhost:8080/chat \
  -H "Content-Type: application/json" \
  -d '{"session_id": "user-123", "message": "北京的天气怎么样？"}'
```

### 流式聊天

```bash
curl -N -X POST http://localhost:8080/chat/stream \
  -H "Content-Type: application/json" \
  -d '{"session_id": "user-123", "message": "帮我搜索 AI 发展趋势"}'
```

## 内置工具

| 工具 | 描述 |
|------|------|
| `web_search` | 搜索互联网 |
| `get_weather` | 查询天气 |
| `calculator` | 数学计算 |

## 扩展开发

### 自定义工具

```go
type MyTool struct {
    BaseTool
}

func NewMyTool() *MyTool {
    return &MyTool{
        BaseTool: BaseTool{
            Name:        "my_tool",
            Description: "我的自定义工具",
            Parameters: map[string]interface{}{
                "type": "object",
                "properties": map[string]interface{}{
                    "input": map[string]interface{}{
                        "type": "string",
                    },
                },
            },
        },
    }
}

func (t *MyTool) Execute(ctx context.Context, args string) (string, error) {
    return "result", nil
}

// 注册工具
registry.Register(NewMyTool())
```

## License

MIT
