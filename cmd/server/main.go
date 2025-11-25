package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/aminshahid573/portfolio_server/internal/config"
	"github.com/aminshahid573/portfolio_server/internal/database"
	"github.com/aminshahid573/portfolio_server/internal/handler"
	"github.com/aminshahid573/portfolio_server/internal/middleware"
	"github.com/aminshahid573/portfolio_server/internal/repository"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("application error: %v", err)
	}
}
func run() error {
	cfg, err := config.Load()

	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	//initialize db
	db, err := database.New(database.Config{
		DSN:             cfg.Database.GetDSNWithPragmas(),
		MaxOpenConns:    cfg.Database.MaxOpenConns,
		MaxIdleConns:    cfg.Database.MaxIdleConns,
		ConnMaxLifetime: cfg.Database.ConnMaxLifetime,
	})

	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer db.Close()

	log.Println("Database connection established")

	//Run migrations

	if err := database.RunMigrations(db.DB, cfg.Migrations.Path); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	version, dirty, err := database.MigrationVersion(db.DB, cfg.Migrations.Path)
	if err != nil {
		log.Printf("Warning: could not get migration version: %v", err)
	} else {
		log.Printf("Database migration version: %d (dirty: %v)", version, dirty)
	}

	// Initialize repositories
	postRepo := repository.NewPostRepository(db.DB)

	// Initialize handlers
	postHandler := handler.NewPostHandler(postRepo)

	// Setup router
	mux := setupRouter(cfg, postHandler, log.Default(), db)

	// Create server
	listenAddr := net.JoinHostPort(cfg.Server.Host, fmt.Sprintf("%d", cfg.Server.Port))
	server := &http.Server{
		Addr:              listenAddr,
		Handler:           mux,
		ReadTimeout:       cfg.Server.ReadTimeout,
		WriteTimeout:      cfg.Server.WriteTimeout,
		ReadHeaderTimeout: cfg.Server.ReadHeaderTimeout,
		IdleTimeout:       cfg.Server.IdleTimeout,
	}

	// Start server in goroutine
	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("Server starting on %s", listenAddr)
		if err := server.ListenAndServe(); err != nil {
			serverErrors <- err
		}
	}()

	// Wait for interrupt signal or server error
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			break
		}
		return fmt.Errorf("server error: %w", err)
	case sig := <-shutdown:
		log.Printf("Received signal %v, shutting down gracefully...", sig)

		ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			log.Printf("Server shutdown error: %v", err)
			return server.Close()
		}
	}

	log.Println("Server stopped")
	return nil

}

func setupRouter(cfg *config.Config, postHandler *handler.PostHandler, logger *log.Logger, db *database.DB) *http.ServeMux {
	mux := http.NewServeMux()

	logMiddleware := middleware.Logging(logger)
	corsMiddleware := middleware.CORS

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if err := db.Health(r.Context()); err != nil {
			logger.Printf("Health check failed: %v", err)
			http.Error(w, "unhealthy", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Public API routes - no authentication
	mux.Handle("/api/posts", middleware.Chain(
		http.HandlerFunc(postHandler.ListPosts),
		corsMiddleware,
		logMiddleware,
	))
	mux.Handle("/api/posts/", middleware.Chain(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Handle /api/posts/{slug}
			if strings.HasPrefix(r.URL.Path, "/api/posts/") && r.URL.Path != "/api/posts/" {
				postHandler.GetPost(w, r)
				return
			}
			http.NotFound(w, r)
		}),
		corsMiddleware,
		logMiddleware,
	))

	// Admin API routes - require basic auth
	adminConfig := middleware.AdminConfig{
		Username: cfg.Admin.Username,
		Password: cfg.Admin.Password,
	}

	adminAuth := middleware.BasicAuth(adminConfig)

	mux.Handle("/api/admin/posts", middleware.Chain(
		http.HandlerFunc(postHandler.CreatePost),
		corsMiddleware,
		logMiddleware,
		adminAuth,
	))

	mux.Handle("/api/admin/posts/", middleware.Chain(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Route based on method
			switch r.Method {
			case http.MethodPut:
				postHandler.UpdatePost(w, r)
			case http.MethodDelete:
				postHandler.DeletePost(w, r)
			default:
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			}
		}),
		corsMiddleware,
		logMiddleware,
		adminAuth,
	))

	return mux
}
