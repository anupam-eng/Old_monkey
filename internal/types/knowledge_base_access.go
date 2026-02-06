package types

import (
	"time"

	"gorm.io/gorm"
)

// KnowledgeBaseAccessLevel represents the access level for a knowledge base
type KnowledgeBaseAccessLevel string

const (
	// KBAccessOwner has full control (edit KB, delete KB, manage access, upload documents)
	KBAccessOwner KnowledgeBaseAccessLevel = "owner"
	// KBAccessEditor can upload and edit documents
	KBAccessEditor KnowledgeBaseAccessLevel = "editor"
	// KBAccessViewer has read-only access (can view and search documents)
	KBAccessViewer KnowledgeBaseAccessLevel = "viewer"
)

// KnowledgeBaseAccess represents a user's access to a knowledge base
type KnowledgeBaseAccess struct {
	// ID is the unique identifier
	ID uint64 `json:"id" gorm:"primaryKey"`
	// KnowledgeBaseID is the ID of the knowledge base
	KnowledgeBaseID string `json:"knowledge_base_id" gorm:"type:varchar(36);not null;index"`
	// UserEmail is the email of the user who has access
	UserEmail string `json:"user_email" gorm:"type:varchar(255);not null;index"`
	// AccessLevel is the level of access (owner, editor, viewer)
	AccessLevel KnowledgeBaseAccessLevel `json:"access_level" gorm:"type:varchar(20);not null;default:viewer"`
	// CreatedAt is the creation time
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt is the last update time
	UpdatedAt time.Time `json:"updated_at"`
	// DeletedAt is the deletion time for soft delete
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}

// TableName specifies the table name for GORM
func (KnowledgeBaseAccess) TableName() string {
	return "knowledge_base_access"
}

// KnowledgeBaseAccessRequest represents a request to grant access to a knowledge base
type KnowledgeBaseAccessRequest struct {
	// UserEmail is the email of the user to grant access to
	UserEmail string `json:"user_email" binding:"required,email"`
	// AccessLevel is the level of access to grant
	AccessLevel KnowledgeBaseAccessLevel `json:"access_level" binding:"required,oneof=owner editor viewer"`
}

// KnowledgeBaseAccessList represents a list of access permissions for a knowledge base
type KnowledgeBaseAccessList struct {
	// KnowledgeBaseID is the ID of the knowledge base
	KnowledgeBaseID string `json:"knowledge_base_id"`
	// AccessList is the list of user access permissions
	AccessList []KnowledgeBaseAccessRequest `json:"access_list"`
}

// CanEdit returns true if this access level allows editing
func (level KnowledgeBaseAccessLevel) CanEdit() bool {
	return level == KBAccessOwner || level == KBAccessEditor
}

// CanManageAccess returns true if this access level allows managing access
func (level KnowledgeBaseAccessLevel) CanManageAccess() bool {
	return level == KBAccessOwner
}

// CanDelete returns true if this access level allows deleting the KB
func (level KnowledgeBaseAccessLevel) CanDelete() bool {
	return level == KBAccessOwner
}

// IsValid returns true if this is a valid access level
func (level KnowledgeBaseAccessLevel) IsValid() bool {
	switch level {
	case KBAccessOwner, KBAccessEditor, KBAccessViewer:
		return true
	default:
		return false
	}
}
