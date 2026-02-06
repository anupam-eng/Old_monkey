// Package types defines data structures and types used throughout the system
// These types are shared across different service modules to ensure data consistency
package types

import (
	"time"

	"gorm.io/gorm"
)

// ChunkType  Chunk
type ChunkType = string

const (
	// ChunkTypeText  Chunk
	ChunkTypeText ChunkType = "text"
	// ChunkTypeImageOCR  OCR  Chunk
	ChunkTypeImageOCR ChunkType = "image_ocr"
	// ChunkTypeImageCaption  Chunk
	ChunkTypeImageCaption ChunkType = "image_caption"
	// ChunkTypeSummary  Chunk
	ChunkTypeSummary = "summary"
	// ChunkTypeEntity  Chunk
	ChunkTypeEntity ChunkType = "entity"
	// ChunkTypeRelationship  Chunk
	ChunkTypeRelationship ChunkType = "relationship"
	// ChunkTypeFAQ  FAQ  Chunk
	ChunkTypeFAQ ChunkType = "faq"
	// ChunkTypeWebSearch  Web  Chunk
	ChunkTypeWebSearch ChunkType = "web_search"
	// ChunkTypeTableSummary  Chunk
	ChunkTypeTableSummary ChunkType = "table_summary"
	// ChunkTypeTableColumn  Chunk
	ChunkTypeTableColumn ChunkType = "table_column"
)

// ChunkStatus  Chunk
type ChunkStatus int

const (
	ChunkStatusDefault ChunkStatus = 0
	// ChunkStatusStored  Chunk
	ChunkStatusStored ChunkStatus = 1
	// ChunkStatusIndexed  Chunk
	ChunkStatusIndexed ChunkStatus = 2
)

// ChunkFlags  Chunk ，
type ChunkFlags int

const (
	// ChunkFlagRecommended （1 << 0 = 1）
	// ， Chunk 
	ChunkFlagRecommended ChunkFlags = 1 << 0
	// ：
	// ChunkFlagPinned ChunkFlags = 1 << 1  // 
	// ChunkFlagHot    ChunkFlags = 1 << 2  // 
)

// HasFlag 
func (f ChunkFlags) HasFlag(flag ChunkFlags) bool {
	return f&flag != 0
}

// SetFlag 
func (f ChunkFlags) SetFlag(flag ChunkFlags) ChunkFlags {
	return f | flag
}

// ClearFlag 
func (f ChunkFlags) ClearFlag(flag ChunkFlags) ChunkFlags {
	return f &^ flag
}

// ToggleFlag 
func (f ChunkFlags) ToggleFlag(flag ChunkFlags) ChunkFlags {
	return f ^ flag
}

// ImageInfo  Chunk 
type ImageInfo struct {
	// URL（COS）
	URL string `json:"url"          gorm:"type:text"`
	// URL
	OriginalURL string `json:"original_url" gorm:"type:text"`
	// 
	StartPos int `json:"start_pos"`
	// 
	EndPos int `json:"end_pos"`
	// 
	Caption string `json:"caption"`
	// OCR
	OCRText string `json:"ocr_text"`
}

// Chunk represents a document chunk
// Chunks are meaningful text segments extracted from original documents
// and are the basic units of knowledge base retrieval
// Each chunk contains a portion of the original content
// and maintains its positional relationship with the original text
// Chunks can be independently embedded as vectors and retrieved, supporting precise content localization
type Chunk struct {
	// Unique identifier of the chunk, using UUID format
	ID string `json:"id"                       gorm:"type:varchar(36);primaryKey"`
	// Tenant ID, used for multi-tenant isolation
	TenantID uint64 `json:"tenant_id"`
	// ID of the parent knowledge, associated with the Knowledge model
	KnowledgeID string `json:"knowledge_id"`
	// ID of the knowledge base, for quick location
	KnowledgeBaseID string `json:"knowledge_base_id"`
	// Optional tag ID for categorization within a knowledge base (used for FAQ)
	TagID string `json:"tag_id"                   gorm:"type:varchar(36);index"`
	// Actual text content of the chunk
	Content string `json:"content"`
	// Index position of the chunk in the original document
	ChunkIndex int `json:"chunk_index"`
	// Whether the chunk is enabled, can be used to temporarily disable certain chunks
	IsEnabled bool `json:"is_enabled"               gorm:"default:true"`
	// Flags （）
	//  ChunkFlagRecommended (1)，
	Flags ChunkFlags `json:"flags"                    gorm:"default:1"`
	// Status of the chunk
	Status int `json:"status"                   gorm:"default:0"`
	// Starting character position in the original text
	StartAt int `json:"start_at"`
	// Ending character position in the original text
	EndAt int `json:"end_at"`
	// Previous chunk ID
	PreChunkID string `json:"pre_chunk_id"`
	// Next chunk ID
	NextChunkID string `json:"next_chunk_id"`
	// Chunk ， Chunk
	ChunkType ChunkType `json:"chunk_type"               gorm:"type:varchar(20);default:'text'"`
	//  Chunk ID， Chunk  Chunk
	ParentChunkID string `json:"parent_chunk_id"          gorm:"type:varchar(36);index"`
	//  Chunk ID， Chunk  Chunk
	RelationChunks JSON `json:"relation_chunks"          gorm:"type:json"`
	//  Chunk ID， Chunk  Chunk
	IndirectRelationChunks JSON `json:"indirect_relation_chunks" gorm:"type:json"`
	// Metadata  chunk ， FAQ 
	Metadata JSON `json:"metadata"                 gorm:"type:json"`
	// ContentHash  hash ，（ FAQ）
	ContentHash string `json:"content_hash"             gorm:"type:varchar(64);index"`
	// ， JSON
	ImageInfo string `json:"image_info"               gorm:"type:text"`
	// Chunk creation time
	CreatedAt time.Time `json:"created_at"`
	// Chunk last update time
	UpdatedAt time.Time `json:"updated_at"`
	// Soft delete marker, supports data recovery
	DeletedAt gorm.DeletedAt `json:"deleted_at"               gorm:"index"`
}
