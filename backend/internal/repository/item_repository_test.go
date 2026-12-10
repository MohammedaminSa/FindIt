package repository

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/MohammedaminSa/FindIt/backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestPostgresItemRepository_CreateItem(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	itemID := uuid.New()
	userID := uuid.New()

	t.Run("success", func(t *testing.T) {
		mockDB := &mockDBTX{
			queryRowFunc: func(ctx context.Context, sql string, args ...any) pgx.Row {
				return &mockRow{
					scanFunc: func(dest ...any) error {
						*dest[0].(*uuid.UUID) = itemID
						*dest[1].(*models.ItemStatus) = models.ItemStatusActive
						*dest[2].(*time.Time) = now
						*dest[3].(*time.Time) = now
						return nil
					},
				}
			},
		}

		repo := NewItemRepository(mockDB)
		item := &models.Item{
			UserID:          userID,
			Type:            models.ItemTypeLost,
			Title:           "Lost MacBook Pro",
			Description:     "Space Gray 14 inch MacBook Pro",
			CategoryID:      1,
			LocationName:    "Main Library",
			DateLostOrFound: now.Add(-2 * time.Hour),
		}

		if err := repo.CreateItem(ctx, item); err != nil {
			t.Fatalf("unexpected error creating item: %v", err)
		}
		if item.ID != itemID {
			t.Errorf("expected item ID %s, got %s", itemID, item.ID)
		}
		if item.Status != models.ItemStatusActive {
			t.Errorf("expected status ACTIVE, got %s", item.Status)
		}
	})

	t.Run("foreign key category not found", func(t *testing.T) {
		mockDB := &mockDBTX{
			queryRowFunc: func(ctx context.Context, sql string, args ...any) pgx.Row {
				return &mockRow{
					scanFunc: func(dest ...any) error {
						return &pgconn.PgError{Code: "23503", ConstraintName: "items_category_id_fkey"}
					},
				}
			},
		}

		repo := NewItemRepository(mockDB)
		err := repo.CreateItem(ctx, &models.Item{
			UserID:          userID,
			Type:            models.ItemTypeLost,
			Title:           "Lost Phone",
			Description:     "iPhone 15",
			CategoryID:      999,
			LocationName:    "Campus",
			DateLostOrFound: now,
		})

		if !errors.Is(err, ErrCategoryNotFound) {
			t.Errorf("expected ErrCategoryNotFound, got %v", err)
		}
	})

	t.Run("nil db returns ErrNilDatabase", func(t *testing.T) {
		repo := NewItemRepository(nil)
		if err := repo.CreateItem(ctx, &models.Item{}); !errors.Is(err, ErrNilDatabase) {
			t.Errorf("expected ErrNilDatabase, got %v", err)
		}
	})

	t.Run("nil item returns ErrNilItem", func(t *testing.T) {
		repo := NewItemRepository(&mockDBTX{})
		if err := repo.CreateItem(ctx, nil); !errors.Is(err, ErrNilItem) {
			t.Errorf("expected ErrNilItem, got %v", err)
		}
	})
}

