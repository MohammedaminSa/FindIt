package handler

import (
	"errors"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/MohammedaminSa/FindIt/backend/internal/middleware"
	"github.com/MohammedaminSa/FindIt/backend/internal/models"
	"github.com/MohammedaminSa/FindIt/backend/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ItemHandler handles HTTP requests for reporting, browsing, searching, and managing items.
type ItemHandler struct {
	itemService   service.ItemService
	uploadService service.UploadService
}

// NewItemHandler constructs a new ItemHandler.
func NewItemHandler(itemService service.ItemService, uploadService ...service.UploadService) *ItemHandler {
	var upSvc service.UploadService
	if len(uploadService) > 0 {
		upSvc = uploadService[0]
	}
	return &ItemHandler{
		itemService:   itemService,
		uploadService: upSvc,
	}
}

// RegisterRoutes mounts all item endpoints under the provided router group.
func (h *ItemHandler) RegisterRoutes(rg *gin.RouterGroup, authMiddleware ...gin.HandlerFunc) {
	var authMw gin.HandlerFunc
	if len(authMiddleware) > 0 && authMiddleware[0] != nil {
		authMw = authMiddleware[0]
	}

	items := rg.Group("/items")
	{
		items.GET("", h.Search)
		if authMw != nil {
			items.GET("/me", authMw, h.GetMyItems)
			items.POST("", authMw, h.Create)
			items.PATCH("/:id/status", authMw, h.UpdateStatus)
			items.DELETE("/:id", authMw, h.Delete)
		} else {
			items.GET("/me", h.GetMyItems)
			items.POST("", h.Create)
			items.PATCH("/:id/status", h.UpdateStatus)
			items.DELETE("/:id", h.Delete)
		}
		items.GET("/:id", h.GetByID)
	}
}

// Create handles reporting a new lost or found item via JSON or multipart/form-data.
// POST /api/v1/items
func (h *ItemHandler) Create(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok || userID == uuid.Nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	req, err := h.bindCreateRequest(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Validation failed",
			"details": err.Error(),
		})
		return
	}

	res, err := h.itemService.CreateItem(c.Request.Context(), userID, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidItemInput):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, service.ErrCategoryNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "Category not found"})
		case errors.Is(err, service.ErrUnauthorizedItemAction):
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create item"})
		}
		return
	}

	c.JSON(http.StatusCreated, res)
}

func (h *ItemHandler) bindCreateRequest(c *gin.Context) (*models.CreateItemRequest, error) {
	contentType := strings.ToLower(c.ContentType())
	if strings.Contains(contentType, "multipart/form-data") {
		return h.bindMultipartCreateRequest(c)
	}

	var req models.CreateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, err
	}
	return &req, nil
}

func (h *ItemHandler) bindMultipartCreateRequest(c *gin.Context) (*models.CreateItemRequest, error) {
	form, err := c.MultipartForm()
	if err != nil {
		return nil, err
	}

	categoryID, _ := strconv.ParseInt(strings.TrimSpace(c.PostForm("category_id")), 10, 64)

	var latPtr, lonPtr *float64
	if rawLat := strings.TrimSpace(c.PostForm("latitude")); rawLat != "" {
		if lat, err := strconv.ParseFloat(rawLat, 64); err == nil {
			latPtr = &lat
		} else {
			return nil, errors.New("invalid latitude value")
		}
	}
	if rawLon := strings.TrimSpace(c.PostForm("longitude")); rawLon != "" {
		if lon, err := strconv.ParseFloat(rawLon, 64); err == nil {
			lonPtr = &lon
		} else {
			return nil, errors.New("invalid longitude value")
		}
	}

	var dateVal time.Time
	if rawDate := strings.TrimSpace(c.PostForm("date_lost_or_found")); rawDate != "" {
		var ft models.FlexibleTime
		if err := ft.UnmarshalText([]byte(rawDate)); err != nil {
			return nil, err
		}
		dateVal = ft.Time()
	}

	imageURLs := c.PostFormArray("image_urls")
	if h.uploadService != nil {
		var files []*multipart.FileHeader
		if f, ok := form.File["images"]; ok && len(f) > 0 {
			files = append(files, f...)
		}
		if f, ok := form.File["image"]; ok && len(f) > 0 {
			files = append(files, f...)
		}
		if len(files) > 0 {
			uploaded, err := h.uploadService.UploadImages(files)
			if err != nil {
				return nil, err
			}
			imageURLs = append(imageURLs, uploaded...)
		}
	}

	return &models.CreateItemRequest{
		Type:            models.ItemType(strings.ToUpper(strings.TrimSpace(c.PostForm("type")))),
		Title:           c.PostForm("title"),
		Description:     c.PostForm("description"),
		CategoryID:      categoryID,
		LocationName:    c.PostForm("location_name"),
		Latitude:        latPtr,
		Longitude:       lonPtr,
		DateLostOrFound: dateVal,
		ImageURLs:       imageURLs,
	}, nil
}

