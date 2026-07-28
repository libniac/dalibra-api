package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"dalibra-api/internal/config"
	authrepository "dalibra-api/internal/modules/auth/repository"
	authservice "dalibra-api/internal/modules/auth/service"
	authhttp "dalibra-api/internal/modules/auth/transport/http"
	catalogpdf "dalibra-api/internal/modules/clothing/catalogpdf"
	clothingrepository "dalibra-api/internal/modules/clothing/repository"
	clothingservice "dalibra-api/internal/modules/clothing/service"
	clothinghttp "dalibra-api/internal/modules/clothing/transport/http"
	mediarepository "dalibra-api/internal/modules/media/repository"
	mediaservice "dalibra-api/internal/modules/media/service"
	mediahttp "dalibra-api/internal/modules/media/transport/http"
	"dalibra-api/internal/platform/migration"
	"dalibra-api/internal/shared/httpx"

	"gorm.io/gorm"
)

type App struct {
	server *http.Server
	db     *gorm.DB
}

func New(cfg config.Config, db *gorm.DB, logger *slog.Logger) (*App, error) {
	if err := migration.Run(db); err != nil {
		return nil, fmt.Errorf("migrate database: %w", err)
	}

	authRepository := authrepository.NewGORMRepository(db)
	authService := authservice.New(authRepository, authservice.Config{
		Secret:   cfg.Auth.JWTSecret,
		Issuer:   cfg.Auth.JWTIssuer,
		Audience: cfg.Auth.JWTAudience,
		TokenTTL: cfg.Auth.TokenTTL,
	})
	if err := authService.BootstrapAdmin(context.Background(), authservice.BootstrapInput{
		Name:     cfg.Auth.BootstrapName,
		Email:    cfg.Auth.BootstrapEmail,
		Password: cfg.Auth.BootstrapPassword,
	}); err != nil {
		return nil, fmt.Errorf("bootstrap administrator: %w", err)
	}
	authMiddleware := authhttp.NewMiddleware(authService)
	authHandler := authhttp.NewHandler(authService, authMiddleware)

	clothingRepository := clothingrepository.NewGORMRepository(db)
	clothingService := clothingservice.New(clothingRepository)
	clothingPDFGenerator := catalogpdf.New(cfg.Storage.UploadDirectory)
	clothingHandler := clothinghttp.NewHandler(clothingService, clothingPDFGenerator)

	imageStorage := mediarepository.NewLocalStorage(cfg.Storage.UploadDirectory)
	mediaService := mediaservice.New(imageStorage, cfg.Storage.MaxImageBytes)
	mediaHandler := mediahttp.NewHandler(mediaService, cfg.Storage.MaxImageBytes)

	mux := http.NewServeMux()
	registerHealthRoutes(mux, db)
	authHandler.Register(mux)
	clothingHandler.Register(mux, authMiddleware.RequireAdmin)
	mediaHandler.Register(mux, authMiddleware.RequireAdmin)
	mux.Handle(
		"GET /uploads/",
		http.StripPrefix(
			"/uploads/",
			http.FileServer(http.Dir(cfg.Storage.UploadDirectory)),
		),
	)

	handler := recoverer(logger, requestLogger(logger, cors(cfg.CORS.AllowedOrigins, mux)))
	httpServer := &http.Server{
		Addr:              fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:           handler,
		ReadTimeout:       cfg.Server.ReadTimeout,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      cfg.Server.WriteTimeout,
		IdleTimeout:       cfg.Server.IdleTimeout,
	}

	return &App{server: httpServer, db: db}, nil
}

func (a *App) Address() string {
	return a.server.Addr
}

func (a *App) ListenAndServe() error {
	err := a.server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (a *App) Shutdown(ctx context.Context) error {
	if err := a.server.Shutdown(ctx); err != nil {
		return err
	}
	sqlDB, err := a.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

func registerHealthRoutes(mux *http.ServeMux, db *gorm.DB) {
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		sqlDB, err := db.DB()
		if err != nil || sqlDB.PingContext(r.Context()) != nil {
			httpx.JSON(w, http.StatusServiceUnavailable, map[string]string{
				"status":   "unavailable",
				"database": "down",
			})
			return
		}
		httpx.JSON(w, http.StatusOK, map[string]string{
			"status":   "ok",
			"database": "up",
		})
	})
}
