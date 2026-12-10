package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/MohammedaminSa/FindIt/backend/internal/models"
	"github.com/google/uuid"
)

type mockClaimRepo struct {
	createFunc       func(ctx context.Context, claim *models.Claim) error
	getByIDFunc      func(ctx context.Context, id uuid.UUID) (*models.Claim, error)
	getByItemFunc    func(ctx context.Context, itemID uuid.UUID) ([]models.Claim, error)
	getByUserFunc    func(ctx context.Context, claimantID uuid.UUID) ([]models.Claim, error)
	hasExistingFunc  func(ctx context.Context, itemID, claimantID uuid.UUID) (bool, error)
	approveTxFunc    func(ctx context.Context, claimID, itemID uuid.UUID) (*models.Claim, []uuid.UUID, error)
	rejectFunc       func(ctx context.Context, claimID uuid.UUID) (*models.Claim, error)
}

func (m *mockClaimRepo) CreateClaim(ctx context.Context, claim *models.Claim) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, claim)
	}
	return nil
}

func (m *mockClaimRepo) GetClaimByID(ctx context.Context, id uuid.UUID) (*models.Claim, error) {
	if m.getByIDFunc != nil {
		return m.getByIDFunc(ctx, id)
	}
	return nil, ErrClaimNotFound
}

func (m *mockClaimRepo) GetClaimsByItemID(ctx context.Context, itemID uuid.UUID) ([]models.Claim, error) {
	if m.getByItemFunc != nil {
		return m.getByItemFunc(ctx, itemID)
	}
	return []models.Claim{}, nil
}

func (m *mockClaimRepo) GetClaimsByClaimantID(ctx context.Context, claimantID uuid.UUID) ([]models.Claim, error) {
	if m.getByUserFunc != nil {
		return m.getByUserFunc(ctx, claimantID)
	}
	return []models.Claim{}, nil
}

func (m *mockClaimRepo) HasExistingClaim(ctx context.Context, itemID, claimantID uuid.UUID) (bool, error) {
	if m.hasExistingFunc != nil {
		return m.hasExistingFunc(ctx, itemID, claimantID)
	}
	return false, nil
}

func (m *mockClaimRepo) ApproveClaimTx(ctx context.Context, claimID, itemID uuid.UUID) (*models.Claim, []uuid.UUID, error) {
	if m.approveTxFunc != nil {
		return m.approveTxFunc(ctx, claimID, itemID)
	}
	return nil, nil, nil
}

func (m *mockClaimRepo) RejectClaim(ctx context.Context, claimID uuid.UUID) (*models.Claim, error) {
	if m.rejectFunc != nil {
		return m.rejectFunc(ctx, claimID)
	}
	return nil, nil
}

type mockNotifService struct {
	created []*models.Notification
}

func (m *mockNotifService) CreateNotification(
	ctx context.Context,
	userID uuid.UUID,
	notifType models.NotificationType,
	title, content string,
	referenceID *uuid.UUID,
) error {
	m.created = append(m.created, &models.Notification{
		UserID:      userID,
		Type:        notifType,
		Title:       title,
		Content:     content,
		ReferenceID: referenceID,
	})
	return nil
}

func (m *mockNotifService) GetUserNotifications(ctx context.Context, userID uuid.UUID, limit int) (*models.NotificationListResponse, error) {
	return &models.NotificationListResponse{}, nil
}

func (m *mockNotifService) MarkAsRead(ctx context.Context, notificationID, userID uuid.UUID) error {
	return nil
}

func (m *mockNotifService) MarkAllAsRead(ctx context.Context, userID uuid.UUID) error {
	return nil
}

