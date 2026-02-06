package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Tencent/OLD-MONKEY/internal/errors"
	"github.com/Tencent/OLD-MONKEY/internal/logger"
	"github.com/Tencent/OLD-MONKEY/internal/types"
	"github.com/Tencent/OLD-MONKEY/internal/types/interfaces"
	secutils "github.com/Tencent/OLD-MONKEY/internal/utils"
)

// KBAccessHandler implements HTTP request handlers for KB access control
type KBAccessHandler struct {
	accessService interfaces.KnowledgeBaseAccessService
	kbService     interfaces.KnowledgeBaseService
}

// NewKBAccessHandler creates a new KB access handler
func NewKBAccessHandler(
	accessService interfaces.KnowledgeBaseAccessService,
	kbService interfaces.KnowledgeBaseService,
) *KBAccessHandler {
	return &KBAccessHandler{
		accessService: accessService,
		kbService:     kbService,
	}
}

// GetAccessList retrieves all users with access to a knowledge base
// @Summary      Get KB access list
// @Description  Get all users who have access to a knowledge base
// @Tags         Knowledge Base Access
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Knowledge Base ID"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  errors.AppError
// @Security     Bearer
// @Router       /knowledge-bases/{id}/access [get]
func (h *KBAccessHandler) GetAccessList(c *gin.Context) {
	ctx := c.Request.Context()
	kbID := secutils.SanitizeForLog(c.Param("id"))

	if kbID == "" {
		c.Error(errors.NewBadRequestError("Knowledge base ID cannot be empty"))
		return
	}

	logger.Infof(ctx, "Getting access list for KB: %s", kbID)

	accessList, err := h.accessService.GetAccessList(ctx, kbID)
	if err != nil {
		logger.ErrorWithFields(ctx, err, nil)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    accessList,
	})
}

// GrantAccess grants access to a knowledge base for a user
// @Summary      Grant KB access
// @Description  Grant access to a knowledge base for a user by email
// @Tags         Knowledge Base Access
// @Accept       json
// @Produce      json
// @Param        id       path      string                          true  "Knowledge Base ID"
// @Param        request  body      types.KnowledgeBaseAccessRequest  true  "Access request"
// @Success      201      {object}  map[string]interface{}
// @Failure      400      {object}  errors.AppError
// @Security     Bearer
// @Router       /knowledge-bases/{id}/access [post]
func (h *KBAccessHandler) GrantAccess(c *gin.Context) {
	ctx := c.Request.Context()
	kbID := secutils.SanitizeForLog(c.Param("id"))

	if kbID == "" {
		c.Error(errors.NewBadRequestError("Knowledge base ID cannot be empty"))
		return
	}

	var req types.KnowledgeBaseAccessRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error(ctx, "Failed to parse request parameters", err)
		c.Error(errors.NewBadRequestError("Invalid request parameters").WithDetails(err.Error()))
		return
	}

	logger.Infof(ctx, "Granting %s access to KB %s for user %s", req.AccessLevel, kbID, req.UserEmail)

	if err := h.accessService.GrantAccess(ctx, kbID, req.UserEmail, req.AccessLevel); err != nil {
		logger.ErrorWithFields(ctx, err, nil)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Access granted successfully",
	})
}

// GrantAccessBatch grants access to a knowledge base for multiple users
// @Summary      Grant KB access (batch)
// @Description  Grant access to a knowledge base for multiple users
// @Tags         Knowledge Base Access
// @Accept       json
// @Produce      json
// @Param        id       path      string                            true  "Knowledge Base ID"
// @Param        request  body      types.KnowledgeBaseAccessList     true  "Access list"
// @Success      201      {object}  map[string]interface{}
// @Failure      400      {object}  errors.AppError
// @Security     Bearer
// @Router       /knowledge-bases/{id}/access/batch [post]
func (h *KBAccessHandler) GrantAccessBatch(c *gin.Context) {
	ctx := c.Request.Context()
	kbID := secutils.SanitizeForLog(c.Param("id"))

	if kbID == "" {
		c.Error(errors.NewBadRequestError("Knowledge base ID cannot be empty"))
		return
	}

	var req types.KnowledgeBaseAccessList
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error(ctx, "Failed to parse request parameters", err)
		c.Error(errors.NewBadRequestError("Invalid request parameters").WithDetails(err.Error()))
		return
	}

	logger.Infof(ctx, "Granting batch access to KB %s for %d users", kbID, len(req.AccessList))

	if err := h.accessService.GrantAccessBatch(ctx, kbID, req.AccessList); err != nil {
		logger.ErrorWithFields(ctx, err, nil)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Access granted successfully",
	})
}

