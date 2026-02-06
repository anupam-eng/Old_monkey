package service

import (
	"context"
	"errors"

	"github.com/Tencent/OLD-MONKEY/internal/logger"
	"github.com/Tencent/OLD-MONKEY/internal/types"
	"github.com/Tencent/OLD-MONKEY/internal/types/interfaces"
	"gorm.io/gorm"
)

// kbAccessService implements the KnowledgeBaseAccessService interface
type kbAccessService struct {
	repo interfaces.KnowledgeBaseAccessRepository
}

// NewKBAccessService creates a new KB access service
func NewKBAccessService(repo interfaces.KnowledgeBaseAccessRepository) interfaces.KnowledgeBaseAccessService {
	return &kbAccessService{repo: repo}
}

// GrantAccess grants access to a knowledge base for a user
func (s *kbAccessService) GrantAccess(ctx context.Context, kbID string, email string, level types.KnowledgeBaseAccessLevel) error {
	logger.Infof(ctx, "Granting %s access to KB %s for user %s", level, kbID, email)

	if !level.IsValid() {
		return errors.New("invalid access level")
	}

	// Check if access already exists
	existing, err := s.repo.GetUserAccess(ctx, kbID, email)
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}

	if existing != nil {
		// Update existing access
		existing.AccessLevel = level
		return s.repo.UpdateAccess(ctx, existing)
	}

	// Create new access
	access := &types.KnowledgeBaseAccess{
		KnowledgeBaseID: kbID,
		UserEmail:       email,
		AccessLevel:     level,
	}

	return s.repo.CreateAccess(ctx, access)
}

// GrantAccessBatch grants access to a knowledge base for multiple users
func (s *kbAccessService) GrantAccessBatch(ctx context.Context, kbID string, accessList []types.KnowledgeBaseAccessRequest) error {
	logger.Infof(ctx, "Granting batch access to KB %s for %d users", kbID, len(accessList))

	if len(accessList) == 0 {
		return nil
	}

	// Validate all access levels first
	for _, req := range accessList {
		if !req.AccessLevel.IsValid() {
			return errors.New("invalid access level for user: " + req.UserEmail)
		}
	}

	// Create access records
	accesses := make([]*types.KnowledgeBaseAccess, len(accessList))
	for i, req := range accessList {
		accesses[i] = &types.KnowledgeBaseAccess{
			KnowledgeBaseID: kbID,
			UserEmail:       req.UserEmail,
			AccessLevel:     req.AccessLevel,
		}
	}

	return s.repo.CreateAccessBatch(ctx, accesses)
}

// RevokeAccess revokes a user's access to a knowledge base
func (s *kbAccessService) RevokeAccess(ctx context.Context, kbID string, email string) error {
	logger.Infof(ctx, "Revoking access to KB %s for user %s", kbID, email)
	return s.repo.DeleteAccess(ctx, kbID, email)
}

// UpdateAccessLevel updates a user's access level to a knowledge base
func (s *kbAccessService) UpdateAccessLevel(ctx context.Context, kbID string, email string, level types.KnowledgeBaseAccessLevel) error {
	logger.Infof(ctx, "Updating access level to %s for KB %s user %s", level, kbID, email)

	if !level.IsValid() {
		return errors.New("invalid access level")
	}

	access, err := s.repo.GetUserAccess(ctx, kbID, email)
	if err != nil {
		return err
	}

	access.AccessLevel = level
	return s.repo.UpdateAccess(ctx, access)
}

// GetAccessList retrieves all users with access to a knowledge base
func (s *kbAccessService) GetAccessList(ctx context.Context, kbID string) ([]*types.KnowledgeBaseAccess, error) {
	return s.repo.GetAccessByKBID(ctx, kbID)
}

// GetUserKBList retrieves all knowledge bases a user has access to
func (s *kbAccessService) GetUserKBList(ctx context.Context, email string) ([]*types.KnowledgeBaseAccess, error) {
	return s.repo.GetAccessByEmail(ctx, email)
}

// CheckAccess checks if a user has the required access level to a knowledge base
func (s *kbAccessService) CheckAccess(ctx context.Context, kbID string, email string, requiredLevel types.KnowledgeBaseAccessLevel) (bool, error) {
	userLevel, err := s.repo.GetAccessLevel(ctx, kbID, email)
	if err != nil {
		return false, err
	}

	// No access record found
	if userLevel == "" {
		return false, nil
	}

	// Check if user has required level or higher
	switch requiredLevel {
	case types.KBAccessViewer:
		// Any level can view
		return true, nil
	case types.KBAccessEditor:
		// Owner or editor can edit
		return userLevel == types.KBAccessOwner || userLevel == types.KBAccessEditor, nil
	case types.KBAccessOwner:
		// Only owner has owner access
		return userLevel == types.KBAccessOwner, nil
	}

	return false, nil
}

// GetUserAccessLevel gets a user's access level to a knowledge base
func (s *kbAccessService) GetUserAccessLevel(ctx context.Context, kbID string, email string) (types.KnowledgeBaseAccessLevel, error) {
	return s.repo.GetAccessLevel(ctx, kbID, email)
}
