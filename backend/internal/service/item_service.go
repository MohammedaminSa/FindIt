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
	// ErrItemNotFound is returned when a requested item does not exist.
	ErrItemNotFound = repository.ErrItemNotFound
	// ErrUnauthorizedItemAction is returned when a user tries to modify or delete someone else's item.
	ErrUnauthorizedItemAction = errors.New("you are not authorized to modify this item")
	// ErrInvalidItemInput is returned when an item payload fails domain validation.
	ErrInvalidItemInput = errors.New("invalid item input")
)

// ItemService defines business operations for reporting, searching, and managing lost & found items.
type ItemService interface {
	CreateItem(ctx context.Context, userID uuid.UUID, req *models.CreateItemRequest) (*models.ItemResponse, error)
	GetItemByID(ctx context.Context, id uuid.UUID) (*models.ItemResponse, error)
	SearchItems(ctx context.Context, filter models.ItemFilter) (*models.PaginatedItemsResponse, error)
	UpdateItemStatus(ctx context.Context, itemID, userID uuid.UUID, req *models.UpdateItemStatusRequest) (*models.ItemResponse, error)
	DeleteItem(ctx context.Context, itemID, userID uuid.UUID) error
}

// DefaultItemService implements ItemService.
type DefaultItemService struct {
	itemRepo     repository.ItemRepository
	categoryRepo repository.CategoryRepository
}

// NewItemService constructs a new DefaultItemService.
func NewItemService(itemRepo repository.ItemRepository, categoryRepo repository.CategoryRepository) *DefaultItemService {
	return &DefaultItemService{
		itemRepo:     itemRepo,
		categoryRepo: categoryRepo,
	}
}

// CreateItem validates input, verifies category existence, and persists a new lost or found item.
func (s *DefaultItemService) CreateItem(ctx context.Context, userID uuid.UUID, req *models.CreateItemRequest) (*models.ItemResponse, error) {
	if userID == uuid.Nil {
		return nil, ErrUnauthorizedItemAction
	}
	if req == nil {
		return nil, ErrNilRequest
	}
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidItemInput, err)
	}

	var cat *models.Category
	if s.categoryRepo != nil {
		var err error
		cat, err = s.categoryRepo.GetCategoryByID(ctx, req.CategoryID)
		if err != nil {
			return nil, err
		}
	}

	imageURLs := req.ImageURLs
	if imageURLs == nil {
		imageURLs = []string{}
	}

	item := &models.Item{
		UserID:          userID,
		Type:            req.Type,
		Title:           strings.TrimSpace(req.Title),
		Description:     strings.TrimSpace(req.Description),
		CategoryID:      req.CategoryID,
		Category:        cat,
		LocationName:    strings.TrimSpace(req.LocationName),
		Latitude:        req.Latitude,
		Longitude:       req.Longitude,
		DateLostOrFound: req.DateLostOrFound,
		Status:          models.ItemStatusActive,
		ImageURLs:       imageURLs,
	}

	if err := s.itemRepo.CreateItem(ctx, item); err != nil {
		return nil, err
	}

	return item.ToResponse(), nil
}

// GetItemByID retrieves a single item listing by UUID.
func (s *DefaultItemService) GetItemByID(ctx context.Context, id uuid.UUID) (*models.ItemResponse, error) {
	if id == uuid.Nil {
		return nil, ErrItemNotFound
	}

	item, err := s.itemRepo.GetItemByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return item.ToResponse(), nil
}

// SearchItems runs full-text search and faceted filtering with pagination.
func (s *DefaultItemService) SearchItems(ctx context.Context, filter models.ItemFilter) (*models.PaginatedItemsResponse, error) {
	filter.Normalize()

	items, total, err := s.itemRepo.SearchItems(ctx, filter)
	if err != nil {
		return nil, err
	}

	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(filter.Limit) - 1) / int64(filter.Limit))
	}

	return &models.PaginatedItemsResponse{
		Items:      models.ToItemResponseList(items),
		Total:      total,
		Page:       filter.Page,
		Limit:      filter.Limit,
		TotalPages: totalPages,
	}, nil
}

// UpdateItemStatus updates an item's status after verifying item ownership.
func (s *DefaultItemService) UpdateItemStatus(ctx context.Context, itemID, userID uuid.UUID, req *models.UpdateItemStatusRequest) (*models.ItemResponse, error) {
	if itemID == uuid.Nil {
		return nil, ErrItemNotFound
	}
	if userID == uuid.Nil {
		return nil, ErrUnauthorizedItemAction
	}
	if req == nil {
		return nil, ErrNilRequest
	}
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidItemInput, err)
	}

	existing, err := s.itemRepo.GetItemByID(ctx, itemID)
	if err != nil {
		return nil, err
	}

	if existing.UserID != userID {
		return nil, ErrUnauthorizedItemAction
	}

	updated, err := s.itemRepo.UpdateItemStatus(ctx, itemID, req.Status)
	if err != nil {
		return nil, err
	}

	return updated.ToResponse(), nil
}

// DeleteItem deletes an item listing after verifying ownership.
func (s *DefaultItemService) DeleteItem(ctx context.Context, itemID, userID uuid.UUID) error {
	if itemID == uuid.Nil {
		return ErrItemNotFound
	}
	if userID == uuid.Nil {
		return ErrUnauthorizedItemAction
	}

	existing, err := s.itemRepo.GetItemByID(ctx, itemID)
	if err != nil {
		return err
	}

	if existing.UserID != userID {
		return ErrUnauthorizedItemAction
	}

	return s.itemRepo.DeleteItem(ctx, itemID)
}
