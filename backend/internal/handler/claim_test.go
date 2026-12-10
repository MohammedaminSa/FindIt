package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MohammedaminSa/FindIt/backend/internal/models"
	"github.com/MohammedaminSa/FindIt/backend/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type mockClaimService struct {
	submitFunc    func(ctx context.Context, itemID, claimantID uuid.UUID, req *models.CreateClaimRequest) (*models.ClaimResponse, error)
	getItemFunc   func(ctx context.Context, itemID, requesterID uuid.UUID) ([]models.ClaimResponse, error)
	getMyFunc     func(ctx context.Context, claimantID uuid.UUID) ([]models.ClaimResponse, error)
	updateFunc    func(ctx context.Context, claimID, reviewerID uuid.UUID, req *models.UpdateClaimStatusRequest) (*models.ClaimResponse, error)
}

func (m *mockClaimService) SubmitClaim(ctx context.Context, itemID, claimantID uuid.UUID, req *models.CreateClaimRequest) (*models.ClaimResponse, error) {
	if m.submitFunc != nil {
		return m.submitFunc(ctx, itemID, claimantID, req)
	}
	return nil, nil
}

func (m *mockClaimService) GetItemClaims(ctx context.Context, itemID, requesterID uuid.UUID) ([]models.ClaimResponse, error) {
	if m.getItemFunc != nil {
		return m.getItemFunc(ctx, itemID, requesterID)
	}
	return []models.ClaimResponse{}, nil
}

func (m *mockClaimService) GetMyClaims(ctx context.Context, claimantID uuid.UUID) ([]models.ClaimResponse, error) {
	if m.getMyFunc != nil {
		return m.getMyFunc(ctx, claimantID)
	}
	return []models.ClaimResponse{}, nil
}

func (m *mockClaimService) UpdateClaimStatus(ctx context.Context, claimID, reviewerID uuid.UUID, req *models.UpdateClaimStatusRequest) (*models.ClaimResponse, error) {
	if m.updateFunc != nil {
		return m.updateFunc(ctx, claimID, reviewerID, req)
	}
	return nil, nil
}

func TestClaimHandler_Endpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	userID := uuid.New()
	itemID := uuid.New()
	claimID := uuid.New()

	svc := &mockClaimService{
		submitFunc: func(ctx context.Context, iid, cid uuid.UUID, req *models.CreateClaimRequest) (*models.ClaimResponse, error) {
			return &models.ClaimResponse{
				ID:               claimID,
				ItemID:           iid,
				ClaimantID:       cid,
				ProofDescription: req.ProofDescription,
				Status:           models.ClaimStatusPending,
			}, nil
		},
		getItemFunc: func(ctx context.Context, iid, rid uuid.UUID) ([]models.ClaimResponse, error) {
			return []models.ClaimResponse{{ID: claimID, ItemID: iid, Status: models.ClaimStatusPending}}, nil
		},
		updateFunc: func(ctx context.Context, cid, rid uuid.UUID, req *models.UpdateClaimStatusRequest) (*models.ClaimResponse, error) {
			return &models.ClaimResponse{ID: cid, Status: req.Status}, nil
		},
	}

	h := NewClaimHandler(svc)
	router := gin.New()
	v1 := router.Group("/api/v1")
	h.RegisterRoutes(v1, injectTestUser(userID))

	t.Run("POST /api/v1/items/:id/claims", func(t *testing.T) {
		body, _ := json.Marshal(map[string]string{"proof_description": "Photo of my dog on lock screen"})
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/items/"+itemID.String()+"/claims", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("GET /api/v1/items/:id/claims", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/items/"+itemID.String()+"/claims", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
	})

	t.Run("PATCH /api/v1/claims/:id/status", func(t *testing.T) {
		body, _ := json.Marshal(map[string]string{"status": "APPROVED"})
		req, _ := http.NewRequest(http.MethodPatch, "/api/v1/claims/"+claimID.String()+"/status", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("duplicate claim returns 409 Conflict", func(t *testing.T) {
		dupSvc := &mockClaimService{
			submitFunc: func(ctx context.Context, iid, cid uuid.UUID, req *models.CreateClaimRequest) (*models.ClaimResponse, error) {
				return nil, service.ErrDuplicateClaim
			},
		}
		dupHandler := NewClaimHandler(dupSvc)
		dupRouter := gin.New()
		dupHandler.RegisterRoutes(dupRouter.Group("/api/v1"), injectTestUser(userID))

		body, _ := json.Marshal(map[string]string{"proof_description": "Duplicate proof here"})
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/items/"+itemID.String()+"/claims", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		dupRouter.ServeHTTP(w, req)

		if w.Code != http.StatusConflict {
			t.Fatalf("expected 409, got %d", w.Code)
		}
	})
}
