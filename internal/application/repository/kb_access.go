package repository

import (
	"context"
	"time"

	"github.com/Tencent/OLD-MONKEY/internal/logger"
	"github.com/Tencent/OLD-MONKEY/internal/types"
	"github.com/Tencent/OLD-MONKEY/internal/types/interfaces"
	"gorm.io/gorm"
)

// kbAccessRepository implements the KnowledgeBaseAccessRepository interface
type kbAccessRepository struct {
	db *gorm.DB
}

// NewKBAccessRepository creates a new KB access repository
func NewKBAccessRepository(db *gorm.DB) interfaces.KnowledgeBaseAccessRepository {
	return &kbAccessRepository{db: db}
}

// CreateAccess creates a new access record for a knowledge base
func (r *kbAccessRepository) CreateAccess(ctx context.Context, access *types.KnowledgeBaseAccess) error {
	access.CreatedAt = time.Now()
	access.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Create(access).Error
}

// CreateAccessBatch creates multiple access records for a knowledge base
func (r *kbAccessRepository) CreateAccessBatch(ctx context.Context, accesses []*types.KnowledgeBaseAccess) error {
	if len(accesses) == 0 {
		return nil
	}

	now := time.Now()
	for _, access := range accesses {
		access.CreatedAt = now
		access.UpdatedAt = now
	}

	return r.db.WithContext(ctx).Create(accesses).Error
}

// GetAccessByKBID retrieves all access records for a knowledge base
func (r *kbAccessRepository) GetAccessByKBID(ctx context.Context, kbID string) ([]*types.KnowledgeBaseAccess, error) {
	var accesses []*types.KnowledgeBaseAccess
	err := r.db.WithContext(ctx).Where("knowledge_base_id = ?", kbID).Find(&accesses).Error
	return accesses, err
}

// GetAccessByEmail retrieves all KB access records for a user by email
func (r *kbAccessRepository) GetAccessByEmail(ctx context.Context, email string) ([]*types.KnowledgeBaseAccess, error) {
	var accesses []*types.KnowledgeBaseAccess
	err := r.db.WithContext(ctx).Where("user_email = ?", email).Find(&accesses).Error
	return accesses, err
}

// GetUserAccess retrieves a specific user's access to a knowledge base
func (r *kbAccessRepository) GetUserAccess(ctx context.Context, kbID string, email string) (*types.KnowledgeBaseAccess, error) {
	var access types.KnowledgeBaseAccess
	err := r.db.WithContext(ctx).Where("knowledge_base_id = ? AND user_email = ?", kbID, email).First(&access).Error
	if err != nil {
		return nil, err
	}
	return &access, nil
}

// UpdateAccess updates an existing access record
func (r *kbAccessRepository) UpdateAccess(ctx context.Context, access *types.KnowledgeBaseAccess) error {
	access.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(access).Error
}

// DeleteAccess removes a user's access to a knowledge base
func (r *kbAccessRepository) DeleteAccess(ctx context.Context, kbID string, email string) error {
	return r.db.WithContext(ctx).Where("knowledge_base_id = ? AND user_email = ?", kbID, email).Delete(&types.KnowledgeBaseAccess{}).Error
}

// DeleteAllAccessByKBID removes all access records for a knowledge base
func (r *kbAccessRepository) DeleteAllAccessByKBID(ctx context.Context, kbID string) error {
	return r.db.WithContext(ctx).Where("knowledge_base_id = ?", kbID).Delete(&types.KnowledgeBaseAccess{}).Error
}

// HasAccess checks if a user has any access to a knowledge base
func (r *kbAccessRepository) HasAccess(ctx context.Context, kbID string, email string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&types.KnowledgeBaseAccess{}).
		Where("knowledge_base_id = ? AND user_email = ?", kbID, email).
		Count(&count).Error
	return count > 0, err
}

// GetAccessLevel gets the access level for a user on a knowledge base
func (r *kbAccessRepository) GetAccessLevel(ctx context.Context, kbID string, email string) (types.KnowledgeBaseAccessLevel, error) {
	access, err := r.GetUserAccess(ctx, kbID, email)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			logger.Warnf(ctx, "No access record found for KB %s and user %s", kbID, email)
			return "", nil
		}
		return "", err
	}
	return access.AccessLevel, nil
}
