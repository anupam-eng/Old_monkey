package types

import (
	"database/sql/driver"
	"encoding/json"
)

// DefaultKBConfig represents default knowledge base configuration for a tenant
// These defaults are applied to new knowledge bases unless explicitly overridden
type DefaultKBConfig struct {
	// Default chunking configuration
	ChunkingConfig ChunkingConfig `json:"chunking_config"`
	// Default VLM configuration
	VLMConfig VLMConfig `json:"vlm_config"`
	// Default storage configuration
	StorageConfig StorageConfig `json:"storage_config"`
	// Default extract configuration
	ExtractConfig *ExtractConfig `json:"extract_config,omitempty"`
	// Default embedding model ID
	EmbeddingModelID string `json:"embedding_model_id"`
	// Default summary model ID
	SummaryModelID string `json:"summary_model_id"`
	// Default question generation config
	QuestionGenerationConfig *QuestionGenerationConfig `json:"question_generation_config,omitempty"`
}

// Value implements the driver.Valuer interface, used to convert DefaultKBConfig to database value
func (c *DefaultKBConfig) Value() (driver.Value, error) {
	if c == nil {
		return nil, nil
	}
	return json.Marshal(c)
}

// Scan implements the sql.Scanner interface, used to convert database value to DefaultKBConfig
func (c *DefaultKBConfig) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	b, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(b, c)
}
