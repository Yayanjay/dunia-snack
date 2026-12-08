package main

import (
	"context"
	"errors"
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
	"dunia-snack-erp/backend/migrations"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {
	cfg := config.Load()

	db, err := repository.OpenSQLite(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("FATAL: open sqlite %s: %v", cfg.DatabasePath, err)
	}
	defer db.Close()

	if err := repository.RunMigrations(context.Background(), db, migrations.Files); err != nil {
		log.Fatalf("FATAL: run sqlite migrations: %v", err)
	}

	// Repositories
	catalogRepo := repository.NewCatalogRepository(db)
	procurementRepo := repository.NewProcurementRepository(db)
	repackingRepo := repository.NewRepackingRepository(db)
	saleRepo := repository.NewSaleRepository(db)
	opnameRepo := repository.NewOpnameRepository(db)
	reportRepo := repository.NewReportRepository(db, catalogRepo)

	// Services
	catalogSvc := service.NewCatalogService(catalogRepo)
	procurementSvc := service.NewProcurementService(procurementRepo)
	repackingSvc := service.NewRepackingService(repackingRepo)
	saleSvc := service.NewSaleService(saleRepo)
	opnameSvc := service.NewOpnameService(opnameRepo)
	reportSvc := service.NewReportService(reportRepo)

	// Handlers
	authHandler := handler.NewAuthHandler(cfg)
	healthHandler := handler.NewHealthHandler(db)
	catalogHandler := handler.NewCatalogHandler(catalogSvc)
	procurementHandler := handler.NewProcurementHandler(procurementSvc)
	repackingHandler := handler.NewRepackingHandler(repackingSvc)
	saleHandler := handler.NewSaleHandler(saleSvc)
	opnameHandler := handler.NewOpnameHandler(opnameSvc)
	reportHandler := handler.NewReportHandler(reportSvc)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(securityHeaders)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSAllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-App-PIN", "X-Idempotency-Key"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Route("/api", func(api chi.Router) {
		api.Get("/health", healthHandler.Check)
		authHandler.RegisterRoutes(api)

		api.Group(func(priv chi.Router) {
			priv.Use(authHandler.AuthMiddleware)
			catalogHandler.RegisterRoutes(priv)
			procurementHandler.RegisterRoutes(priv)
			repackingHandler.RegisterRoutes(priv)
			saleHandler.RegisterRoutes(priv)
			opnameHandler.RegisterRoutes(priv)
			reportHandler.RegisterRoutes(priv)
		})
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("Dunia Snack ERP v2.1 API listening on :%s (SQLite: %s)", cfg.Port, cfg.DatabasePath)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		log.Fatalf("server error: %v", err)
	case sig := <-sigCh:
		log.Printf("received signal %v, shutting down gracefully...", sig)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}
