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
	// ErrClaimNotFound is returned when a requested claim does not exist.
	ErrClaimNotFound = repository.ErrClaimNotFound
	// ErrDuplicateClaim is returned when a user submits a second claim on the same item.
	ErrDuplicateClaim = repository.ErrDuplicateClaim
	// ErrClaimNotPending is returned when reviewing a claim that was already approved or rejected.
	ErrClaimNotPending = repository.ErrClaimNotPending
	// ErrCannotClaimOwnItem is returned when an item reporter attempts to claim their own listing.
	ErrCannotClaimOwnItem = errors.New("you cannot submit a claim on your own item")
	// ErrItemNotClaimable is returned when claiming an item whose status is not ACTIVE.
	ErrItemNotClaimable = errors.New("this item is no longer active for claims")
	// ErrUnauthorizedClaimAction is returned when a non-owner attempts to review or list claims for an item.
	ErrUnauthorizedClaimAction = errors.New("only the item owner can review claims")
	// ErrInvalidClaimInput is returned when claim validation fails.
	ErrInvalidClaimInput = errors.New("invalid claim input")
)

// ClaimService defines business workflows for submitting and reviewing item ownership claims.
type ClaimService interface {
	SubmitClaim(ctx context.Context, itemID, claimantID uuid.UUID, req *models.CreateClaimRequest) (*models.ClaimResponse, error)
	GetItemClaims(ctx context.Context, itemID, requesterID uuid.UUID) ([]models.ClaimResponse, error)
	GetMyClaims(ctx context.Context, claimantID uuid.UUID) ([]models.ClaimResponse, error)
	UpdateClaimStatus(ctx context.Context, claimID, reviewerID uuid.UUID, req *models.UpdateClaimStatusRequest) (*models.ClaimResponse, error)
}

// DefaultClaimService implements ClaimService.
type DefaultClaimService struct {
	claimRepo repository.ClaimRepository
	itemRepo  repository.ItemRepository
	notifSvc  NotificationService
}

// NewClaimService constructs a new DefaultClaimService.
func NewClaimService(
	claimRepo repository.ClaimRepository,
	itemRepo repository.ItemRepository,
	notifSvc ...NotificationService,
) *DefaultClaimService {
	var ns NotificationService
	if len(notifSvc) > 0 {
		ns = notifSvc[0]
	}
	return &DefaultClaimService{
		claimRepo: claimRepo,
		itemRepo:  itemRepo,
		notifSvc:  ns,
	}
}

// SubmitClaim validates ownership rules, prevents duplicates, creates the claim, and notifies the item owner.
func (s *DefaultClaimService) SubmitClaim(
	ctx context.Context,
	itemID, claimantID uuid.UUID,
	req *models.CreateClaimRequest,
) (*models.ClaimResponse, error) {
	if itemID == uuid.Nil {
		return nil, ErrItemNotFound
	}
	if claimantID == uuid.Nil {
		return nil, ErrUnauthorizedClaimAction
	}
	if req == nil {
		return nil, ErrNilRequest
	}
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidClaimInput, err)
	}

	item, err := s.itemRepo.GetItemByID(ctx, itemID)
	if err != nil {
		return nil, err
	}

	if item.UserID == claimantID {
		return nil, ErrCannotClaimOwnItem
	}
	if item.Status != models.ItemStatusActive {
		return nil, ErrItemNotClaimable
	}

	exists, err := s.claimRepo.HasExistingClaim(ctx, itemID, claimantID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrDuplicateClaim
	}

	claim := &models.Claim{
		ItemID:           itemID,
		ClaimantID:       claimantID,
		ItemTitle:        item.Title,
		ProofDescription: strings.TrimSpace(req.ProofDescription),
		Status:           models.ClaimStatusPending,
	}

	if err := s.claimRepo.CreateClaim(ctx, claim); err != nil {
		return nil, err
	}

	if s.notifSvc != nil {
		refID := item.ID
		_ = s.notifSvc.CreateNotification(
			ctx,
			item.UserID,
			models.NotificationTypeClaimSubmitted,
			"New Ownership Claim",
			fmt.Sprintf("Someone submitted a claim for \"%s\". Review their proof.", item.Title),
			&refID,
		)
	}

	return claim.ToResponse(), nil
}

