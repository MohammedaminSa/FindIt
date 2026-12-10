package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/MohammedaminSa/FindIt/backend/internal/models"
	"github.com/MohammedaminSa/FindIt/backend/internal/repository"
	"github.com/google/uuid"
)

var (
	// ErrInvalidMessageInput is returned when message payload validation fails.
	ErrInvalidMessageInput = errors.New("invalid message input")
	// ErrReceiverRequired is returned when an item owner omits receiver_id when sending a message.
	ErrReceiverRequired = errors.New("receiver_id is required when the item owner sends a message")
	// ErrCannotMessageSelf is returned when a user attempts to send a message to themselves.
	ErrCannotMessageSelf = errors.New("cannot send a message to yourself")
)

// MessageService defines business operations for 1-to-1 messaging around an item.
type MessageService interface {
	SendMessage(ctx context.Context, itemID, senderID uuid.UUID, req *models.SendMessageRequest) (*models.MessageResponse, error)
	GetMessages(ctx context.Context, itemID, userID, partnerID uuid.UUID) ([]models.MessageResponse, error)
}

// DefaultMessageService implements MessageService.
type DefaultMessageService struct {
	msgRepo  repository.MessageRepository
	itemRepo repository.ItemRepository
	notifSvc NotificationService
}

// NewMessageService constructs a new DefaultMessageService.
func NewMessageService(
	msgRepo repository.MessageRepository,
	itemRepo repository.ItemRepository,
	notifSvc ...NotificationService,
) *DefaultMessageService {
	var ns NotificationService
	if len(notifSvc) > 0 {
		ns = notifSvc[0]
	}
	return &DefaultMessageService{
		msgRepo:  msgRepo,
		itemRepo: itemRepo,
		notifSvc: ns,
	}
}

// SendMessage validates participants, persists the message, and notifies the receiver.
func (s *DefaultMessageService) SendMessage(
	ctx context.Context,
	itemID, senderID uuid.UUID,
	req *models.SendMessageRequest,
) (*models.MessageResponse, error) {
	if itemID == uuid.Nil {
		return nil, ErrItemNotFound
	}
	if senderID == uuid.Nil {
		return nil, ErrUnauthorizedItemAction
	}
	if req == nil {
		return nil, ErrNilRequest
	}
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidMessageInput, err)
	}

	item, err := s.itemRepo.GetItemByID(ctx, itemID)
	if err != nil {
		return nil, err
	}

	var receiverID uuid.UUID
	if strings.TrimSpace(req.ReceiverID) != "" {
		receiverID, _ = uuid.Parse(strings.TrimSpace(req.ReceiverID))
	} else if senderID != item.UserID {
		receiverID = item.UserID
	} else {
		return nil, ErrReceiverRequired
	}

	if receiverID == senderID {
		return nil, ErrCannotMessageSelf
	}

	msg := &models.Message{
		ItemID:     itemID,
		SenderID:   senderID,
		ReceiverID: receiverID,
		Content:    strings.TrimSpace(req.Content),
		IsRead:     false,
	}

	if err := s.msgRepo.CreateMessage(ctx, msg); err != nil {
		return nil, err
	}

	if s.notifSvc != nil {
		refID := item.ID
		_ = s.notifSvc.CreateNotification(
			ctx,
			receiverID,
			models.NotificationTypeMessageReceived,
			"New Message",
			fmt.Sprintf("New message regarding \"%s\".", item.Title),
			&refID,
		)
	}

	return msg.ToResponse(), nil
}

// GetMessages retrieves the user's message thread for an item and marks received messages as read.
func (s *DefaultMessageService) GetMessages(
	ctx context.Context,
	itemID, userID, partnerID uuid.UUID,
) ([]models.MessageResponse, error) {
	if itemID == uuid.Nil {
		return nil, ErrItemNotFound
	}
	if userID == uuid.Nil {
		return nil, ErrUnauthorizedItemAction
	}

	if _, err := s.itemRepo.GetItemByID(ctx, itemID); err != nil {
		return nil, err
	}

	msgs, err := s.msgRepo.GetMessagesByItemAndUser(ctx, itemID, userID, partnerID)
	if err != nil {
		return nil, err
	}

	_ = s.msgRepo.MarkMessagesRead(ctx, itemID, userID, partnerID)

	return models.ToMessageResponseList(msgs), nil
}