func TestPostgresItemRepository_GetItemByID(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	itemID := uuid.New()
	userID := uuid.New()

	t.Run("success", func(t *testing.T) {
		mockDB := &mockDBTX{
			queryRowFunc: func(ctx context.Context, sql string, args ...any) pgx.Row {
				return &mockRow{
					scanFunc: func(dest ...any) error {
						*dest[0].(*uuid.UUID) = itemID
						*dest[1].(*uuid.UUID) = userID
						*dest[2].(*string) = "Alice"
						*dest[3].(*models.ItemType) = models.ItemTypeFound
						*dest[4].(*string) = "Found Keys"
						*dest[5].(*string) = "Set of 3 brass keys"
						*dest[6].(*int64) = 3
						*dest[7].(*string) = "Keys"
						*dest[8].(*string) = "vpn_key"
						*dest[9].(**time.Time) = &now
						*dest[10].(*string) = "Student Union"
						*dest[11].(**float64) = nil
						*dest[12].(**float64) = nil
						*dest[13].(*time.Time) = now
						*dest[14].(*models.ItemStatus) = models.ItemStatusActive
						*dest[15].(*[]string) = []string{"/uploads/keys.jpg"}
						*dest[16].(*time.Time) = now
						*dest[17].(*time.Time) = now
						return nil
					},
				}
			},
		}

		repo := NewItemRepository(mockDB)
		item, err := repo.GetItemByID(ctx, itemID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if item.ID != itemID || item.ReporterName != "Alice" || item.Category == nil || item.Category.Name != "Keys" {
			t.Errorf("unexpected item scanned: %+v", item)
		}
	})

	t.Run("not found", func(t *testing.T) {
		mockDB := &mockDBTX{
			queryRowFunc: func(ctx context.Context, sql string, args ...any) pgx.Row {
				return &mockRow{
					scanFunc: func(dest ...any) error {
						return pgx.ErrNoRows
					},
				}
			},
		}

		repo := NewItemRepository(mockDB)
		_, err := repo.GetItemByID(ctx, itemID)
		if !errors.Is(err, ErrItemNotFound) {
			t.Errorf("expected ErrItemNotFound, got %v", err)
		}
	})
}

func TestPostgresItemRepository_DeleteItem(t *testing.T) {
	ctx := context.Background()
	itemID := uuid.New()

	t.Run("success", func(t *testing.T) {
		mockDB := &mockDBTX{
			execFunc: func(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
				return pgconn.NewCommandTag("DELETE 1"), nil
			},
		}
		repo := NewItemRepository(mockDB)
		if err := repo.DeleteItem(ctx, itemID); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("not found", func(t *testing.T) {
		mockDB := &mockDBTX{
			execFunc: func(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
				return pgconn.NewCommandTag("DELETE 0"), nil
			},
		}
		repo := NewItemRepository(mockDB)
		if err := repo.DeleteItem(ctx, itemID); !errors.Is(err, ErrItemNotFound) {
			t.Errorf("expected ErrItemNotFound, got %v", err)
		}
	})
}

func TestBuildItemSearchQueries(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	userID := uuid.New()

	t.Run("full-text search with multi-criteria filters", func(t *testing.T) {
		filter := models.ItemFilter{
			Query:      "iPhone 14",
			Type:       models.ItemTypeLost,
			CategoryID: 1,
			City:       "Downtown",
			Status:     models.ItemStatusActive,
			UserID:     userID,
			DateFrom:   &from,
			DateTo:     &to,
			Page:       2,
			Limit:      10,
		}

		countSQL, countArgs, dataSQL, dataArgs := BuildItemSearchQueries(filter)

		if !strings.Contains(countSQL, "websearch_to_tsquery('english', $1)") {
			t.Errorf("expected GIN full-text query in countSQL, got: %s", countSQL)
		}
		if len(countArgs) != 8 {
			t.Errorf("expected 8 count args, got %d", len(countArgs))
		}
		if !strings.Contains(dataSQL, "ts_rank(") {
			t.Errorf("expected ts_rank ordering in dataSQL, got: %s", dataSQL)
		}
		if !strings.Contains(dataSQL, "LIMIT $9 OFFSET $10") {
			t.Errorf("expected pagination LIMIT $9 OFFSET $10 in dataSQL, got: %s", dataSQL)
		}
		if len(dataArgs) != 10 {
			t.Errorf("expected 10 data args, got %d", len(dataArgs))
		}
		if dataArgs[8] != 10 || dataArgs[9] != 10 {
			t.Errorf("expected limit=10 offset=10, got %v, %v", dataArgs[8], dataArgs[9])
		}
	})

	t.Run("default browse without query", func(t *testing.T) {
		filter := models.ItemFilter{}
		countSQL, countArgs, dataSQL, dataArgs := BuildItemSearchQueries(filter)

		if strings.Contains(countSQL, "WHERE") {
			t.Errorf("expected no WHERE clause for empty filter, got: %s", countSQL)
		}
		if len(countArgs) != 0 {
			t.Errorf("expected 0 count args, got %d", len(countArgs))
		}
		if strings.Contains(dataSQL, "ts_rank") {
			t.Errorf("did not expect ts_rank when query is empty, got: %s", dataSQL)
		}
		if !strings.Contains(dataSQL, "ORDER BY i.created_at DESC") {
			t.Errorf("expected chronological ordering, got: %s", dataSQL)
		}
		if len(dataArgs) != 2 || dataArgs[0] != 20 || dataArgs[1] != 0 {
			t.Errorf("expected default limit=20 offset=0, got %v", dataArgs)
		}
	})
}
