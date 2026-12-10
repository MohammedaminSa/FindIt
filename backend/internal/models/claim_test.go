package models

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestClaimStatus_IsValid(t *testing.T) {
	if !ClaimStatusPending.IsValid() || !ClaimStatusApproved.IsValid() || !ClaimStatusRejected.IsValid() {
		t.Error("expected PENDING, APPROVED, REJECTED to be valid")
	}
	if ClaimStatus("CANCELLED").IsValid() {
		t.Error("expected CANCELLED to be invalid")
	}
}

func TestCreateClaimRequest_Validate(t *testing.T) {
	valid := CreateClaimRequest{ProofDescription: "Lock screen has a photo of my golden retriever"}
	if err := valid.Validate(); err != nil {
		t.Errorf("unexpected error for valid claim request: %v", err)
	}

	short := CreateClaimRequest{ProofDescription: "mine"}
	if err := short.Validate(); err == nil {
		t.Error("expected error for short proof description")
	}
}

func TestUpdateClaimStatusRequest_Validate(t *testing.T) {
	if err := (&UpdateClaimStatusRequest{Status: ClaimStatusApproved}).Validate(); err != nil {
		t.Errorf("expected APPROVED to be valid: %v", err)
	}
	if err := (&UpdateClaimStatusRequest{Status: ClaimStatusRejected}).Validate(); err != nil {
		t.Errorf("expected REJECTED to be valid: %v", err)
	}
	if err := (&UpdateClaimStatusRequest{Status: ClaimStatusPending}).Validate(); err == nil {
		t.Error("expected PENDING to be rejected for status update")
	}
}

func TestClaim_ToResponse(t *testing.T) {
	var nilClaim *Claim
	if nilClaim.ToResponse() != nil {
		t.Error("expected nil response for nil claim")
	}

	now := time.Now().UTC()
	c := &Claim{
		ID:               uuid.New(),
		ItemID:           uuid.New(),
		ClaimantID:       uuid.New(),
		ClaimantName:     "Bob",
		ProofDescription: "Serial number ends in 9482",
		Status:           ClaimStatusPending,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	res := c.ToResponse()
	if res.ClaimantName != "Bob" || res.Status != ClaimStatusPending {
		t.Errorf("unexpected claim response: %+v", res)
	}
}