// GetItemClaims lists all claims submitted for an item (restricted to the item owner).
func (s *DefaultClaimService) GetItemClaims(ctx context.Context, itemID, requesterID uuid.UUID) ([]models.ClaimResponse, error) {
	if itemID == uuid.Nil {
		return nil, ErrItemNotFound
	}

	item, err := s.itemRepo.GetItemByID(ctx, itemID)
	if err != nil {
		return nil, err
	}

	if item.UserID != requesterID {
		return nil, ErrUnauthorizedClaimAction
	}

	claims, err := s.claimRepo.GetClaimsByItemID(ctx, itemID)
	if err != nil {
		return nil, err
	}

	return models.ToClaimResponseList(claims), nil
}

// GetMyClaims returns all claims submitted by the authenticated user.
func (s *DefaultClaimService) GetMyClaims(ctx context.Context, claimantID uuid.UUID) ([]models.ClaimResponse, error) {
	if claimantID == uuid.Nil {
		return nil, ErrUnauthorizedClaimAction
	}

	claims, err := s.claimRepo.GetClaimsByClaimantID(ctx, claimantID)
	if err != nil {
		return nil, err
	}

	return models.ToClaimResponseList(claims), nil
}

// UpdateClaimStatus approves or rejects a pending claim (item owner only).
// Approving transitions the item to CLAIMED and rejects competing pending claims atomically.
func (s *DefaultClaimService) UpdateClaimStatus(
	ctx context.Context,
	claimID, reviewerID uuid.UUID,
	req *models.UpdateClaimStatusRequest,
) (*models.ClaimResponse, error) {
	if claimID == uuid.Nil {
		return nil, ErrClaimNotFound
	}
	if req == nil {
		return nil, ErrNilRequest
	}
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidClaimInput, err)
	}

	claim, err := s.claimRepo.GetClaimByID(ctx, claimID)
	if err != nil {
		return nil, err
	}

	item, err := s.itemRepo.GetItemByID(ctx, claim.ItemID)
	if err != nil {
		return nil, err
	}

	if item.UserID != reviewerID {
		return nil, ErrUnauthorizedClaimAction
	}
	if claim.Status != models.ClaimStatusPending {
		return nil, ErrClaimNotPending
	}

	if req.Status == models.ClaimStatusApproved {
		if item.Status != models.ItemStatusActive {
			return nil, ErrItemNotClaimable
		}

		approved, rejectedClaimants, err := s.claimRepo.ApproveClaimTx(ctx, claimID, item.ID)
		if err != nil {
			return nil, err
		}

		if s.notifSvc != nil {
			refID := item.ID
			_ = s.notifSvc.CreateNotification(
				ctx,
				claim.ClaimantID,
				models.NotificationTypeClaimApproved,
				"Claim Approved!",
				fmt.Sprintf("Your ownership claim for \"%s\" was approved. Message the finder to coordinate pickup.", item.Title),
				&refID,
			)
			for _, rejectedUserID := range rejectedClaimants {
				_ = s.notifSvc.CreateNotification(
					ctx,
					rejectedUserID,
					models.NotificationTypeClaimRejected,
					"Claim Update",
					fmt.Sprintf("Another claim for \"%s\" was approved.", item.Title),
					&refID,
				)
			}
		}

		return approved.ToResponse(), nil
	}

	rejected, err := s.claimRepo.RejectClaim(ctx, claimID)
	if err != nil {
		return nil, err
	}

	if s.notifSvc != nil {
		refID := item.ID
		_ = s.notifSvc.CreateNotification(
			ctx,
			claim.ClaimantID,
			models.NotificationTypeClaimRejected,
			"Claim Rejected",
			fmt.Sprintf("Your claim for \"%s\" was not approved.", item.Title),
			&refID,
		)
	}

	return rejected.ToResponse(), nil
}
