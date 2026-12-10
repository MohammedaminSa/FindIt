package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/MohammedaminSa/FindIt/backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	// ErrItemNotFound is returned when a requested item record cannot be found.
	ErrItemNotFound = errors.New("item not found")
	// ErrNilItem is returned when a nil item pointer is provided.
	ErrNilItem = errors.New("item cannot be nil")
)

// ItemRepository defines the persistence operations for lost and found items.
type ItemRepository interface {
	CreateItem(ctx context.Context, item *models.Item) error
	GetItemByID(ctx context.Context, id uuid.UUID) (*models.Item, error)
	UpdateItemStatus(ctx context.Context, id uuid.UUID, status models.ItemStatus) (*models.Item, error)
	DeleteItem(ctx context.Context, id uuid.UUID) error
	SearchItems(ctx context.Context, filter models.ItemFilter) ([]models.Item, int64, error)
}

// PostgresItemRepository implements ItemRepository using PostgreSQL.
type PostgresItemRepository struct {
	db DBTX
}

// NewItemRepository constructs a new PostgresItemRepository.
func NewItemRepository(db DBTX) *PostgresItemRepository {
	return &PostgresItemRepository{db: db}
}

// CreateItem inserts a new lost/found item into PostgreSQL and populates generated fields.
func (r *PostgresItemRepository) CreateItem(ctx context.Context, item *models.Item) error {
	if r.db == nil {
		return ErrNilDatabase
	}
	if item == nil {
		return ErrNilItem
	}

	if item.Status == "" {
		item.Status = models.ItemStatusActive
	}
	if item.ImageURLs == nil {
		item.ImageURLs = []string{}
	}

	query := `
		INSERT INTO items (
			id, user_id, type, title, description, category_id,
			location_name, latitude, longitude, date_lost_or_found, status, image_urls
		)
		VALUES (
			COALESCE(NULLIF($1, '00000000-0000-0000-0000-000000000000'::uuid), gen_random_uuid()),
			$2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
		)
		RETURNING id, status, created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query,
		item.ID,
		item.UserID,
		item.Type,
		strings.TrimSpace(item.Title),
		strings.TrimSpace(item.Description),
		item.CategoryID,
		strings.TrimSpace(item.LocationName),
		item.Latitude,
		item.Longitude,
		item.DateLostOrFound,
		item.Status,
		item.ImageURLs,
	).Scan(&item.ID, &item.Status, &item.CreatedAt, &item.UpdatedAt)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			if strings.Contains(pgErr.ConstraintName, "category") {
				return ErrCategoryNotFound
			}
			if strings.Contains(pgErr.ConstraintName, "user") {
				return ErrUserNotFound
			}
		}
		return fmt.Errorf("failed to create item: %w", err)
	}

	return nil
}

// GetItemByID retrieves a single item by its UUID, enriched with reporter and category details.
func (r *PostgresItemRepository) GetItemByID(ctx context.Context, id uuid.UUID) (*models.Item, error) {
	if r.db == nil {
		return nil, ErrNilDatabase
	}
	if id == uuid.Nil {
		return nil, ErrItemNotFound
	}

	query := `
		SELECT
			i.id, i.user_id, COALESCE(u.name, ''), i.type, i.title, i.description,
			i.category_id, COALESCE(c.name, ''), COALESCE(c.icon, ''), c.created_at,
			i.location_name, i.latitude, i.longitude, i.date_lost_or_found,
			i.status, i.image_urls, i.created_at, i.updated_at
		FROM items i
		LEFT JOIN users u ON u.id = i.user_id
		LEFT JOIN categories c ON c.id = i.category_id
		WHERE i.id = $1
		LIMIT 1
	`

	item, err := scanItemRow(r.db.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrItemNotFound
		}
		return nil, fmt.Errorf("failed to get item by id: %w", err)
	}

	return item, nil
}

// UpdateItemStatus updates the operational lifecycle status of an item.
func (r *PostgresItemRepository) UpdateItemStatus(ctx context.Context, id uuid.UUID, status models.ItemStatus) (*models.Item, error) {
	if r.db == nil {
		return nil, ErrNilDatabase
	}
	if id == uuid.Nil {
		return nil, ErrItemNotFound
	}

	query := `
		UPDATE items
		SET status = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
		RETURNING id
	`

	var updatedID uuid.UUID
	err := r.db.QueryRow(ctx, query, status, id).Scan(&updatedID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrItemNotFound
		}
		return nil, fmt.Errorf("failed to update item status: %w", err)
	}

	return r.GetItemByID(ctx, updatedID)
}

// DeleteItem removes an item listing by UUID.
func (r *PostgresItemRepository) DeleteItem(ctx context.Context, id uuid.UUID) error {
	if r.db == nil {
		return ErrNilDatabase
	}
	if id == uuid.Nil {
		return ErrItemNotFound
	}

	tag, err := r.db.Exec(ctx, `DELETE FROM items WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("failed to delete item: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrItemNotFound
	}
	return nil
}

