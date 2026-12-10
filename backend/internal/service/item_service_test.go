package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/MohammedaminSa/FindIt/backend/internal/models"
	"github.com/MohammedaminSa/FindIt/backend/internal/repository"
	"github.com/google/uuid"
)

type mockItemRepo struct {
	createFunc       func(ctx context.Context, item *models.Item) error
	getByIDFunc      func(ctx context.Context, id uuid.UUID) (*models.Item, error)
	updateStatusFunc func(ctx context.Context, id uuid.UUID, status models.ItemStatus) (*models.Item, error)
	deleteFunc       func(ctx context.Context, id uuid.UUID) error
	searchFunc       func(ctx context.Context, filter models.ItemFilter) ([]models.Item, int64, error)
}

func (m *mockItemRepo) CreateItem(ctx context.Context, item *models.Item) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, item)
	}
	return nil
}

func (m *mockItemRepo) GetItemByID(ctx context.Context, id uuid.UUID) (*models.Item, error) {
	if m.getByIDFunc != nil {
		return m.getByIDFunc(ctx, id)
	}
	return nil, repository.ErrItemNotFound
}

func (m *mockItemRepo) UpdateItemStatus(ctx context.Context, id uuid.UUID, status models.ItemStatus) (*models.Item, error) {
	if m.updateStatusFunc != nil {
		return m.updateStatusFunc(ctx, id, status)
	}
	return nil, repository.ErrItemNotFound
}

func (m *mockItemRepo) DeleteItem(ctx context.Context, id uuid.UUID) error {
	if m.deleteFunc != nil {
		return m.deleteFunc(ctx, id)
	}
	return nil
}

func (m *mockItemRepo) SearchItems(ctx context.Context, filter models.ItemFilter) ([]models.Item, int64, error) {
	if m.searchFunc != nil {
		return m.searchFunc(ctx, filter)
	}
	return []models.Item{}, 0, nil
}

type mockCategoryRepoForItem struct {
	getByIDFunc func(ctx context.Context, id int64) (*models.Category, error)
}

func (m *mockCategoryRepoForItem) GetAllCategories(ctx context.Context) ([]models.Category, error) {
	return nil, nil
}

func (m *mockCategoryRepoForItem) GetCategoryByID(ctx context.Context, id int64) (*models.Category, error) {
	if m.getByIDFunc != nil {
		return m.getByIDFunc(ctx, id)
	}
	return &models.Category{ID: id, Name: "Electronics", Icon: "devices"}, nil
}

func TestItemService_CreateItem(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()

	t.Run("success", func(t *testing.T) {
		itemRepo := &mockItemRepo{
			createFunc: func(ctx context.Context, item *models.Item) error {
				item.ID = uuid.New()
				item.CreatedAt = now
				item.UpdatedAt = now
				return nil
			},
		}
		catRepo := &mockCategoryRepoForItem{}
		svc := NewItemService(itemRepo, catRepo)

		res, err := svc.CreateItem(ctx, userID, &models.CreateItemRequest{
			Type:            models.ItemTypeLost,
			Title:           "Lost iPhone 14",
			Description:     "Midnight black iPhone 14 Pro in clear case",
			CategoryID:      1,
			LocationName:    "Central Library",
			DateLostOrFound: now.Add(-1 * time.Hour),
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Status != models.ItemStatusActive {
			t.Errorf("expected ACTIVE status, got %s", res.Status)
		}
		if res.Category == nil || res.Category.Name != "Electronics" {
			t.Errorf("expected Electronics category attached, got %+v", res.Category)
		}
	})

	t.Run("invalid category fails", func(t *testing.T) {
		svc := NewItemService(&mockItemRepo{}, &mockCategoryRepoForItem{
			getByIDFunc: func(ctx context.Context, id int64) (*models.Category, error) {
				return nil, repository.ErrCategoryNotFound
			},
		})

		_, err := svc.CreateItem(ctx, userID, &models.CreateItemRequest{
			Type:            models.ItemTypeLost,
			Title:           "Lost iPhone 14",
			Description:     "Midnight black iPhone 14 Pro",
			CategoryID:      999,
			LocationName:    "Library",
			DateLostOrFound: now.Add(-1 * time.Hour),
		})
		if !errors.Is(err, ErrCategoryNotFound) {
			t.Errorf("expected ErrCategoryNotFound, got %v", err)
		}
	})

	t.Run("validation failure", func(t *testing.T) {
		svc := NewItemService(&mockItemRepo{}, &mockCategoryRepoForItem{})
		_, err := svc.CreateItem(ctx, userID, &models.CreateItemRequest{
			Type:            models.ItemType("BAD"),
			Title:           "Hi",
			Description:     "Short",
			CategoryID:      1,
			LocationName:    "A",
			DateLostOrFound: now,
		})
		if !errors.Is(err, ErrInvalidItemInput) {
			t.Errorf("expected ErrInvalidItemInput, got %v", err)
		}
	})
}

func TestItemService_UpdateAndDeleteOwnership(t *testing.T) {
	ctx := context.Background()
	ownerID := uuid.New()
	otherUserID := uuid.New()
	itemID := uuid.New()

	itemRepo := &mockItemRepo{
		getByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Item, error) {
			return &models.Item{
				ID:     itemID,
				UserID: ownerID,
				Status: models.ItemStatusActive,
			}, nil
		},
		updateStatusFunc: func(ctx context.Context, id uuid.UUID, status models.ItemStatus) (*models.Item, error) {
			return &models.Item{
				ID:     itemID,
				UserID: ownerID,
				Status: status,
			}, nil
		},
	}

	svc := NewItemService(itemRepo, nil)

	t.Run("non-owner cannot update status", func(t *testing.T) {
		_, err := svc.UpdateItemStatus(ctx, itemID, otherUserID, &models.UpdateItemStatusRequest{
			Status: models.ItemStatusResolved,
		})
		if !errors.Is(err, ErrUnauthorizedItemAction) {
			t.Errorf("expected ErrUnauthorizedItemAction, got %v", err)
		}
	})

	t.Run("owner can update status", func(t *testing.T) {
		res, err := svc.UpdateItemStatus(ctx, itemID, ownerID, &models.UpdateItemStatusRequest{
			Status: models.ItemStatusResolved,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Status != models.ItemStatusResolved {
			t.Errorf("expected RESOLVED status, got %s", res.Status)
		}
	})

	t.Run("non-owner cannot delete item", func(t *testing.T) {
		err := svc.DeleteItem(ctx, itemID, otherUserID)
		if !errors.Is(err, ErrUnauthorizedItemAction) {
			t.Errorf("expected ErrUnauthorizedItemAction, got %v", err)
		}
	})

	t.Run("owner can delete item", func(t *testing.T) {
		if err := svc.DeleteItem(ctx, itemID, ownerID); err != nil {
			t.Fatalf("unexpected error deleting item: %v", err)
		}
	})
}

func TestItemService_SearchItemsPagination(t *testing.T) {
	ctx := context.Background()
	itemRepo := &mockItemRepo{
		searchFunc: func(ctx context.Context, filter models.ItemFilter) ([]models.Item, int64, error) {
			return []models.Item{
				{ID: uuid.New(), Title: "Lost iPhone"},
				{ID: uuid.New(), Title: "Found iPhone"},
			}, 25, nil
		},
	}

	svc := NewItemService(itemRepo, nil)
	res, err := svc.SearchItems(ctx, models.ItemFilter{Query: "iPhone", Page: 1, Limit: 10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Total != 25 || res.TotalPages != 3 || len(res.Items) != 2 {
		t.Errorf("unexpected pagination metadata: %+v", res)
	}
}
