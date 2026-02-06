package interfaces

import (
	"context"

	"github.com/Tencent/OLD-MONKEY/internal/types"
)

// KnowledgeBaseAccessRepository defines the repository interface for KB access control
type KnowledgeBaseAccessRepository interface {
	// CreateAccess creates a new access record for a knowledge base
	CreateAccess(ctx context.Context, access *types.KnowledgeBaseAccess) error
	// CreateAccessBatch creates multiple access records for a knowledge base
	CreateAccessBatch(ctx context.Context, accesses []*types.KnowledgeBaseAccess) error
	// GetAccessByKBID retrieves all access records for a knowledge base
	GetAccessByKBID(ctx context.Context, kbID string) ([]*types.KnowledgeBaseAccess, error)
	// GetAccessByEmail retrieves all KB access records for a user by email
	GetAccessByEmail(ctx context.Context, email string) ([]*types.KnowledgeBaseAccess, error)
	// GetUserAccess retrieves a specific user's access to a knowledge base
	GetUserAccess(ctx context.Context, kbID string, email string) (*types.KnowledgeBaseAccess, error)
	// UpdateAccess updates an existing access record
	UpdateAccess(ctx context.Context, access *types.KnowledgeBaseAccess) error
	// DeleteAccess removes a user's access to a knowledge base
	DeleteAccess(ctx context.Context, kbID string, email string) error
	// DeleteAllAccessByKBID removes all access records for a knowledge base
	DeleteAllAccessByKBID(ctx context.Context, kbID string) error
	// HasAccess checks if a user has any access to a knowledge base
	HasAccess(ctx context.Context, kbID string, email string) (bool, error)
	// GetAccessLevel gets the access level for a user on a knowledge base
	GetAccessLevel(ctx context.Context, kbID string, email string) (types.KnowledgeBaseAccessLevel, error)
}

// KnowledgeBaseAccessService defines the service interface for KB access control
type KnowledgeBaseAccessService interface {
	// GrantAccess grants access to a knowledge base for a user
	GrantAccess(ctx context.Context, kbID string, email string, level types.KnowledgeBaseAccessLevel) error
	// GrantAccessBatch grants access to a knowledge base for multiple users
	GrantAccessBatch(ctx context.Context, kbID string, accessList []types.KnowledgeBaseAccessRequest) error
	// RevokeAccess revokes a user's access to a knowledge base
	RevokeAccess(ctx context.Context, kbID string, email string) error
	// UpdateAccessLevel updates a user's access level to a knowledge base
	UpdateAccessLevel(ctx context.Context, kbID string, email string, level types.KnowledgeBaseAccessLevel) error
	// GetAccessList retrieves all users with access to a knowledge base
	GetAccessList(ctx context.Context, kbID string) ([]*types.KnowledgeBaseAccess, error)
	// GetUserKBList retrieves all knowledge bases a user has access to
	GetUserKBList(ctx context.Context, email string) ([]*types.KnowledgeBaseAccess, error)
	// CheckAccess checks if a user has the required access level to a knowledge base
	CheckAccess(ctx context.Context, kbID string, email string, requiredLevel types.KnowledgeBaseAccessLevel) (bool, error)
	// GetUserAccessLevel gets a user's access level to a knowledge base
	GetUserAccessLevel(ctx context.Context, kbID string, email string) (types.KnowledgeBaseAccessLevel, error)
}
