package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MohammedaminSa/FindIt/backend/internal/config"
	"github.com/MohammedaminSa/FindIt/backend/internal/database"
	"github.com/MohammedaminSa/FindIt/backend/internal/handler"
	"github.com/MohammedaminSa/FindIt/backend/internal/middleware"
	"github.com/MohammedaminSa/FindIt/backend/internal/repository"
	"github.com/MohammedaminSa/FindIt/backend/internal/service"
	"github.com/MohammedaminSa/FindIt/backend/pkg/token"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RouterDeps holds all HTTP handlers and configuration needed to mount the v1 API routes.
type RouterDeps struct {
	DB                  handler.Pinger
	AuthHandler         *handler.AuthHandler
	CategoryHandler     *handler.CategoryHandler
	UploadHandler       *handler.UploadHandler
	ItemHandler         *handler.ItemHandler
	ClaimHandler        *handler.ClaimHandler
	MessageHandler      *handler.MessageHandler
	NotificationHandler *handler.NotificationHandler
	UploadDir           string
	AuthMiddleware      gin.HandlerFunc
}

// setupRouterWithDeps initializes the Gin engine with all global middlewares, static assets, and v1 API routes.
func setupRouterWithDeps(deps RouterDeps) *gin.Engine {
	router := gin.New()

	// Global Middlewares
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(middleware.CORS())

	// Static File Serving for Uploaded Assets
	if deps.UploadDir != "" {
		router.Static("/uploads", deps.UploadDir)
	}

	// Handlers
	healthHandler := handler.NewHealthHandler(deps.DB)
	authMw := deps.AuthMiddleware

	// API v1 Route Group
	v1 := router.Group("/api/v1")
	{
		v1.GET("/health", healthHandler.Check)
		if deps.AuthHandler != nil {
			deps.AuthHandler.RegisterRoutes(v1, authMw)
		}
		if deps.CategoryHandler != nil {
			deps.CategoryHandler.RegisterRoutes(v1)
		}
		if deps.UploadHandler != nil {
			deps.UploadHandler.RegisterRoutes(v1, authMw)
		}
		if deps.ItemHandler != nil {
			deps.ItemHandler.RegisterRoutes(v1, authMw)
		}
		if deps.ClaimHandler != nil {
			deps.ClaimHandler.RegisterRoutes(v1, authMw)
		}
		if deps.MessageHandler != nil {
			deps.MessageHandler.RegisterRoutes(v1, authMw)
		}
		if deps.NotificationHandler != nil {
			deps.NotificationHandler.RegisterRoutes(v1, authMw)
		}
	}

	return router
}

// setupRouter initializes the Gin engine with core handlers (kept backwards-compatible for existing tests).
func setupRouter(
	db handler.Pinger,
	authHandler *handler.AuthHandler,
	categoryHandler *handler.CategoryHandler,
	uploadHandler *handler.UploadHandler,
	uploadDir string,
	authMiddleware ...gin.HandlerFunc,
) *gin.Engine {
	var authMw gin.HandlerFunc
	if len(authMiddleware) > 0 {
		authMw = authMiddleware[0]
	}

	return setupRouterWithDeps(RouterDeps{
		DB:              db,
		AuthHandler:     authHandler,
		CategoryHandler: categoryHandler,
		UploadHandler:   uploadHandler,
		UploadDir:       uploadDir,
		AuthMiddleware:  authMw,
	})
}

func main() {
	// 1. Load configuration from environment / .env
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load application configuration: %v", err)
	}

	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 2. Initialize PostgreSQL connection pool
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var dbPool *pgxpool.Pool
	dbPool, err = database.NewPool(ctx, cfg)
	if err != nil {
		log.Printf("Warning: Database connection failed: %v (running in degraded mode)", err)
	} else {
		defer dbPool.Close()
		log.Println("PostgreSQL connection pool established successfully")
	}

	// 3. Setup dependencies, router, and routes
	var pinger handler.Pinger
	if dbPool != nil {
		pinger = dbPool
	}

	jwtManager, err := token.NewJWTManager(cfg.JWTSecret, 24*time.Hour)
	if err != nil {
		log.Fatalf("Failed to initialize JWT manager: %v", err)
	}

	userRepo := repository.NewUserRepository(dbPool)
	authService := service.NewAuthService(userRepo, jwtManager)
	authHandler := handler.NewAuthHandler(authService)
	authMiddleware := middleware.Auth(jwtManager)

	categoryRepo := repository.NewCategoryRepository(dbPool)
	categoryService := service.NewCategoryService(categoryRepo)
	categoryHandler := handler.NewCategoryHandler(categoryService)

	if err := os.MkdirAll(cfg.UploadDir, 0755); err != nil {
		log.Printf("Warning: failed to create upload directory %s: %v", cfg.UploadDir, err)
	}
	uploadService := service.NewUploadService(cfg.UploadDir, cfg.MaxUploadSize)
	uploadHandler := handler.NewUploadHandler(uploadService)

	notifRepo := repository.NewNotificationRepository(dbPool)
	notifService := service.NewNotificationService(notifRepo)
	notifHandler := handler.NewNotificationHandler(notifService)

	itemRepo := repository.NewItemRepository(dbPool)
	itemService := service.NewItemService(itemRepo, categoryRepo)
	itemHandler := handler.NewItemHandler(itemService, uploadService)

	claimRepo := repository.NewClaimRepository(dbPool)
	claimService := service.NewClaimService(claimRepo, itemRepo, notifService)
	claimHandler := handler.NewClaimHandler(claimService)

	msgRepo := repository.NewMessageRepository(dbPool)
	msgService := service.NewMessageService(msgRepo, itemRepo, notifService)
	msgHandler := handler.NewMessageHandler(msgService)

	router := setupRouterWithDeps(RouterDeps{
		DB:                  pinger,
		AuthHandler:         authHandler,
		CategoryHandler:     categoryHandler,
		UploadHandler:       uploadHandler,
		ItemHandler:         itemHandler,
		ClaimHandler:        claimHandler,
		MessageHandler:      msgHandler,
		NotificationHandler: notifHandler,
		UploadDir:           cfg.UploadDir,
		AuthMiddleware:      authMiddleware,
	})

	// 4. Configure HTTP server with production-ready timeouts
	serverAddr := fmt.Sprintf(":%s", cfg.ServerPort)
	srv := &http.Server{
		Addr:         serverAddr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 5. Start HTTP server in a background Goroutine
	go func() {
		log.Printf("FindIt API server listening on http://localhost:%s (%s mode)", cfg.ServerPort, cfg.Environment)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server failed to listen: %v", err)
		}
	}()

	// 6. Graceful Shutdown listener (handles SIGINT / SIGTERM)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutdown signal received, shutting down gracefully...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("FindIt API server gracefully terminated")
}
