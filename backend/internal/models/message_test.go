package models

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestSendMessageRequest_Validate(t *testing.T) {
	valid := SendMessageRequest{
		ReceiverID: uuid.New().String(),
		Content:    "Can we meet at the campus library?",
	}
	if err := valid.Validate(); err != nil {
		t.Errorf("expected valid message request, got %v", err)
	}

	empty := SendMessageRequest{Content: "   "}
	if err := empty.Validate(); err == nil {
		t.Error("expected error for blank message content")
	}

	badUUID := SendMessageRequest{ReceiverID: "not-a-uuid", Content: "Hi"}
	if err := badUUID.Validate(); err == nil {
		t.Error("expected error for invalid receiver_id")
	}
}

func TestMessageAndNotification_ToResponse(t *testing.T) {
	now := time.Now().UTC()
	msg := &Message{
		ID:         uuid.New(),
		ItemID:     uuid.New(),
		SenderID:   uuid.New(),
		ReceiverID: uuid.New(),
		SenderName: "Alice",
		Content:    "Hello!",
		CreatedAt:  now,
	}
	if res := msg.ToResponse(); res == nil || res.SenderName != "Alice" {
		t.Errorf("unexpected message response: %+v", res)
	}

	refID := uuid.New()
	notif := &Notification{
		ID:          uuid.New(),
		UserID:      uuid.New(),
		Type:        NotificationTypeClaimSubmitted,
		Title:       "New Claim",
		Content:     "Someone claimed your item",
		ReferenceID: &refID,
		CreatedAt:   now,
	}
	if res := notif.ToResponse(); res == nil || res.Type != NotificationTypeClaimSubmitted {
		t.Errorf("unexpected notification response: %+v", res)
	}
}
