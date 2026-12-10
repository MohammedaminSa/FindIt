package models

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// NotificationType classifies system alerts delivered to users.
type NotificationType string

const (
	NotificationTypeClaimSubmitted  NotificationType = "CLAIM_SUBMITTED"
	NotificationTypeClaimApproved   NotificationType = "CLAIM_APPROVED"
	NotificationTypeClaimRejected   NotificationType = "CLAIM_REJECTED"
	NotificationTypeMessageReceived NotificationType = "MESSAGE_RECEIVED"
)

// Message represents a 1-to-1 message exchanged about an item.
type Message struct {
	ID           uuid.UUID `json:"id" db:"id"`
	ItemID       uuid.UUID `json:"item_id" db:"item_id"`
	SenderID     uuid.UUID `json:"sender_id" db:"sender_id"`
	ReceiverID   uuid.UUID `json:"receiver_id" db:"receiver_id"`
	SenderName   string    `json:"sender_name,omitempty" db:"-"`
	ReceiverName string    `json:"receiver_name,omitempty" db:"-"`
	Content      string    `json:"content" db:"content"`
	IsRead       bool      `json:"is_read" db:"is_read"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

// SendMessageRequest encapsulates a user's request to send a chat message about an item.
type SendMessageRequest struct {
	ReceiverID string `json:"receiver_id,omitempty"`
	Content    string `json:"content" binding:"required,min=1,max=2000"`
}

// Validate checks domain rules on SendMessageRequest.
func (r *SendMessageRequest) Validate() error {
	if strings.TrimSpace(r.Content) == "" {
		return errors.New("message content cannot be empty")
	}
	if len(strings.TrimSpace(r.Content)) > 2000 {
		return errors.New("message content cannot exceed 2000 characters")
	}
	if strings.TrimSpace(r.ReceiverID) != "" {
		if _, err := uuid.Parse(strings.TrimSpace(r.ReceiverID)); err != nil {
			return errors.New("receiver_id must be a valid UUID")
		}
	}
	return nil
}

// MessageResponse is the public DTO returned for messages.
type MessageResponse struct {
	ID           uuid.UUID `json:"id"`
	ItemID       uuid.UUID `json:"item_id"`
	SenderID     uuid.UUID `json:"sender_id"`
	ReceiverID   uuid.UUID `json:"receiver_id"`
	SenderName   string    `json:"sender_name,omitempty"`
	ReceiverName string    `json:"receiver_name,omitempty"`
	Content      string    `json:"content"`
	IsRead       bool      `json:"is_read"`
	CreatedAt    time.Time `json:"created_at"`
}

// ToResponse converts a Message entity to MessageResponse.
func (m *Message) ToResponse() *MessageResponse {
	if m == nil {
		return nil
	}
	return &MessageResponse{
		ID:           m.ID,
		ItemID:       m.ItemID,
		SenderID:     m.SenderID,
		ReceiverID:   m.ReceiverID,
		SenderName:   m.SenderName,
		ReceiverName: m.ReceiverName,
		Content:      m.Content,
		IsRead:       m.IsRead,
		CreatedAt:    m.CreatedAt,
	}
}

// ToMessageResponseList transforms a slice of Message entities into MessageResponse DTOs.
func ToMessageResponseList(msgs []Message) []MessageResponse {
	if len(msgs) == 0 {
		return []MessageResponse{}
	}
	out := make([]MessageResponse, len(msgs))
	for i := range msgs {
		out[i] = *msgs[i].ToResponse()
	}
	return out
}

// Notification represents a persistent user alert stored in PostgreSQL.
type Notification struct {
	ID          uuid.UUID        `json:"id" db:"id"`
	UserID      uuid.UUID        `json:"user_id" db:"user_id"`
	Type        NotificationType `json:"type" db:"type"`
	Title       string           `json:"title" db:"title"`
	Content     string           `json:"content" db:"content"`
	ReferenceID *uuid.UUID       `json:"reference_id,omitempty" db:"reference_id"`
	IsRead      bool             `json:"is_read" db:"is_read"`
	CreatedAt   time.Time        `json:"created_at" db:"created_at"`
}

// NotificationResponse is the public DTO returned to clients.
type NotificationResponse struct {
	ID          uuid.UUID        `json:"id"`
	UserID      uuid.UUID        `json:"user_id"`
	Type        NotificationType `json:"type"`
	Title       string           `json:"title"`
	Content     string           `json:"content"`
	ReferenceID *uuid.UUID       `json:"reference_id,omitempty"`
	IsRead      bool             `json:"is_read"`
	CreatedAt   time.Time        `json:"created_at"`
}

// NotificationListResponse wraps notifications and unread badge count.
type NotificationListResponse struct {
	Notifications []NotificationResponse `json:"notifications"`
	UnreadCount   int                    `json:"unread_count"`
}

// ToResponse converts a Notification entity into NotificationResponse.
func (n *Notification) ToResponse() *NotificationResponse {
	if n == nil {
		return nil
	}
	return &NotificationResponse{
		ID:          n.ID,
		UserID:      n.UserID,
		Type:        n.Type,
		Title:       n.Title,
		Content:     n.Content,
		ReferenceID: n.ReferenceID,
		IsRead:      n.IsRead,
		CreatedAt:   n.CreatedAt,
	}
}

// ToNotificationResponseList transforms a slice of Notification entities into DTOs.
func ToNotificationResponseList(notifs []Notification) []NotificationResponse {
	if len(notifs) == 0 {
		return []NotificationResponse{}
	}
	out := make([]NotificationResponse, len(notifs))
	for i := range notifs {
		out[i] = *notifs[i].ToResponse()
	}
	return out
}
