package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/MohammedaminSa/FindIt/backend/internal/handler"
	"github.com/MohammedaminSa/FindIt/backend/internal/middleware"
	"github.com/MohammedaminSa/FindIt/backend/internal/models"
	"github.com/MohammedaminSa/FindIt/backend/internal/repository"
	"github.com/MohammedaminSa/FindIt/backend/internal/service"
	"github.com/MohammedaminSa/FindIt/backend/pkg/token"
	"github.com/google/uuid"
)

type inMemoryItemRepo struct {
	mu    sync.RWMutex
	items map[uuid.UUID]models.Item
}

func newInMemoryItemRepo() *inMemoryItemRepo {
	return &inMemoryItemRepo{items: make(map[uuid.UUID]models.Item)}
}

func (r *inMemoryItemRepo) CreateItem(ctx context.Context, item *models.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if item.ID == uuid.Nil {
		item.ID = uuid.New()
	}
	now := time.Now().UTC()
	item.CreatedAt = now
	item.UpdatedAt = now
	if item.Status == "" {
		item.Status = models.ItemStatusActive
	}
	r.items[item.ID] = *item
	return nil
}

func (r *inMemoryItemRepo) GetItemByID(ctx context.Context, id uuid.UUID) (*models.Item, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, ok := r.items[id]
	if !ok {
		return nil, repository.ErrItemNotFound
	}
	copied := item
	return &copied, nil
}

func (r *inMemoryItemRepo) UpdateItemStatus(ctx context.Context, id uuid.UUID, status models.ItemStatus) (*models.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[id]
	if !ok {
		return nil, repository.ErrItemNotFound
	}
	item.Status = status
	item.UpdatedAt = time.Now().UTC()
	r.items[id] = item
	copied := item
	return &copied, nil
}

func (r *inMemoryItemRepo) DeleteItem(ctx context.Context, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[id]; !ok {
		return repository.ErrItemNotFound
	}
	delete(r.items, id)
	return nil
}

func (r *inMemoryItemRepo) SearchItems(ctx context.Context, filter models.ItemFilter) ([]models.Item, int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	filter.Normalize()

	matched := make([]models.Item, 0)
	for _, it := range r.items {
		if filter.Type != "" && it.Type != filter.Type {
			continue
		}
		if filter.CategoryID > 0 && it.CategoryID != filter.CategoryID {
			continue
		}
		if filter.Status != "" && it.Status != filter.Status {
			continue
		}
		if filter.UserID != uuid.Nil && it.UserID != filter.UserID {
			continue
		}
		if filter.City != "" && !strings.Contains(strings.ToLower(it.LocationName), strings.ToLower(filter.City)) {
			continue
		}
		if filter.Query != "" {
			haystack := strings.ToLower(it.Title + " " + it.Description)
			if !strings.Contains(haystack, strings.ToLower(filter.Query)) {
				continue
			}
		}
		matched = append(matched, it)
	}

	total := int64(len(matched))
	start := filter.Offset()
	if start >= len(matched) {
		return []models.Item{}, total, nil
	}
	end := start + filter.Limit
	if end > len(matched) {
		end = len(matched)
	}
	return matched[start:end], total, nil
}

type inMemoryClaimRepo struct {
	mu       sync.RWMutex
	claims   map[uuid.UUID]models.Claim
	itemRepo *inMemoryItemRepo
}

func newInMemoryClaimRepo(itemRepo *inMemoryItemRepo) *inMemoryClaimRepo {
	return &inMemoryClaimRepo{
		claims:   make(map[uuid.UUID]models.Claim),
		itemRepo: itemRepo,
	}
}

func (r *inMemoryClaimRepo) CreateClaim(ctx context.Context, claim *models.Claim) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, c := range r.claims {
		if c.ItemID == claim.ItemID && c.ClaimantID == claim.ClaimantID {
			return repository.ErrDuplicateClaim
		}
	}
	if claim.ID == uuid.Nil {
		claim.ID = uuid.New()
	}
	now := time.Now().UTC()
	claim.CreatedAt = now
	claim.UpdatedAt = now
	claim.Status = models.ClaimStatusPending
	r.claims[claim.ID] = *claim
	return nil
}

