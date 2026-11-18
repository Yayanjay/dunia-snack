package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"dunia-snack-erp/backend/internal/config"
	"dunia-snack-erp/backend/internal/handler"
	"dunia-snack-erp/backend/internal/repository"
	"dunia-snack-erp/backend/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	pool, err := repository.NewDBPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Printf("DB connection pool initialization note: %v\n", err)
	} else {
		defer pool.Close()
	}

	r := chi.NewRouter()

	// Base middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	// Global Security Headers (SEC-001 Defense)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "SAMEORIGIN")
			w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
			w.Header().Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
			next.ServeHTTP(w, r)
		})
	})

	// Global 1MB payload limit middleware to defend against DoS via oversized request bodies
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Body != nil {
				r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
			}
			next.ServeHTTP(w, r)
		})
	})

	// CORS configuration for mobile PWA frontend (hardened against wildcard credentials)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{
			"http://localhost:5173", "http://localhost:5174", "http://localhost:5175",
			"http://localhost:4173", "http://localhost:3000", "http://127.0.0.1:5173",
			"http://127.0.0.1:5175", "http://localhost:8080",
		},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token", "X-Idempotency-Key", "Idempotency-Key", "X-App-PIN"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Initialize Repositories & Services
	authHandler := handler.NewAuthHandler(cfg)

	productRepo := repository.NewProductRepository(pool)
	productService := service.NewProductService(productRepo)
	productHandler := handler.NewProductHandler(productService)

	bulkPurchaseRepo := repository.NewBulkPurchaseRepository(pool)
	bulkPurchaseService := service.NewBulkPurchaseService(bulkPurchaseRepo, productRepo)
	bulkPurchaseHandler := handler.NewBulkPurchaseHandler(bulkPurchaseService)

	repackingRepo := repository.NewRepackingRepository(pool)
	repackingService := service.NewRepackingService(repackingRepo)
	repackingHandler := handler.NewRepackingHandler(repackingService)

	saleRepo := repository.NewSaleRepository(pool)
	saleService := service.NewSaleService(saleRepo)
	saleHandler := handler.NewSaleHandler(saleService)

	inventoryRepo := repository.NewInventoryRepository(pool)
	inventoryService := service.NewInventoryService(inventoryRepo)
	inventoryHandler := handler.NewInventoryHandler(inventoryService)

	dashboardRepo := repository.NewDashboardRepository(pool)
	dashboardService := service.NewDashboardService(dashboardRepo)
	dashboardHandler := handler.NewDashboardHandler(dashboardService)

	// API Routes
	r.Route("/api", func(api chi.Router) {
		// Public Endpoints
		api.Get("/health", handler.HealthCheck)
		authHandler.RegisterRoutes(api)

		// Protected Endpoints (SEC-003 Hardening)
		api.Group(func(protected chi.Router) {
			protected.Use(authHandler.AuthMiddleware)

			productHandler.RegisterRoutes(protected)
			bulkPurchaseHandler.RegisterRoutes(protected)
			repackingHandler.RegisterRoutes(protected)
			saleHandler.RegisterRoutes(protected)
			inventoryHandler.RegisterRoutes(protected)
			dashboardHandler.RegisterRoutes(protected)
		})
	})

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		fmt.Printf("🚀 Dunia Snack ERP Backend running on port %s (env: %s)\n", cfg.Port, cfg.Environment)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server listen error: %v", err)
		}
	}()

	<-stop
	log.Println("Shutting down server gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server shutdown failed: %v", err)
	}

	log.Println("Server exited cleanly.")
}
