package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/MohammedaminSa/FindIt/backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	// ErrNotificationNotFound is returned when a notification record cannot be found.
	ErrNotificationNotFound = errors.New("notification not found")
	// ErrNilNotification is returned when a nil notification pointer is provided.
	ErrNilNotification = errors.New("notification cannot be nil")
)

// NotificationRepository defines persistence operations for user notifications.
type NotificationRepository interface {
	CreateNotification(ctx context.Context, notif *models.Notification) error
	GetNotificationsByUserID(ctx context.Context, userID uuid.UUID, limit int) ([]models.Notification, int, error)
	MarkNotificationRead(ctx context.Context, notificationID, userID uuid.UUID) error
	MarkAllNotificationsRead(ctx context.Context, userID uuid.UUID) error
}

// PostgresNotificationRepository implements NotificationRepository using PostgreSQL.
type PostgresNotificationRepository struct {
	db DBTX
}

// NewNotificationRepository constructs a new PostgresNotificationRepository.
func NewNotificationRepository(db DBTX) *PostgresNotificationRepository {
	return &PostgresNotificationRepository{db: db}
}

// CreateNotification inserts a new notification record into PostgreSQL.
func (r *PostgresNotificationRepository) CreateNotification(ctx context.Context, notif *models.Notification) error {
	if r.db == nil {
		return ErrNilDatabase
	}
	if notif == nil {
		return ErrNilNotification
	}

	query := `
		INSERT INTO notifications (id, user_id, type, title, content, reference_id, is_read)
		VALUES (
			COALESCE(NULLIF($1, '00000000-0000-0000-0000-000000000000'::uuid), gen_random_uuid()),
			$2, $3, $4, $5, $6, $7
		)
		RETURNING id, is_read, created_at
	`

	err := r.db.QueryRow(ctx, query,
		notif.ID,
		notif.UserID,
		notif.Type,
		notif.Title,
		notif.Content,
		notif.ReferenceID,
		notif.IsRead,
	).Scan(&notif.ID, &notif.IsRead, &notif.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create notification: %w", err)
	}

	return nil
}

// GetNotificationsByUserID retrieves the user's notifications and unread count.
func (r *PostgresNotificationRepository) GetNotificationsByUserID(ctx context.Context, userID uuid.UUID, limit int) ([]models.Notification, int, error) {
	if r.db == nil {
		return nil, 0, ErrNilDatabase
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	var unreadCount int
	if err := r.db.QueryRow(
		ctx,
		`SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND is_read = FALSE`,
		userID,
	).Scan(&unreadCount); err != nil {
		return nil, 0, fmt.Errorf("failed to count unread notifications: %w", err)
	}

	query := `
		SELECT id, user_id, type, title, content, reference_id, is_read, created_at
		FROM notifications
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`
	rows, err := r.db.Query(ctx, query, userID, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query notifications: %w", err)
	}
	defer rows.Close()

	notifs := make([]models.Notification, 0)
	for rows.Next() {
		var n models.Notification
		if err := rows.Scan(
			&n.ID,
			&n.UserID,
			&n.Type,
			&n.Title,
			&n.Content,
			&n.ReferenceID,
			&n.IsRead,
			&n.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("failed to scan notification row: %w", err)
		}
		notifs = append(notifs, n)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("notification rows iteration error: %w", err)
	}

	return notifs, unreadCount, nil
}

// MarkNotificationRead marks a single notification owned by userID as read.
func (r *PostgresNotificationRepository) MarkNotificationRead(ctx context.Context, notificationID, userID uuid.UUID) error {
	if r.db == nil {
		return ErrNilDatabase
	}

	var id uuid.UUID
	err := r.db.QueryRow(
		ctx,
		`UPDATE notifications SET is_read = TRUE WHERE id = $1 AND user_id = $2 RETURNING id`,
		notificationID,
		userID,
	).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotificationNotFound
		}
		return fmt.Errorf("failed to mark notification read: %w", err)
	}
	return nil
}

// MarkAllNotificationsRead marks all notifications for userID as read.
func (r *PostgresNotificationRepository) MarkAllNotificationsRead(ctx context.Context, userID uuid.UUID) error {
	if r.db == nil {
		return ErrNilDatabase
	}

	if _, err := r.db.Exec(
		ctx,
		`UPDATE notifications SET is_read = TRUE WHERE user_id = $1 AND is_read = FALSE`,
		userID,
	); err != nil {
		return fmt.Errorf("failed to mark all notifications read: %w", err)
	}
	return nil
}