func (r *inMemoryClaimRepo) GetClaimByID(ctx context.Context, id uuid.UUID) (*models.Claim, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.claims[id]
	if !ok {
		return nil, repository.ErrClaimNotFound
	}
	copied := c
	return &copied, nil
}

func (r *inMemoryClaimRepo) GetClaimsByItemID(ctx context.Context, itemID uuid.UUID) ([]models.Claim, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]models.Claim, 0)
	for _, c := range r.claims {
		if c.ItemID == itemID {
			out = append(out, c)
		}
	}
	return out, nil
}

func (r *inMemoryClaimRepo) GetClaimsByClaimantID(ctx context.Context, claimantID uuid.UUID) ([]models.Claim, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]models.Claim, 0)
	for _, c := range r.claims {
		if c.ClaimantID == claimantID {
			out = append(out, c)
		}
	}
	return out, nil
}

func (r *inMemoryClaimRepo) HasExistingClaim(ctx context.Context, itemID, claimantID uuid.UUID) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, c := range r.claims {
		if c.ItemID == itemID && c.ClaimantID == claimantID {
			return true, nil
		}
	}
	return false, nil
}

func (r *inMemoryClaimRepo) ApproveClaimTx(ctx context.Context, claimID, itemID uuid.UUID) (*models.Claim, []uuid.UUID, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	target, ok := r.claims[claimID]
	if !ok || target.Status != models.ClaimStatusPending {
		return nil, nil, repository.ErrClaimNotPending
	}
	target.Status = models.ClaimStatusApproved
	target.UpdatedAt = time.Now().UTC()
	r.claims[claimID] = target

	_, _ = r.itemRepo.UpdateItemStatus(ctx, itemID, models.ItemStatusClaimed)

	rejected := make([]uuid.UUID, 0)
	for id, c := range r.claims {
		if c.ItemID == itemID && id != claimID && c.Status == models.ClaimStatusPending {
			c.Status = models.ClaimStatusRejected
			c.UpdatedAt = time.Now().UTC()
			r.claims[id] = c
			rejected = append(rejected, c.ClaimantID)
		}
	}

	copied := target
	return &copied, rejected, nil
}

func (r *inMemoryClaimRepo) RejectClaim(ctx context.Context, claimID uuid.UUID) (*models.Claim, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	target, ok := r.claims[claimID]
	if !ok || target.Status != models.ClaimStatusPending {
		return nil, repository.ErrClaimNotPending
	}
	target.Status = models.ClaimStatusRejected
	target.UpdatedAt = time.Now().UTC()
	r.claims[claimID] = target
	copied := target
	return &copied, nil
}

type inMemoryMessageRepo struct {
	mu       sync.RWMutex
	messages []models.Message
}

func (r *inMemoryMessageRepo) CreateMessage(ctx context.Context, msg *models.Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if msg.ID == uuid.Nil {
		msg.ID = uuid.New()
	}
	msg.CreatedAt = time.Now().UTC()
	r.messages = append(r.messages, *msg)
	return nil
}

func (r *inMemoryMessageRepo) GetMessagesByItemAndUser(ctx context.Context, itemID, userID, partnerID uuid.UUID) ([]models.Message, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]models.Message, 0)
	for _, m := range r.messages {
		if m.ItemID != itemID {
			continue
		}
		if m.SenderID != userID && m.ReceiverID != userID {
			continue
		}
		if partnerID != uuid.Nil && m.SenderID != partnerID && m.ReceiverID != partnerID {
			continue
		}
		out = append(out, m)
	}
	return out, nil
}

