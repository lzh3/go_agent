package memory

import (
	"sync"
	"time"

	"github.com/example/go-agent/internal/config"
	"github.com/example/go-agent/pkg/schema"
	"github.com/google/uuid"
)

// Session 会话结构
type Session struct {
	ID        string            `json:"id"`
	Messages  []schema.Message  `json:"messages"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

// Store 记忆存储接口
type Store interface {
	GetSession(sessionID string) (*Session, error)
	SaveSession(session *Session) error
	DeleteSession(sessionID string) error
}

// MemoryManager 记忆管理器
type MemoryManager struct {
	sessions    map[string]*Session
	mu          sync.RWMutex
	maxMessages int
	windowSize  int
	store       Store
}

// NewMemoryManager 创建记忆管理器
func NewMemoryManager(cfg config.MemoryConfig, store Store) *MemoryManager {
	return &MemoryManager{
		sessions:    make(map[string]*Session),
		maxMessages: cfg.MaxMessages,
		windowSize:  cfg.WindowSize,
		store:       store,
	}
}

// GetOrCreateSession 获取或创建会话
func (m *MemoryManager) GetOrCreateSession(sessionID string) (*Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if sessionID == "" {
		sessionID = uuid.New().String()
	}

	if session, ok := m.sessions[sessionID]; ok {
		return session, nil
	}

	if m.store != nil {
		session, err := m.store.GetSession(sessionID)
		if err == nil && session != nil {
			m.sessions[sessionID] = session
			return session, nil
		}
	}

	session := &Session{
		ID:        sessionID,
		Messages:  make([]schema.Message, 0),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Metadata:  make(map[string]string),
	}
	m.sessions[sessionID] = session

	return session, nil
}

// AddMessage 添加消息
func (m *MemoryManager) AddMessage(sessionID string, msg schema.Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	session, ok := m.sessions[sessionID]
	if !ok {
		return ErrSessionNotFound
	}

	session.Messages = append(session.Messages, msg)
	session.UpdatedAt = time.Now()

	if len(session.Messages) > m.maxMessages {
		session.Messages = session.Messages[len(session.Messages)-m.maxMessages:]
	}

	if m.store != nil {
		go m.store.SaveSession(session)
	}

	return nil
}

// AddToolResult 把工具执行结果写入会话，供下一轮对话使用。
func (m *MemoryManager) AddToolResult(sessionID, toolCallID, content string, isError bool) error {
	if isError && content == "" {
		content = "error: tool execution failed"
	}
	return m.AddMessage(sessionID, schema.Message{
		Role:    "tool",
		Name:    toolCallID,
		Content: content,
	})
}

// GetMessages 获取会话消息
func (m *MemoryManager) GetMessages(sessionID string) ([]schema.Message, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	session, ok := m.sessions[sessionID]
	if !ok {
		return nil, ErrSessionNotFound
	}

	if len(session.Messages) > m.windowSize {
		return session.Messages[len(session.Messages)-m.windowSize:], nil
	}

	return session.Messages, nil
}

// ClearSession 清除会话
func (m *MemoryManager) ClearSession(sessionID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.sessions[sessionID]; ok {
		delete(m.sessions, sessionID)
		if m.store != nil {
			return m.store.DeleteSession(sessionID)
		}
	}

	return nil
}

// InMemoryStore 内存存储实现
type InMemoryStore struct {
	sessions map[string]*Session
	mu       sync.RWMutex
}

// NewInMemoryStore 创建内存存储
func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		sessions: make(map[string]*Session),
	}
}

func (s *InMemoryStore) GetSession(sessionID string) (*Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if session, ok := s.sessions[sessionID]; ok {
		return session, nil
	}
	return nil, ErrSessionNotFound
}

func (s *InMemoryStore) SaveSession(session *Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[session.ID] = session
	return nil
}

func (s *InMemoryStore) DeleteSession(sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, sessionID)
	return nil
}

// 错误定义
var ErrSessionNotFound = &MemoryError{Message: "session not found"}

type MemoryError struct {
	Message string
}

func (e *MemoryError) Error() string {
	return e.Message
}