func TestClaimService_SubmitAndReview(t *testing.T) {
	ctx := context.Background()
	ownerID := uuid.New()
	claimantID := uuid.New()
	otherClaimantID := uuid.New()
	itemID := uuid.New()
	claimID := uuid.New()

	itemRepo := &mockItemRepo{
		getByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Item, error) {
			return &models.Item{
				ID:     itemID,
				UserID: ownerID,
				Title:  "Lost AirPods Pro",
				Status: models.ItemStatusActive,
			}, nil
		},
	}

	t.Run("cannot claim own item", func(t *testing.T) {
		svc := NewClaimService(&mockClaimRepo{}, itemRepo)
		_, err := svc.SubmitClaim(ctx, itemID, ownerID, &models.CreateClaimRequest{
			ProofDescription: "This is my own item",
		})
		if !errors.Is(err, ErrCannotClaimOwnItem) {
			t.Errorf("expected ErrCannotClaimOwnItem, got %v", err)
		}
	})

	t.Run("duplicate claim blocked", func(t *testing.T) {
		claimRepo := &mockClaimRepo{
			hasExistingFunc: func(ctx context.Context, iid, cid uuid.UUID) (bool, error) {
				return true, nil
			},
		}
		svc := NewClaimService(claimRepo, itemRepo)
		_, err := svc.SubmitClaim(ctx, itemID, claimantID, &models.CreateClaimRequest{
			ProofDescription: "Engraved with MA",
		})
		if !errors.Is(err, ErrDuplicateClaim) {
			t.Errorf("expected ErrDuplicateClaim, got %v", err)
		}
	})

	t.Run("submit claim creates notification for owner", func(t *testing.T) {
		notifSvc := &mockNotifService{}
		claimRepo := &mockClaimRepo{
			createFunc: func(ctx context.Context, claim *models.Claim) error {
				claim.ID = claimID
				claim.CreatedAt = time.Now().UTC()
				return nil
			},
		}
		svc := NewClaimService(claimRepo, itemRepo, notifSvc)
		res, err := svc.SubmitClaim(ctx, itemID, claimantID, &models.CreateClaimRequest{
			ProofDescription: "Engraved with MA on the inside lid",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Status != models.ClaimStatusPending {
			t.Errorf("expected PENDING status, got %s", res.Status)
		}
		if len(notifSvc.created) != 1 || notifSvc.created[0].UserID != ownerID {
			t.Errorf("expected notification sent to owner %s, got %+v", ownerID, notifSvc.created)
		}
	})

	t.Run("non-owner cannot approve claim", func(t *testing.T) {
		claimRepo := &mockClaimRepo{
			getByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Claim, error) {
				return &models.Claim{
					ID:         claimID,
					ItemID:     itemID,
					ClaimantID: claimantID,
					Status:     models.ClaimStatusPending,
				}, nil
			},
		}
		svc := NewClaimService(claimRepo, itemRepo)
		_, err := svc.UpdateClaimStatus(ctx, claimID, claimantID, &models.UpdateClaimStatusRequest{
			Status: models.ClaimStatusApproved,
		})
		if !errors.Is(err, ErrUnauthorizedClaimAction) {
			t.Errorf("expected ErrUnauthorizedClaimAction, got %v", err)
		}
	})

	t.Run("owner approves claim and notifies approved and rejected claimants", func(t *testing.T) {
		notifSvc := &mockNotifService{}
		claimRepo := &mockClaimRepo{
			getByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Claim, error) {
				return &models.Claim{
					ID:         claimID,
					ItemID:     itemID,
					ClaimantID: claimantID,
					Status:     models.ClaimStatusPending,
				}, nil
			},
			approveTxFunc: func(ctx context.Context, cid, iid uuid.UUID) (*models.Claim, []uuid.UUID, error) {
				return &models.Claim{
					ID:         cid,
					ItemID:     iid,
					ClaimantID: claimantID,
					Status:     models.ClaimStatusApproved,
				}, []uuid.UUID{otherClaimantID}, nil
			},
		}

		svc := NewClaimService(claimRepo, itemRepo, notifSvc)
		res, err := svc.UpdateClaimStatus(ctx, claimID, ownerID, &models.UpdateClaimStatusRequest{
			Status: models.ClaimStatusApproved,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Status != models.ClaimStatusApproved {
			t.Errorf("expected APPROVED status, got %s", res.Status)
		}
		if len(notifSvc.created) != 2 {
			t.Fatalf("expected 2 notifications (approved + rejected), got %d", len(notifSvc.created))
		}
		if notifSvc.created[0].Type != models.NotificationTypeClaimApproved {
			t.Errorf("expected CLAIM_APPROVED notification, got %s", notifSvc.created[0].Type)
		}
		if notifSvc.created[1].Type != models.NotificationTypeClaimRejected || notifSvc.created[1].UserID != otherClaimantID {
			t.Errorf("expected CLAIM_REJECTED notification for %s, got %+v", otherClaimantID, notifSvc.created[1])
		}
	})
}