func (r *inMemoryMessageRepo) MarkMessagesRead(ctx context.Context, itemID, receiverID, senderID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.messages {
		if r.messages[i].ItemID == itemID && r.messages[i].ReceiverID == receiverID {
			if senderID == uuid.Nil || r.messages[i].SenderID == senderID {
				r.messages[i].IsRead = true
			}
		}
	}
	return nil
}

type inMemoryNotifRepo struct {
	mu     sync.RWMutex
	notifs []models.Notification
}

func (r *inMemoryNotifRepo) CreateNotification(ctx context.Context, notif *models.Notification) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if notif.ID == uuid.Nil {
		notif.ID = uuid.New()
	}
	notif.CreatedAt = time.Now().UTC()
	r.notifs = append(r.notifs, *notif)
	return nil
}

func (r *inMemoryNotifRepo) GetNotificationsByUserID(ctx context.Context, userID uuid.UUID, limit int) ([]models.Notification, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]models.Notification, 0)
	unread := 0
	for _, n := range r.notifs {
		if n.UserID == userID {
			out = append(out, n)
			if !n.IsRead {
				unread++
			}
		}
	}
	return out, unread, nil
}

func (r *inMemoryNotifRepo) MarkNotificationRead(ctx context.Context, notificationID, userID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.notifs {
		if r.notifs[i].ID == notificationID && r.notifs[i].UserID == userID {
			r.notifs[i].IsRead = true
			return nil
		}
	}
	return repository.ErrNotificationNotFound
}

func (r *inMemoryNotifRepo) MarkAllNotificationsRead(ctx context.Context, userID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.notifs {
		if r.notifs[i].UserID == userID {
			r.notifs[i].IsRead = true
		}
	}
	return nil
}

