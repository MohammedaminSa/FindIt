package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/MohammedaminSa/FindIt/backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	// ErrNilMessage is returned when a nil message pointer is provided.
	ErrNilMessage = errors.New("message cannot be nil")
)

// MessageRepository defines persistence operations for in-app 1-to-1 item messages.
type MessageRepository interface {
	CreateMessage(ctx context.Context, msg *models.Message) error
	GetMessagesByItemAndUser(ctx context.Context, itemID, userID, partnerID uuid.UUID) ([]models.Message, error)
	MarkMessagesRead(ctx context.Context, itemID, receiverID, senderID uuid.UUID) error
}

// PostgresMessageRepository implements MessageRepository using PostgreSQL.
type PostgresMessageRepository struct {
	db DBTX
}

// NewMessageRepository constructs a new PostgresMessageRepository.
func NewMessageRepository(db DBTX) *PostgresMessageRepository {
	return &PostgresMessageRepository{db: db}
}

// CreateMessage inserts a new message into PostgreSQL.
func (r *PostgresMessageRepository) CreateMessage(ctx context.Context, msg *models.Message) error {
	if r.db == nil {
		return ErrNilDatabase
	}
	if msg == nil {
		return ErrNilMessage
	}

	query := `
		INSERT INTO messages (id, item_id, sender_id, receiver_id, content, is_read)
		VALUES (
			COALESCE(NULLIF($1, '00000000-0000-0000-0000-000000000000'::uuid), gen_random_uuid()),
			$2, $3, $4, $5, $6
		)
		RETURNING id, is_read, created_at
	`

	err := r.db.QueryRow(ctx, query,
		msg.ID,
		msg.ItemID,
		msg.SenderID,
		msg.ReceiverID,
		strings.TrimSpace(msg.Content),
		msg.IsRead,
	).Scan(&msg.ID, &msg.IsRead, &msg.CreatedAt)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return ErrItemNotFound
		}
		return fmt.Errorf("failed to create message: %w", err)
	}

	return nil
}

// GetMessagesByItemAndUser retrieves chronological messages for an item involving userID
// (and optionally filtered to a specific conversation partnerID).
func (r *PostgresMessageRepository) GetMessagesByItemAndUser(ctx context.Context, itemID, userID, partnerID uuid.UUID) ([]models.Message, error) {
	if r.db == nil {
		return nil, ErrNilDatabase
	}

	query := `
		SELECT
			m.id, m.item_id, m.sender_id, m.receiver_id,
			COALESCE(s.name, ''), COALESCE(rv.name, ''),
			m.content, m.is_read, m.created_at
		FROM messages m
		LEFT JOIN users s ON s.id = m.sender_id
		LEFT JOIN users rv ON rv.id = m.receiver_id
		WHERE m.item_id = $1
		  AND (m.sender_id = $2 OR m.receiver_id = $2)
	`
	args := []any{itemID, userID}

	if partnerID != uuid.Nil {
		query += ` AND (m.sender_id = $3 OR m.receiver_id = $3)`
		args = append(args, partnerID)
	}

	query += ` ORDER BY m.created_at ASC`

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query messages: %w", err)
	}
	defer rows.Close()

	messages := make([]models.Message, 0)
	for rows.Next() {
		var m models.Message
		if err := rows.Scan(
			&m.ID,
			&m.ItemID,
			&m.SenderID,
			&m.ReceiverID,
			&m.SenderName,
			&m.ReceiverName,
			&m.Content,
			&m.IsRead,
			&m.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan message row: %w", err)
		}
		messages = append(messages, m)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("message rows iteration error: %w", err)
	}

	return messages, nil
}

// MarkMessagesRead marks incoming messages on an item as read for the receiver.
func (r *PostgresMessageRepository) MarkMessagesRead(ctx context.Context, itemID, receiverID, senderID uuid.UUID) error {
	if r.db == nil {
		return ErrNilDatabase
	}

	query := `
		UPDATE messages
		SET is_read = TRUE
		WHERE item_id = $1 AND receiver_id = $2 AND is_read = FALSE
	`
	args := []any{itemID, receiverID}
	if senderID != uuid.Nil {
		query += ` AND sender_id = $3`
		args = append(args, senderID)
	}

	if _, err := r.db.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("failed to mark messages read: %w", err)
	}
	return nil
}