// RevokeAccess revokes a user's access to a knowledge base
// @Summary      Revoke KB access
// @Description  Revoke a user's access to a knowledge base
// @Tags         Knowledge Base Access
// @Accept       json
// @Produce      json
// @Param        id     path      string  true  "Knowledge Base ID"
// @Param        email  query     string  true  "User email"
// @Success      200    {object}  map[string]interface{}
// @Failure      400    {object}  errors.AppError
// @Security     Bearer
// @Router       /knowledge-bases/{id}/access [delete]
func (h *KBAccessHandler) RevokeAccess(c *gin.Context) {
	ctx := c.Request.Context()
	kbID := secutils.SanitizeForLog(c.Param("id"))
	email := secutils.SanitizeForLog(c.Query("email"))

	if kbID == "" {
		c.Error(errors.NewBadRequestError("Knowledge base ID cannot be empty"))
		return
	}

	if email == "" {
		c.Error(errors.NewBadRequestError("User email cannot be empty"))
		return
	}

	logger.Infof(ctx, "Revoking access to KB %s for user %s", kbID, email)

	if err := h.accessService.RevokeAccess(ctx, kbID, email); err != nil {
		logger.ErrorWithFields(ctx, err, nil)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Access revoked successfully",
	})
}

// UpdateAccessLevel updates a user's access level to a knowledge base
// @Summary      Update KB access level
// @Description  Update a user's access level to a knowledge base
// @Tags         Knowledge Base Access
// @Accept       json
// @Produce      json
// @Param        id       path      string                          true  "Knowledge Base ID"
// @Param        request  body      types.KnowledgeBaseAccessRequest  true  "Access request"
// @Success      200      {object}  map[string]interface{}
// @Failure      400      {object}  errors.AppError
// @Security     Bearer
// @Router       /knowledge-bases/{id}/access [put]
func (h *KBAccessHandler) UpdateAccessLevel(c *gin.Context) {
	ctx := c.Request.Context()
	kbID := secutils.SanitizeForLog(c.Param("id"))

	if kbID == "" {
		c.Error(errors.NewBadRequestError("Knowledge base ID cannot be empty"))
		return
	}

	var req types.KnowledgeBaseAccessRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error(ctx, "Failed to parse request parameters", err)
		c.Error(errors.NewBadRequestError("Invalid request parameters").WithDetails(err.Error()))
		return
	}

	logger.Infof(ctx, "Updating access level to %s for KB %s user %s", req.AccessLevel, kbID, req.UserEmail)

	if err := h.accessService.UpdateAccessLevel(ctx, kbID, req.UserEmail, req.AccessLevel); err != nil {
		logger.ErrorWithFields(ctx, err, nil)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Access level updated successfully",
	})
}

// GetUserKBList retrieves all knowledge bases a user has access to
// @Summary      Get user's KB list
// @Description  Get all knowledge bases the current user has access to
// @Tags         Knowledge Base Access
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  errors.AppError
// @Security     Bearer
// @Router       /knowledge-bases/my-access [get]
func (h *KBAccessHandler) GetUserKBList(c *gin.Context) {
	ctx := c.Request.Context()

	// Get user info from context (set by auth middleware)
	user, exists := c.Get("user")
	if !exists {
		c.Error(errors.NewUnauthorizedError("User not authenticated"))
		return
	}

	userInfo := user.(*types.User)
	logger.Infof(ctx, "Getting KB access list for user: %s", userInfo.Email)

	accessList, err := h.accessService.GetUserKBList(ctx, userInfo.Email)
	if err != nil {
		logger.ErrorWithFields(ctx, err, nil)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    accessList,
	})
}
