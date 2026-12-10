package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/MohammedaminSa/FindIt/backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestPostgresMessageRepository_CreateMessage(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	msgID := uuid.New()

	t.Run("success", func(t *testing.T) {
		mockDB := &mockDBTX{
			queryRowFunc: func(ctx context.Context, sql string, args ...any) pgx.Row {
				return &mockRow{
					scanFunc: func(dest ...any) error {
						*dest[0].(*uuid.UUID) = msgID
						*dest[1].(*bool) = false
						*dest[2].(*time.Time) = now
						return nil
					},
				}
			},
		}
		repo := NewMessageRepository(mockDB)
		msg := &models.Message{
			ItemID:     uuid.New(),
			SenderID:   uuid.New(),
			ReceiverID: uuid.New(),
			Content:    "Let's meet at the library",
		}
		if err := repo.CreateMessage(ctx, msg); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if msg.ID != msgID {
			t.Errorf("expected msg ID %s, got %s", msgID, msg.ID)
		}
	})

	t.Run("foreign key error returns ErrItemNotFound", func(t *testing.T) {
		mockDB := &mockDBTX{
			queryRowFunc: func(ctx context.Context, sql string, args ...any) pgx.Row {
				return &mockRow{
					scanFunc: func(dest ...any) error {
						return &pgconn.PgError{Code: "23503"}
					},
				}
			},
		}
		repo := NewMessageRepository(mockDB)
		err := repo.CreateMessage(ctx, &models.Message{Content: "Hi"})
		if !errors.Is(err, ErrItemNotFound) {
			t.Errorf("expected ErrItemNotFound, got %v", err)
		}
	})
}

func TestPostgresNotificationRepository(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	notifID := uuid.New()
	userID := uuid.New()

	t.Run("create notification success", func(t *testing.T) {
		mockDB := &mockDBTX{
			queryRowFunc: func(ctx context.Context, sql string, args ...any) pgx.Row {
				return &mockRow{
					scanFunc: func(dest ...any) error {
						*dest[0].(*uuid.UUID) = notifID
						*dest[1].(*bool) = false
						*dest[2].(*time.Time) = now
						return nil
					},
				}
			},
		}
		repo := NewNotificationRepository(mockDB)
		n := &models.Notification{
			UserID:  userID,
			Type:    models.NotificationTypeClaimSubmitted,
			Title:   "New Claim",
			Content: "Someone claimed your item",
		}
		if err := repo.CreateNotification(ctx, n); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if n.ID != notifID {
			t.Errorf("expected notification ID %s, got %s", notifID, n.ID)
		}
	})

	t.Run("mark read not found", func(t *testing.T) {
		mockDB := &mockDBTX{
			queryRowFunc: func(ctx context.Context, sql string, args ...any) pgx.Row {
				return &mockRow{
					scanFunc: func(dest ...any) error {
						return pgx.ErrNoRows
					},
				}
			},
		}
		repo := NewNotificationRepository(mockDB)
		err := repo.MarkNotificationRead(ctx, notifID, userID)
		if !errors.Is(err, ErrNotificationNotFound) {
			t.Errorf("expected ErrNotificationNotFound, got %v", err)
		}
	})
}
