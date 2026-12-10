package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/MohammedaminSa/FindIt/backend/internal/models"
	"github.com/google/uuid"
)

type mockMessageRepo struct {
	createFunc   func(ctx context.Context, msg *models.Message) error
	getFunc      func(ctx context.Context, itemID, userID, partnerID uuid.UUID) ([]models.Message, error)
	markReadFunc func(ctx context.Context, itemID, receiverID, senderID uuid.UUID) error
}

func (m *mockMessageRepo) CreateMessage(ctx context.Context, msg *models.Message) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, msg)
	}
	return nil
}

func (m *mockMessageRepo) GetMessagesByItemAndUser(ctx context.Context, itemID, userID, partnerID uuid.UUID) ([]models.Message, error) {
	if m.getFunc != nil {
		return m.getFunc(ctx, itemID, userID, partnerID)
	}
	return []models.Message{}, nil
}

func (m *mockMessageRepo) MarkMessagesRead(ctx context.Context, itemID, receiverID, senderID uuid.UUID) error {
	if m.markReadFunc != nil {
		return m.markReadFunc(ctx, itemID, receiverID, senderID)
	}
	return nil
}

type mockNotifRepo struct {
	createFunc  func(ctx context.Context, notif *models.Notification) error
	listFunc    func(ctx context.Context, userID uuid.UUID, limit int) ([]models.Notification, int, error)
	markFunc    func(ctx context.Context, notificationID, userID uuid.UUID) error
	markAllFunc func(ctx context.Context, userID uuid.UUID) error
}

func (m *mockNotifRepo) CreateNotification(ctx context.Context, notif *models.Notification) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, notif)
	}
	return nil
}

func (m *mockNotifRepo) GetNotificationsByUserID(ctx context.Context, userID uuid.UUID, limit int) ([]models.Notification, int, error) {
	if m.listFunc != nil {
		return m.listFunc(ctx, userID, limit)
	}
	return []models.Notification{}, 0, nil
}

func (m *mockNotifRepo) MarkNotificationRead(ctx context.Context, notificationID, userID uuid.UUID) error {
	if m.markFunc != nil {
		return m.markFunc(ctx, notificationID, userID)
	}
	return nil
}

func (m *mockNotifRepo) MarkAllNotificationsRead(ctx context.Context, userID uuid.UUID) error {
	if m.markAllFunc != nil {
		return m.markAllFunc(ctx, userID)
	}
	return nil
}

func TestMessageService(t *testing.T) {
	ctx := context.Background()
	ownerID := uuid.New()
	claimantID := uuid.New()
	itemID := uuid.New()

	itemRepo := &mockItemRepo{
		getByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Item, error) {
			return &models.Item{
				ID:     itemID,
				UserID: ownerID,
				Title:  "Found Wallet",
			}, nil
		},
	}

	t.Run("claimant sends message defaulting receiver to item owner", func(t *testing.T) {
		notifSvc := &mockNotifService{}
		msgRepo := &mockMessageRepo{
			createFunc: func(ctx context.Context, msg *models.Message) error {
				msg.ID = uuid.New()
				msg.CreatedAt = time.Now().UTC()
				return nil
			},
		}

		svc := NewMessageService(msgRepo, itemRepo, notifSvc)
		res, err := svc.SendMessage(ctx, itemID, claimantID, &models.SendMessageRequest{
			Content: "Can we meet at the campus library?",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.ReceiverID != ownerID {
			t.Errorf("expected receiver %s, got %s", ownerID, res.ReceiverID)
		}
		if len(notifSvc.created) != 1 || notifSvc.created[0].Type != models.NotificationTypeMessageReceived {
			t.Errorf("expected MESSAGE_RECEIVED notification, got %+v", notifSvc.created)
		}
	})

	t.Run("owner omitting receiver_id gets ErrReceiverRequired", func(t *testing.T) {
		svc := NewMessageService(&mockMessageRepo{}, itemRepo)
		_, err := svc.SendMessage(ctx, itemID, ownerID, &models.SendMessageRequest{
			Content: "Hello?",
		})
		if !errors.Is(err, ErrReceiverRequired) {
			t.Errorf("expected ErrReceiverRequired, got %v", err)
		}
	})

	t.Run("cannot message self", func(t *testing.T) {
		svc := NewMessageService(&mockMessageRepo{}, itemRepo)
		_, err := svc.SendMessage(ctx, itemID, ownerID, &models.SendMessageRequest{
			ReceiverID: ownerID.String(),
			Content:    "Talking to myself",
		})
		if !errors.Is(err, ErrCannotMessageSelf) {
			t.Errorf("expected ErrCannotMessageSelf, got %v", err)
		}
	})
}

func TestNotificationService(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	notifRepo := &mockNotifRepo{
		listFunc: func(ctx context.Context, uid uuid.UUID, limit int) ([]models.Notification, int, error) {
			return []models.Notification{
				{ID: uuid.New(), UserID: uid, Title: "Test"},
			}, 1, nil
		},
	}

	svc := NewNotificationService(notifRepo)
	res, err := svc.GetUserNotifications(ctx, userID, 20)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.UnreadCount != 1 || len(res.Notifications) != 1 {
		t.Errorf("unexpected notifications response: %+v", res)
	}
}
