package handler

import (
	"errors"
	"net/http"

	"github.com/MohammedaminSa/FindIt/backend/internal/middleware"
	"github.com/MohammedaminSa/FindIt/backend/internal/models"
	"github.com/MohammedaminSa/FindIt/backend/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ClaimHandler handles HTTP requests for item ownership claims.
type ClaimHandler struct {
	claimService service.ClaimService
}

// NewClaimHandler constructs a new ClaimHandler.
func NewClaimHandler(claimService service.ClaimService) *ClaimHandler {
	return &ClaimHandler{claimService: claimService}
}

// RegisterRoutes mounts claim endpoints under the provided v1 router group.
func (h *ClaimHandler) RegisterRoutes(rg *gin.RouterGroup, authMiddleware ...gin.HandlerFunc) {
	var authMw gin.HandlerFunc
	if len(authMiddleware) > 0 && authMiddleware[0] != nil {
		authMw = authMiddleware[0]
	}

	items := rg.Group("/items")
	if authMw != nil {
		items.Use(authMw)
	}
	{
		items.POST("/:id/claims", h.SubmitClaim)
		items.GET("/:id/claims", h.GetItemClaims)
	}

	claims := rg.Group("/claims")
	if authMw != nil {
		claims.Use(authMw)
	}
	{
		claims.GET("/me", h.GetMyClaims)
		claims.PATCH("/:id/status", h.UpdateStatus)
	}
}

// SubmitClaim allows an authenticated user to claim an active lost/found item.
// POST /api/v1/items/:id/claims
func (h *ClaimHandler) SubmitClaim(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok || userID == uuid.Nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid item ID"})
		return
	}

	var req models.CreateClaimRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Validation failed",
			"details": err.Error(),
		})
		return
	}

	res, err := h.claimService.SubmitClaim(c.Request.Context(), itemID, userID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, res)
}

// GetItemClaims returns all claims submitted for a specific item (item owner only).
// GET /api/v1/items/:id/claims
func (h *ClaimHandler) GetItemClaims(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok || userID == uuid.Nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid item ID"})
		return
	}

	claims, err := h.claimService.GetItemClaims(c.Request.Context(), itemID, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, claims)
}

// GetMyClaims returns all claims submitted by the authenticated user.
// GET /api/v1/claims/me
func (h *ClaimHandler) GetMyClaims(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok || userID == uuid.Nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	claims, err := h.claimService.GetMyClaims(c.Request.Context(), userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, claims)
}

// UpdateStatus approves or rejects a pending claim (item owner only).
// PATCH /api/v1/claims/:id/status
func (h *ClaimHandler) UpdateStatus(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok || userID == uuid.Nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	claimID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid claim ID"})
		return
	}

	var req models.UpdateClaimStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Validation failed",
			"details": err.Error(),
		})
		return
	}

	updated, err := h.claimService.UpdateClaimStatus(c.Request.Context(), claimID, userID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, updated)
}

func (h *ClaimHandler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrItemNotFound), errors.Is(err, service.ErrClaimNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrCannotClaimOwnItem),
		errors.Is(err, service.ErrItemNotClaimable),
		errors.Is(err, service.ErrClaimNotPending),
		errors.Is(err, service.ErrInvalidClaimInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrDuplicateClaim):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrUnauthorizedClaimAction):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process claim request"})
	}
}
