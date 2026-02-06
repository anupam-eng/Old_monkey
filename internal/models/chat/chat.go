package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/Tencent/OLD-MONKEY/internal/models/utils/ollama"
	"github.com/Tencent/OLD-MONKEY/internal/runtime"
	"github.com/Tencent/OLD-MONKEY/internal/types"
)

// Tool represents a function/tool definition
type Tool struct {
	Type     string      `json:"type"` // "function"
	Function FunctionDef `json:"function"`
}

// FunctionDef represents a function definition
type FunctionDef struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

// ChatOptions 
type ChatOptions struct {
	Temperature         float64         `json:"temperature"`           // 
	TopP                float64         `json:"top_p"`                 // Top P 
	Seed                int             `json:"seed"`                  // 
	MaxTokens           int             `json:"max_tokens"`            //  token 
	MaxCompletionTokens int             `json:"max_completion_tokens"` //  token 
	FrequencyPenalty    float64         `json:"frequency_penalty"`     // 
	PresencePenalty     float64         `json:"presence_penalty"`      // 
	Thinking            *bool           `json:"thinking"`              // 
	Tools               []Tool          `json:"tools,omitempty"`       // 
	ToolChoice          string          `json:"tool_choice,omitempty"` // "auto", "required", "none", or specific tool
	Format              json.RawMessage `json:"format,omitempty"`      // 
}

// Message 
type Message struct {
	Role       string     `json:"role"`                   // ：system, user, assistant, tool
	Content    string     `json:"content"`                // 
	Name       string     `json:"name,omitempty"`         // Function/tool name (for tool role)
	ToolCallID string     `json:"tool_call_id,omitempty"` // Tool call ID (for tool role)
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`   // Tool calls (for assistant role)
}

// ToolCall represents a tool call in a message
type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"` // "function"
	Function FunctionCall `json:"function"`
}

// FunctionCall represents a function call
type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"` // JSON string
}

// Chat 
type Chat interface {
	// Chat 
	Chat(ctx context.Context, messages []Message, opts *ChatOptions) (*types.ChatResponse, error)

	// ChatStream 
	ChatStream(ctx context.Context, messages []Message, opts *ChatOptions) (<-chan types.StreamResponse, error)

	// GetModelName 
	GetModelName() string

	// GetModelID ID
	GetModelID() string
}

type ChatConfig struct {
	Source    types.ModelSource
	BaseURL   string
	ModelName string
	APIKey    string
	ModelID   string
	Provider  string
	Extra     map[string]any
}

// NewChat 
func NewChat(config *ChatConfig) (Chat, error) {
	// FORCE Remote/OpenAI if model matches INIT_LLM_MODEL_NAME and URL is set
	// This supports hybrid setup where the "main" chat model is on RunPod (vLLM/OpenAI)
	// while embeddings are local (Ollama)
	initModel := os.Getenv("INIT_LLM_MODEL_NAME")
	initBaseURL := os.Getenv("INIT_LLM_MODEL_BASE_URL")
	if initModel != "" && initBaseURL != "" {
		// Check if config.ModelName matches (handling potential :latest suffix mismatch)
		modelName := config.ModelName
		// Simple normalization to handle fuzzy matching if needed, but exact match is preferred
		if modelName == initModel {
			config.Source = types.ModelSourceRemote
			config.BaseURL = initBaseURL
			// Force generic provider to avoid vendor-specific quirks unless known
			if config.Provider == "" {
				config.Provider = "generic"
			}
			return NewRemoteAPIChat(config)
		}
	}

	var chat Chat
	var err error
	switch strings.ToLower(string(config.Source)) {
	case string(types.ModelSourceLocal):
		runtime.GetContainer().Invoke(func(ollamaService *ollama.OllamaService) {
			chat, err = NewOllamaChat(config, ollamaService)
		})
		if err != nil {
			return nil, err
		}
		return chat, nil
	case string(types.ModelSourceRemote):
		return NewRemoteAPIChat(config)
	default:
		return nil, fmt.Errorf("unsupported chat model source: %s", config.Source)
	}
}