// SearchItems performs full-text search, multi-criteria filtering, and paginated retrieval.
func (r *PostgresItemRepository) SearchItems(ctx context.Context, filter models.ItemFilter) ([]models.Item, int64, error) {
	if r.db == nil {
		return nil, 0, ErrNilDatabase
	}

	filter.Normalize()

	countQuery, countArgs, dataQuery, dataArgs := BuildItemSearchQueries(filter)

	var total int64
	if err := r.db.QueryRow(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count search items: %w", err)
	}

	if total == 0 {
		return []models.Item{}, 0, nil
	}

	rows, err := r.db.Query(ctx, dataQuery, dataArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query search items: %w", err)
	}
	defer rows.Close()

	items := make([]models.Item, 0)
	for rows.Next() {
		item, err := scanItemRow(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan item row: %w", err)
		}
		items = append(items, *item)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("rows iteration error: %w", err)
	}

	return items, total, nil
}

// BuildItemSearchQueries constructs parameterized COUNT and SELECT queries for full-text search and filtering.
func BuildItemSearchQueries(filter models.ItemFilter) (string, []any, string, []any) {
	filter.Normalize()

	conditions := make([]string, 0)
	args := make([]any, 0)
	paramIdx := 1
	tsQueryParam := 0

	if filter.Query != "" {
		conditions = append(conditions, fmt.Sprintf("to_tsvector('english', i.title || ' ' || i.description) @@ websearch_to_tsquery('english', $%d)", paramIdx))
		args = append(args, filter.Query)
		tsQueryParam = paramIdx
		paramIdx++
	}

	if filter.Type != "" && filter.Type.IsValid() {
		conditions = append(conditions, fmt.Sprintf("i.type = $%d", paramIdx))
		args = append(args, filter.Type)
		paramIdx++
	}

	if filter.CategoryID > 0 {
		conditions = append(conditions, fmt.Sprintf("i.category_id = $%d", paramIdx))
		args = append(args, filter.CategoryID)
		paramIdx++
	}

	if filter.City != "" {
		conditions = append(conditions, fmt.Sprintf("i.location_name ILIKE '%%' || $%d || '%%'", paramIdx))
		args = append(args, filter.City)
		paramIdx++
	}

	if filter.Status != "" && filter.Status.IsValid() {
		conditions = append(conditions, fmt.Sprintf("i.status = $%d", paramIdx))
		args = append(args, filter.Status)
		paramIdx++
	}

	if filter.UserID != uuid.Nil {
		conditions = append(conditions, fmt.Sprintf("i.user_id = $%d", paramIdx))
		args = append(args, filter.UserID)
		paramIdx++
	}

	if filter.DateFrom != nil && !filter.DateFrom.IsZero() {
		conditions = append(conditions, fmt.Sprintf("i.date_lost_or_found >= $%d", paramIdx))
		args = append(args, *filter.DateFrom)
		paramIdx++
	}

	if filter.DateTo != nil && !filter.DateTo.IsZero() {
		conditions = append(conditions, fmt.Sprintf("i.date_lost_or_found <= $%d", paramIdx))
		args = append(args, *filter.DateTo)
		paramIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	countQuery := "SELECT COUNT(*) FROM items i" + whereClause
	countArgs := make([]any, len(args))
	copy(countArgs, args)

	orderBy := "i.created_at DESC"
	if tsQueryParam > 0 {
		orderBy = fmt.Sprintf("ts_rank(to_tsvector('english', i.title || ' ' || i.description), websearch_to_tsquery('english', $%d)) DESC, i.created_at DESC", tsQueryParam)
	}

	dataArgs := make([]any, len(args), len(args)+2)
	copy(dataArgs, args)
	dataArgs = append(dataArgs, filter.Limit, filter.Offset())

	dataQuery := fmt.Sprintf(`
		SELECT
			i.id, i.user_id, COALESCE(u.name, ''), i.type, i.title, i.description,
			i.category_id, COALESCE(c.name, ''), COALESCE(c.icon, ''), c.created_at,
			i.location_name, i.latitude, i.longitude, i.date_lost_or_found,
			i.status, i.image_urls, i.created_at, i.updated_at
		FROM items i
		LEFT JOIN users u ON u.id = i.user_id
		LEFT JOIN categories c ON c.id = i.category_id%s
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, whereClause, orderBy, paramIdx, paramIdx+1)

	return countQuery, countArgs, dataQuery, dataArgs
}

func scanItemRow(row pgx.Row) (*models.Item, error) {
	item := &models.Item{}
	var catName, catIcon string
	var catCreatedAt *time.Time

	err := row.Scan(
		&item.ID,
		&item.UserID,
		&item.ReporterName,
		&item.Type,
		&item.Title,
		&item.Description,
		&item.CategoryID,
		&catName,
		&catIcon,
		&catCreatedAt,
		&item.LocationName,
		&item.Latitude,
		&item.Longitude,
		&item.DateLostOrFound,
		&item.Status,
		&item.ImageURLs,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if item.ImageURLs == nil {
		item.ImageURLs = []string{}
	}
	if catName != "" {
		var createdAt time.Time
		if catCreatedAt != nil {
			createdAt = *catCreatedAt
		}
		item.Category = &models.Category{
			ID:        item.CategoryID,
			Name:      catName,
			Icon:      catIcon,
			CreatedAt: createdAt,
		}
	}

	return item, nil
}
