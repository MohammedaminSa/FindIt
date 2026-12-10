package service

import (
	"context"

	"github.com/MohammedaminSa/FindIt/backend/internal/models"
	"github.com/MohammedaminSa/FindIt/backend/internal/repository"
	"github.com/google/uuid"
)

var (
	// ErrNotificationNotFound is returned when a notification cannot be found.
	ErrNotificationNotFound = repository.ErrNotificationNotFound
)

// NotificationService defines business operations for user alerts and unread tracking.
type NotificationService interface {
	CreateNotification(ctx context.Context, userID uuid.UUID, notifType models.NotificationType, title, content string, referenceID *uuid.UUID) error
	GetUserNotifications(ctx context.Context, userID uuid.UUID, limit int) (*models.NotificationListResponse, error)
	MarkAsRead(ctx context.Context, notificationID, userID uuid.UUID) error
	MarkAllAsRead(ctx context.Context, userID uuid.UUID) error
}

// DefaultNotificationService implements NotificationService.
type DefaultNotificationService struct {
	notifRepo repository.NotificationRepository
}

// NewNotificationService constructs a new DefaultNotificationService.
func NewNotificationService(notifRepo repository.NotificationRepository) *DefaultNotificationService {
	return &DefaultNotificationService{notifRepo: notifRepo}
}

// CreateNotification persists a new notification for the target user.
func (s *DefaultNotificationService) CreateNotification(
	ctx context.Context,
	userID uuid.UUID,
	notifType models.NotificationType,
	title, content string,
	referenceID *uuid.UUID,
) error {
	if s.notifRepo == nil || userID == uuid.Nil {
		return nil
	}
	notif := &models.Notification{
		UserID:      userID,
		Type:        notifType,
		Title:       title,
		Content:     content,
		ReferenceID: referenceID,
		IsRead:      false,
	}
	return s.notifRepo.CreateNotification(ctx, notif)
}

// GetUserNotifications lists notifications and unread count for userID.
func (s *DefaultNotificationService) GetUserNotifications(ctx context.Context, userID uuid.UUID, limit int) (*models.NotificationListResponse, error) {
	if userID == uuid.Nil {
		return nil, ErrUnauthorizedItemAction
	}

	notifs, unreadCount, err := s.notifRepo.GetNotificationsByUserID(ctx, userID, limit)
	if err != nil {
		return nil, err
	}

	return &models.NotificationListResponse{
		Notifications: models.ToNotificationResponseList(notifs),
		UnreadCount:   unreadCount,
	}, nil
}

// MarkAsRead marks a single notification owned by userID as read.
func (s *DefaultNotificationService) MarkAsRead(ctx context.Context, notificationID, userID uuid.UUID) error {
	if notificationID == uuid.Nil {
		return ErrNotificationNotFound
	}
	return s.notifRepo.MarkNotificationRead(ctx, notificationID, userID)
}

// MarkAllAsRead marks all notifications for userID as read.
func (s *DefaultNotificationService) MarkAllAsRead(ctx context.Context, userID uuid.UUID) error {
	if userID == uuid.Nil {
		return ErrUnauthorizedItemAction
	}
	return s.notifRepo.MarkAllNotificationsRead(ctx, userID)
}
