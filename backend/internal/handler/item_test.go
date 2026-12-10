package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/MohammedaminSa/FindIt/backend/internal/middleware"
	"github.com/MohammedaminSa/FindIt/backend/internal/models"
	"github.com/MohammedaminSa/FindIt/backend/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type mockItemService struct {
	createFunc       func(ctx context.Context, userID uuid.UUID, req *models.CreateItemRequest) (*models.ItemResponse, error)
	getByIDFunc      func(ctx context.Context, id uuid.UUID) (*models.ItemResponse, error)
	searchFunc       func(ctx context.Context, filter models.ItemFilter) (*models.PaginatedItemsResponse, error)
	updateStatusFunc func(ctx context.Context, itemID, userID uuid.UUID, req *models.UpdateItemStatusRequest) (*models.ItemResponse, error)
	deleteFunc       func(ctx context.Context, itemID, userID uuid.UUID) error
}

func (m *mockItemService) CreateItem(ctx context.Context, userID uuid.UUID, req *models.CreateItemRequest) (*models.ItemResponse, error) {
	if m.createFunc != nil {
		return m.createFunc(ctx, userID, req)
	}
	return nil, nil
}

func (m *mockItemService) GetItemByID(ctx context.Context, id uuid.UUID) (*models.ItemResponse, error) {
	if m.getByIDFunc != nil {
		return m.getByIDFunc(ctx, id)
	}
	return nil, service.ErrItemNotFound
}

func (m *mockItemService) SearchItems(ctx context.Context, filter models.ItemFilter) (*models.PaginatedItemsResponse, error) {
	if m.searchFunc != nil {
		return m.searchFunc(ctx, filter)
	}
	return &models.PaginatedItemsResponse{Items: []models.ItemResponse{}}, nil
}

func (m *mockItemService) UpdateItemStatus(ctx context.Context, itemID, userID uuid.UUID, req *models.UpdateItemStatusRequest) (*models.ItemResponse, error) {
	if m.updateStatusFunc != nil {
		return m.updateStatusFunc(ctx, itemID, userID, req)
	}
	return nil, service.ErrItemNotFound
}

func (m *mockItemService) DeleteItem(ctx context.Context, itemID, userID uuid.UUID) error {
	if m.deleteFunc != nil {
		return m.deleteFunc(ctx, itemID, userID)
	}
	return nil
}

func injectTestUser(userID uuid.UUID) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(middleware.ContextUserIDKey, userID)
		c.Next()
	}
}

func TestItemHandler_Endpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	userID := uuid.New()
	itemID := uuid.New()
	now := time.Now().UTC()

	svc := &mockItemService{
		createFunc: func(ctx context.Context, uid uuid.UUID, req *models.CreateItemRequest) (*models.ItemResponse, error) {
			return &models.ItemResponse{
				ID:           itemID,
				UserID:       uid,
				Type:         req.Type,
				Title:        req.Title,
				Description:  req.Description,
				CategoryID:   req.CategoryID,
				LocationName: req.LocationName,
				Status:       models.ItemStatusActive,
				ImageURLs:    []string{},
				CreatedAt:    now,
				UpdatedAt:    now,
			}, nil
		},
		getByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.ItemResponse, error) {
			if id != itemID {
				return nil, service.ErrItemNotFound
			}
			return &models.ItemResponse{
				ID:     itemID,
				UserID: userID,
				Title:  "Lost iPhone 14",
				Status: models.ItemStatusActive,
			}, nil
		},
		searchFunc: func(ctx context.Context, filter models.ItemFilter) (*models.PaginatedItemsResponse, error) {
			return &models.PaginatedItemsResponse{
				Items:      []models.ItemResponse{{ID: itemID, Title: "Lost iPhone 14"}},
				Total:      1,
				Page:       filter.Page,
				Limit:      filter.Limit,
				TotalPages: 1,
			}, nil
		},
		updateStatusFunc: func(ctx context.Context, id, uid uuid.UUID, req *models.UpdateItemStatusRequest) (*models.ItemResponse, error) {
			return &models.ItemResponse{ID: id, UserID: uid, Status: req.Status}, nil
		},
	}

	h := NewItemHandler(svc)
	router := gin.New()
	v1 := router.Group("/api/v1")
	h.RegisterRoutes(v1, injectTestUser(userID))

	t.Run("POST /api/v1/items creates item", func(t *testing.T) {
		payload := map[string]any{
			"type":               "LOST",
			"title":              "Lost iPhone 14",
			"description":        "Black iPhone 14 in clear case",
			"category_id":        1,
			"location_name":      "Library",
			"date_lost_or_found": now.Add(-time.Hour).Format(time.RFC3339),
		}
		body, _ := json.Marshal(payload)
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/items", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("GET /api/v1/items searches items", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/items?q=iPhone&type=LOST&page=1&limit=10", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("GET /api/v1/items rejects invalid type filter", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/items?type=BOGUS", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", w.Code)
		}
	})

	t.Run("GET /api/v1/items/:id returns item", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/items/"+itemID.String(), nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
	})

	t.Run("PATCH /api/v1/items/:id/status updates status", func(t *testing.T) {
		body, _ := json.Marshal(map[string]string{"status": "RESOLVED"})
		req, _ := http.NewRequest(http.MethodPatch, "/api/v1/items/"+itemID.String()+"/status", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("DELETE /api/v1/items/:id deletes item", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodDelete, "/api/v1/items/"+itemID.String(), nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
	})
}