// GetByID retrieves a single item listing by its UUID.
// GET /api/v1/items/:id
func (h *ItemHandler) GetByID(c *gin.Context) {
	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid item ID"})
		return
	}

	item, err := h.itemService.GetItemByID(c.Request.Context(), itemID)
	if err != nil {
		if errors.Is(err, service.ErrItemNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve item"})
		return
	}

	c.JSON(http.StatusOK, item)
}

// Search performs full-text search and faceted filtering on lost & found items.
// GET /api/v1/items
func (h *ItemHandler) Search(c *gin.Context) {
	filter := parseItemFilter(c)

	if filter.Type != "" && !filter.Type.IsValid() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid type filter (expected LOST or FOUND)"})
		return
	}
	if filter.Status != "" && !filter.Status.IsValid() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status filter (expected ACTIVE, CLAIMED, or RESOLVED)"})
		return
	}

	res, err := h.itemService.SearchItems(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to search items"})
		return
	}

	c.JSON(http.StatusOK, res)
}

// GetMyItems retrieves paginated items created by the authenticated user.
// GET /api/v1/items/me
func (h *ItemHandler) GetMyItems(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok || userID == uuid.Nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	filter := parseItemFilter(c)
	filter.UserID = userID

	res, err := h.itemService.SearchItems(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve your items"})
		return
	}

	c.JSON(http.StatusOK, res)
}

// UpdateStatus updates an item's status (owner only).
// PATCH /api/v1/items/:id/status
func (h *ItemHandler) UpdateStatus(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok || userID == uuid.Nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid item ID"})
		return
	}

	var req models.UpdateItemStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Validation failed", "details": err.Error()})
		return
	}

	updated, err := h.itemService.UpdateItemStatus(c.Request.Context(), itemID, userID, &req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrItemNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
		case errors.Is(err, service.ErrUnauthorizedItemAction):
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		case errors.Is(err, service.ErrInvalidItemInput):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update item status"})
		}
		return
	}

	c.JSON(http.StatusOK, updated)
}

// Delete removes an item listing (owner only).
// DELETE /api/v1/items/:id
func (h *ItemHandler) Delete(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok || userID == uuid.Nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid item ID"})
		return
	}

	if err := h.itemService.DeleteItem(c.Request.Context(), itemID, userID); err != nil {
		switch {
		case errors.Is(err, service.ErrItemNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
		case errors.Is(err, service.ErrUnauthorizedItemAction):
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete item"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Item deleted successfully"})
}

func parseItemFilter(c *gin.Context) models.ItemFilter {
	categoryID, _ := strconv.ParseInt(c.Query("category_id"), 10, 64)
	page, _ := strconv.Atoi(c.Query("page"))
	limit, _ := strconv.Atoi(c.Query("limit"))

	city := c.Query("city")
	if city == "" {
		city = c.Query("location")
	}

	var userID uuid.UUID
	if rawUID := strings.TrimSpace(c.Query("user_id")); rawUID != "" {
		if parsed, err := uuid.Parse(rawUID); err == nil {
			userID = parsed
		}
	}

	var dateFrom, dateTo *time.Time
	if rawFrom := strings.TrimSpace(c.Query("date_from")); rawFrom != "" {
		var ft models.FlexibleTime
		if err := ft.UnmarshalText([]byte(rawFrom)); err == nil && !ft.Time().IsZero() {
			t := ft.Time()
			dateFrom = &t
		}
	}
	if rawTo := strings.TrimSpace(c.Query("date_to")); rawTo != "" {
		var ft models.FlexibleTime
		if err := ft.UnmarshalText([]byte(rawTo)); err == nil && !ft.Time().IsZero() {
			t := ft.Time()
			dateTo = &t
		}
	}

	filter := models.ItemFilter{
		Query:      c.Query("q"),
		Type:       models.ItemType(strings.ToUpper(strings.TrimSpace(c.Query("type")))),
		CategoryID: categoryID,
		City:       city,
		Status:     models.ItemStatus(strings.ToUpper(strings.TrimSpace(c.Query("status")))),
		UserID:     userID,
		DateFrom:   dateFrom,
		DateTo:     dateTo,
		Page:       page,
		Limit:      limit,
	}
	filter.Normalize()
	return filter
}
