package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MohammedaminSa/FindIt/backend/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type mockMessageService struct {
	sendFunc func(ctx context.Context, itemID, senderID uuid.UUID, req *models.SendMessageRequest) (*models.MessageResponse, error)
	getFunc  func(ctx context.Context, itemID, userID, partnerID uuid.UUID) ([]models.MessageResponse, error)
}

func (m *mockMessageService) SendMessage(ctx context.Context, itemID, senderID uuid.UUID, req *models.SendMessageRequest) (*models.MessageResponse, error) {
	if m.sendFunc != nil {
		return m.sendFunc(ctx, itemID, senderID, req)
	}
	return nil, nil
}

func (m *mockMessageService) GetMessages(ctx context.Context, itemID, userID, partnerID uuid.UUID) ([]models.MessageResponse, error) {
	if m.getFunc != nil {
		return m.getFunc(ctx, itemID, userID, partnerID)
	}
	return []models.MessageResponse{}, nil
}

type mockNotificationService struct {
	listFunc    func(ctx context.Context, userID uuid.UUID, limit int) (*models.NotificationListResponse, error)
	markFunc    func(ctx context.Context, notificationID, userID uuid.UUID) error
	markAllFunc func(ctx context.Context, userID uuid.UUID) error
}

func (m *mockNotificationService) CreateNotification(ctx context.Context, userID uuid.UUID, notifType models.NotificationType, title, content string, referenceID *uuid.UUID) error {
	return nil
}

func (m *mockNotificationService) GetUserNotifications(ctx context.Context, userID uuid.UUID, limit int) (*models.NotificationListResponse, error) {
	if m.listFunc != nil {
		return m.listFunc(ctx, userID, limit)
	}
	return &models.NotificationListResponse{Notifications: []models.NotificationResponse{}}, nil
}

func (m *mockNotificationService) MarkAsRead(ctx context.Context, notificationID, userID uuid.UUID) error {
	if m.markFunc != nil {
		return m.markFunc(ctx, notificationID, userID)
	}
	return nil
}

func (m *mockNotificationService) MarkAllAsRead(ctx context.Context, userID uuid.UUID) error {
	if m.markAllFunc != nil {
		return m.markAllFunc(ctx, userID)
	}
	return nil
}

func TestMessageAndNotificationHandlers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	userID := uuid.New()
	itemID := uuid.New()
	notifID := uuid.New()

	msgSvc := &mockMessageService{
		sendFunc: func(ctx context.Context, iid, sid uuid.UUID, req *models.SendMessageRequest) (*models.MessageResponse, error) {
			return &models.MessageResponse{ID: uuid.New(), ItemID: iid, SenderID: sid, Content: req.Content}, nil
		},
		getFunc: func(ctx context.Context, iid, uid, pid uuid.UUID) ([]models.MessageResponse, error) {
			return []models.MessageResponse{{ID: uuid.New(), ItemID: iid, Content: "Hello"}}, nil
		},
	}

	notifSvc := &mockNotificationService{
		listFunc: func(ctx context.Context, uid uuid.UUID, limit int) (*models.NotificationListResponse, error) {
			return &models.NotificationListResponse{
				Notifications: []models.NotificationResponse{{ID: notifID, UserID: uid, Title: "New Claim"}},
				UnreadCount:   1,
			}, nil
		},
	}

	router := gin.New()
	v1 := router.Group("/api/v1")
	authMw := injectTestUser(userID)
	NewMessageHandler(msgSvc).RegisterRoutes(v1, authMw)
	NewNotificationHandler(notifSvc).RegisterRoutes(v1, authMw)

	t.Run("POST /api/v1/items/:id/messages", func(t *testing.T) {
		body, _ := json.Marshal(map[string]string{"content": "Can we meet at the library?"})
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/items/"+itemID.String()+"/messages", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("GET /api/v1/items/:id/messages", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/items/"+itemID.String()+"/messages", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
	})

	t.Run("GET /api/v1/notifications", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/notifications", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
	})

	t.Run("PATCH /api/v1/notifications/:id/read", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodPatch, "/api/v1/notifications/"+notifID.String()+"/read", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
	})

	t.Run("PATCH /api/v1/notifications/read-all", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodPatch, "/api/v1/notifications/read-all", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
	})
}