func TestCoreDomainWorkflow_EndToEnd(t *testing.T) {
	jwtMgr, err := token.NewJWTManager("test-secret-key-at-least-32-bytes-long", time.Hour)
	if err != nil {
		t.Fatalf("failed to init JWT: %v", err)
	}
	authMw := middleware.Auth(jwtMgr)

	catRepo := newInMemoryCategoryRepo()
	itemRepo := newInMemoryItemRepo()
	claimRepo := newInMemoryClaimRepo(itemRepo)
	msgRepo := &inMemoryMessageRepo{}
	notifRepo := &inMemoryNotifRepo{}

	notifSvc := service.NewNotificationService(notifRepo)
	itemSvc := service.NewItemService(itemRepo, catRepo)
	claimSvc := service.NewClaimService(claimRepo, itemRepo, notifSvc)
	msgSvc := service.NewMessageService(msgRepo, itemRepo, notifSvc)

	router := setupRouterWithDeps(RouterDeps{
		CategoryHandler:     handler.NewCategoryHandler(service.NewCategoryService(catRepo)),
		ItemHandler:         handler.NewItemHandler(itemSvc),
		ClaimHandler:        handler.NewClaimHandler(claimSvc),
		MessageHandler:      handler.NewMessageHandler(msgSvc),
		NotificationHandler: handler.NewNotificationHandler(notifSvc),
		AuthMiddleware:      authMw,
	})

	finderID := uuid.New()
	claimant1ID := uuid.New()
	claimant2ID := uuid.New()

	finderToken, _ := jwtMgr.GenerateToken(finderID, "finder@example.com")
	claimant1Token, _ := jwtMgr.GenerateToken(claimant1ID, "claimant1@example.com")
	claimant2Token, _ := jwtMgr.GenerateToken(claimant2ID, "claimant2@example.com")

	// 1. Finder posts a found iPhone
	createBody, _ := json.Marshal(map[string]any{
		"type":               "FOUND",
		"title":              "Found iPhone 14 Pro",
		"description":        "Space black iPhone 14 Pro found near library",
		"category_id":        1,
		"location_name":      "Campus Library",
		"date_lost_or_found": time.Now().Add(-2 * time.Hour).Format(time.RFC3339),
	})
	reqCreate, _ := http.NewRequest(http.MethodPost, "/api/v1/items", bytes.NewReader(createBody))
	reqCreate.Header.Set("Content-Type", "application/json")
	reqCreate.Header.Set("Authorization", "Bearer "+finderToken)
	wCreate := httptest.NewRecorder()
	router.ServeHTTP(wCreate, reqCreate)

	if wCreate.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating item, got %d: %s", wCreate.Code, wCreate.Body.String())
	}

	var createdItem models.ItemResponse
	if err := json.Unmarshal(wCreate.Body.Bytes(), &createdItem); err != nil {
		t.Fatalf("failed to parse item response: %v", err)
	}

	// 2. Search items by keyword + type
	reqSearch, _ := http.NewRequest(http.MethodGet, "/api/v1/items?q=iPhone&type=FOUND", nil)
	wSearch := httptest.NewRecorder()
	router.ServeHTTP(wSearch, reqSearch)
	if wSearch.Code != http.StatusOK {
		t.Fatalf("expected 200 searching items, got %d", wSearch.Code)
	}
	var searchRes models.PaginatedItemsResponse
	_ = json.Unmarshal(wSearch.Body.Bytes(), &searchRes)
	if searchRes.Total != 1 || len(searchRes.Items) != 1 {
		t.Fatalf("expected 1 item in search results, got %+v", searchRes)
	}

	// 3. Finder cannot claim own item
	selfClaimBody, _ := json.Marshal(map[string]string{"proof_description": "My own phone"})
	reqSelfClaim, _ := http.NewRequest(http.MethodPost, "/api/v1/items/"+createdItem.ID.String()+"/claims", bytes.NewReader(selfClaimBody))
	reqSelfClaim.Header.Set("Content-Type", "application/json")
	reqSelfClaim.Header.Set("Authorization", "Bearer "+finderToken)
	wSelfClaim := httptest.NewRecorder()
	router.ServeHTTP(wSelfClaim, reqSelfClaim)
	if wSelfClaim.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on self-claim, got %d", wSelfClaim.Code)
	}

	// 4. Claimant 1 and Claimant 2 submit claims
	claim1Body, _ := json.Marshal(map[string]string{"proof_description": "Lock screen has my golden retriever"})
	reqClaim1, _ := http.NewRequest(http.MethodPost, "/api/v1/items/"+createdItem.ID.String()+"/claims", bytes.NewReader(claim1Body))
	reqClaim1.Header.Set("Content-Type", "application/json")
	reqClaim1.Header.Set("Authorization", "Bearer "+claimant1Token)
	wClaim1 := httptest.NewRecorder()
	router.ServeHTTP(wClaim1, reqClaim1)
	if wClaim1.Code != http.StatusCreated {
		t.Fatalf("expected 201 for claimant1, got %d: %s", wClaim1.Code, wClaim1.Body.String())
	}
	var claim1 models.ClaimResponse
	_ = json.Unmarshal(wClaim1.Body.Bytes(), &claim1)

	claim2Body, _ := json.Marshal(map[string]string{"proof_description": "Blue protective case"})
	reqClaim2, _ := http.NewRequest(http.MethodPost, "/api/v1/items/"+createdItem.ID.String()+"/claims", bytes.NewReader(claim2Body))
	reqClaim2.Header.Set("Content-Type", "application/json")
	reqClaim2.Header.Set("Authorization", "Bearer "+claimant2Token)
	wClaim2 := httptest.NewRecorder()
	router.ServeHTTP(wClaim2, reqClaim2)
	if wClaim2.Code != http.StatusCreated {
		t.Fatalf("expected 201 for claimant2, got %d", wClaim2.Code)
	}

	// 5. Finder approves Claimant 1's claim
	approveBody, _ := json.Marshal(map[string]string{"status": "APPROVED"})
	reqApprove, _ := http.NewRequest(http.MethodPatch, "/api/v1/claims/"+claim1.ID.String()+"/status", bytes.NewReader(approveBody))
	reqApprove.Header.Set("Content-Type", "application/json")
	reqApprove.Header.Set("Authorization", "Bearer "+finderToken)
	wApprove := httptest.NewRecorder()
	router.ServeHTTP(wApprove, reqApprove)
	if wApprove.Code != http.StatusOK {
		t.Fatalf("expected 200 approving claim, got %d: %s", wApprove.Code, wApprove.Body.String())
	}

	// Verify item status is now CLAIMED
	reqGetItem, _ := http.NewRequest(http.MethodGet, "/api/v1/items/"+createdItem.ID.String(), nil)
	wGetItem := httptest.NewRecorder()
	router.ServeHTTP(wGetItem, reqGetItem)
	var updatedItem models.ItemResponse
	_ = json.Unmarshal(wGetItem.Body.Bytes(), &updatedItem)
	if updatedItem.Status != models.ItemStatusClaimed {
		t.Fatalf("expected item status CLAIMED, got %s", updatedItem.Status)
	}

	// 6. Claimant 1 messages Finder and Finder replies
	msgBody1, _ := json.Marshal(map[string]string{"content": "Can we meet at the library entrance?"})
	reqMsg1, _ := http.NewRequest(http.MethodPost, "/api/v1/items/"+createdItem.ID.String()+"/messages", bytes.NewReader(msgBody1))
	reqMsg1.Header.Set("Content-Type", "application/json")
	reqMsg1.Header.Set("Authorization", "Bearer "+claimant1Token)
	wMsg1 := httptest.NewRecorder()
	router.ServeHTTP(wMsg1, reqMsg1)
	if wMsg1.Code != http.StatusCreated {
		t.Fatalf("expected 201 sending message, got %d: %s", wMsg1.Code, wMsg1.Body.String())
	}

	msgBody2, _ := json.Marshal(map[string]string{
		"receiver_id": claimant1ID.String(),
		"content":     "Yes, I will be there at 3 PM.",
	})
	reqMsg2, _ := http.NewRequest(http.MethodPost, "/api/v1/items/"+createdItem.ID.String()+"/messages", bytes.NewReader(msgBody2))
	reqMsg2.Header.Set("Content-Type", "application/json")
	reqMsg2.Header.Set("Authorization", "Bearer "+finderToken)
	wMsg2 := httptest.NewRecorder()
	router.ServeHTTP(wMsg2, reqMsg2)
	if wMsg2.Code != http.StatusCreated {
		t.Fatalf("expected 201 sending reply, got %d", wMsg2.Code)
	}

	// 7. Claimant 1 fetches messages and notifications
	reqGetMsgs, _ := http.NewRequest(http.MethodGet, "/api/v1/items/"+createdItem.ID.String()+"/messages", nil)
	reqGetMsgs.Header.Set("Authorization", "Bearer "+claimant1Token)
	wGetMsgs := httptest.NewRecorder()
	router.ServeHTTP(wGetMsgs, reqGetMsgs)
	if wGetMsgs.Code != http.StatusOK {
		t.Fatalf("expected 200 fetching messages, got %d", wGetMsgs.Code)
	}
	var msgs []models.MessageResponse
	_ = json.Unmarshal(wGetMsgs.Body.Bytes(), &msgs)
	if len(msgs) != 2 {
		t.Fatalf("expected 2 messages in thread, got %d", len(msgs))
	}

	reqNotifs, _ := http.NewRequest(http.MethodGet, "/api/v1/notifications", nil)
	reqNotifs.Header.Set("Authorization", "Bearer "+claimant1Token)
	wNotifs := httptest.NewRecorder()
	router.ServeHTTP(wNotifs, reqNotifs)
	if wNotifs.Code != http.StatusOK {
		t.Fatalf("expected 200 fetching notifications, got %d", wNotifs.Code)
	}
	var notifRes models.NotificationListResponse
	_ = json.Unmarshal(wNotifs.Body.Bytes(), &notifRes)
	if notifRes.UnreadCount < 2 {
		t.Fatalf("expected at least 2 unread notifications for claimant1, got %d", notifRes.UnreadCount)
	}
}
