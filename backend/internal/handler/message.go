package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/MohammedaminSa/FindIt/backend/internal/middleware"
	"github.com/MohammedaminSa/FindIt/backend/internal/models"
	"github.com/MohammedaminSa/FindIt/backend/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// MessageHandler handles HTTP endpoints for item-scoped 1-to-1 messaging.
type MessageHandler struct {
	messageService service.MessageService
}

// NewMessageHandler constructs a new MessageHandler.
func NewMessageHandler(messageService service.MessageService) *MessageHandler {
	return &MessageHandler{messageService: messageService}
}

// RegisterRoutes mounts messaging endpoints under the provided v1 router group.
func (h *MessageHandler) RegisterRoutes(rg *gin.RouterGroup, authMiddleware ...gin.HandlerFunc) {
	items := rg.Group("/items")
	if len(authMiddleware) > 0 && authMiddleware[0] != nil {
		items.Use(authMiddleware[0])
	}
	{
		items.POST("/:id/messages", h.SendMessage)
		items.GET("/:id/messages", h.GetMessages)
	}
}

// SendMessage sends a message regarding an item.
// POST /api/v1/items/:id/messages
func (h *MessageHandler) SendMessage(c *gin.Context) {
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

	var req models.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Validation failed",
			"details": err.Error(),
		})
		return
	}

	res, err := h.messageService.SendMessage(c.Request.Context(), itemID, userID, &req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrItemNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
		case errors.Is(err, service.ErrInvalidMessageInput),
			errors.Is(err, service.ErrReceiverRequired),
			errors.Is(err, service.ErrCannotMessageSelf):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send message"})
		}
		return
	}

	c.JSON(http.StatusCreated, res)
}

// GetMessages retrieves the message history for an item involving the authenticated user.
// GET /api/v1/items/:id/messages
func (h *MessageHandler) GetMessages(c *gin.Context) {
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

	var partnerID uuid.UUID
	rawPartner := strings.TrimSpace(c.Query("partner_id"))
	if rawPartner == "" {
		rawPartner = strings.TrimSpace(c.Query("with"))
	}
	if rawPartner != "" {
		parsed, err := uuid.Parse(rawPartner)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid partner_id"})
			return
		}
		partnerID = parsed
	}

	msgs, err := h.messageService.GetMessages(c.Request.Context(), itemID, userID, partnerID)
	if err != nil {
		if errors.Is(err, service.ErrItemNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve messages"})
		return
	}

	c.JSON(http.StatusOK, msgs)
}

// NotificationHandler handles HTTP endpoints for user alerts and unread tracking.
type NotificationHandler struct {
	notificationService service.NotificationService
}

// NewNotificationHandler constructs a new NotificationHandler.
func NewNotificationHandler(notificationService service.NotificationService) *NotificationHandler {
	return &NotificationHandler{notificationService: notificationService}
}

// RegisterRoutes mounts notification endpoints under the provided v1 router group.
func (h *NotificationHandler) RegisterRoutes(rg *gin.RouterGroup, authMiddleware ...gin.HandlerFunc) {
	notifs := rg.Group("/notifications")
	if len(authMiddleware) > 0 && authMiddleware[0] != nil {
		notifs.Use(authMiddleware[0])
	}
	{
		notifs.GET("", h.List)
		notifs.PATCH("/read-all", h.MarkAllRead)
		notifs.PATCH("/:id/read", h.MarkRead)
	}
}

// List returns the authenticated user's notifications and unread count.
// GET /api/v1/notifications
func (h *NotificationHandler) List(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok || userID == uuid.Nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	limit, _ := strconv.Atoi(c.Query("limit"))
	res, err := h.notificationService.GetUserNotifications(c.Request.Context(), userID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve notifications"})
		return
	}

	c.JSON(http.StatusOK, res)
}

// MarkRead marks a single notification as read.
// PATCH /api/v1/notifications/:id/read
func (h *NotificationHandler) MarkRead(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok || userID == uuid.Nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	notifID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid notification ID"})
		return
	}

	if err := h.notificationService.MarkAsRead(c.Request.Context(), notifID, userID); err != nil {
		if errors.Is(err, service.ErrNotificationNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Notification not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update notification"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notification marked as read"})
}

// MarkAllRead marks all notifications for the authenticated user as read.
// PATCH /api/v1/notifications/read-all
func (h *NotificationHandler) MarkAllRead(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok || userID == uuid.Nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	if err := h.notificationService.MarkAllAsRead(c.Request.Context(), userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark notifications as read"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "All notifications marked as read"})
}
