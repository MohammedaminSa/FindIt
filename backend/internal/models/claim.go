package models

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ClaimStatus defines the verification lifecycle state of an ownership claim.
type ClaimStatus string

const (
	ClaimStatusPending  ClaimStatus = "PENDING"
	ClaimStatusApproved ClaimStatus = "APPROVED"
	ClaimStatusRejected ClaimStatus = "REJECTED"
)

// IsValid reports whether the ClaimStatus is recognized.
func (s ClaimStatus) IsValid() bool {
	switch s {
	case ClaimStatusPending, ClaimStatusApproved, ClaimStatusRejected:
		return true
	default:
		return false
	}
}

// Claim represents an ownership claim submitted by a user on a lost/found item.
type Claim struct {
	ID               uuid.UUID   `json:"id" db:"id"`
	ItemID           uuid.UUID   `json:"item_id" db:"item_id"`
	ClaimantID       uuid.UUID   `json:"claimant_id" db:"claimant_id"`
	ClaimantName     string      `json:"claimant_name,omitempty" db:"-"`
	ItemTitle        string      `json:"item_title,omitempty" db:"-"`
	ProofDescription string      `json:"proof_description" db:"proof_description"`
	Status           ClaimStatus `json:"status" db:"status"`
	CreatedAt        time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time   `json:"updated_at" db:"updated_at"`
}

// CreateClaimRequest encapsulates a claimant's proof of ownership submission.
type CreateClaimRequest struct {
	ProofDescription string `json:"proof_description" form:"proof_description" binding:"required,min=5,max=2000"`
}

// Validate checks domain invariants for submitting a claim.
func (r *CreateClaimRequest) Validate() error {
	trimmed := strings.TrimSpace(r.ProofDescription)
	if len(trimmed) < 5 || len(trimmed) > 2000 {
		return errors.New("proof_description must be between 5 and 2000 characters")
	}
	return nil
}

// UpdateClaimStatusRequest encapsulates an item owner's review decision on a claim.
type UpdateClaimStatusRequest struct {
	Status ClaimStatus `json:"status" binding:"required"`
}

// Validate ensures only APPROVED or REJECTED transitions are requested.
func (r *UpdateClaimStatusRequest) Validate() error {
	if r.Status != ClaimStatusApproved && r.Status != ClaimStatusRejected {
		return errors.New("status must be APPROVED or REJECTED")
	}
	return nil
}

// ClaimResponse is the public DTO returned for claim operations.
type ClaimResponse struct {
	ID               uuid.UUID   `json:"id"`
	ItemID           uuid.UUID   `json:"item_id"`
	ClaimantID       uuid.UUID   `json:"claimant_id"`
	ClaimantName     string      `json:"claimant_name,omitempty"`
	ItemTitle        string      `json:"item_title,omitempty"`
	ProofDescription string      `json:"proof_description"`
	Status           ClaimStatus `json:"status"`
	CreatedAt        time.Time   `json:"created_at"`
	UpdatedAt        time.Time   `json:"updated_at"`
}

// ToResponse converts a Claim entity to a ClaimResponse DTO.
func (c *Claim) ToResponse() *ClaimResponse {
	if c == nil {
		return nil
	}
	return &ClaimResponse{
		ID:               c.ID,
		ItemID:           c.ItemID,
		ClaimantID:       c.ClaimantID,
		ClaimantName:     c.ClaimantName,
		ItemTitle:        c.ItemTitle,
		ProofDescription: c.ProofDescription,
		Status:           c.Status,
		CreatedAt:        c.CreatedAt,
		UpdatedAt:        c.UpdatedAt,
	}
}

// ToClaimResponseList transforms a slice of Claim entities into ClaimResponse DTOs.
func ToClaimResponseList(claims []Claim) []ClaimResponse {
	if len(claims) == 0 {
		return []ClaimResponse{}
	}
	out := make([]ClaimResponse, len(claims))
	for i := range claims {
		out[i] = *claims[i].ToResponse()
	}
	return out
}
