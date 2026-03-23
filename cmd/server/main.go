package main

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"github.com/youruser/githubhot/internal/cache"
	"github.com/youruser/githubhot/internal/config"
	"github.com/youruser/githubhot/internal/handler"
	"github.com/youruser/githubhot/internal/repository"
	"github.com/youruser/githubhot/internal/router"
	"github.com/youruser/githubhot/internal/scraper"
	"github.com/youruser/githubhot/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	logger, err := newLogger(cfg.Server.LogLevel)
	if err != nil {
		log.Fatalf("failed to create logger: %v", err)
	}
	defer logger.Sync()

	db, err := repository.Open(cfg.Database.Path)
	if err != nil {
		logger.Fatal("failed to open database", zap.Error(err))
	}
	defer db.Close()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := repository.Migrate(ctx, db); err != nil {
		logger.Fatal("failed to migrate database", zap.Error(err))
	}
	logger.Info("database migrated", zap.String("path", cfg.Database.Path))

	repoRepo := repository.NewSQLiteRepository(db)
	bookmarkRepo := repository.NewSQLiteBookmarkRepository(db)

	ghScraper := scraper.NewGitHubScraper()
	scraperSvc := service.NewScraperService(ghScraper, repoRepo, logger)
	scraperHandler := handler.NewScraperHandler(scraperSvc)

	interval, err := time.ParseDuration(cfg.Scraper.Interval)
	if err != nil {
		interval = 30 * time.Minute
	}
	scheduler := service.NewScheduler(scraperSvc, interval, logger)
	scheduler.Start(ctx)
	defer scheduler.Stop()

	go func() {
		logger.Info("running initial scrape")
		if err := scraperSvc.RefreshAll(ctx); err != nil {
			logger.Error("initial scrape failed", zap.Error(err))
		}
	}()

	apiCache := cache.New(5 * time.Minute)
	defer apiCache.Stop()

	trendingHandler := handler.NewTrendingHandler(repoRepo, apiCache)
	repoHandler := handler.NewRepoHandler(repoRepo)

	r := router.Setup(cfg, logger, repoRepo, bookmarkRepo, scraperHandler, trendingHandler, repoHandler)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	logger.Info("starting server", zap.String("addr", addr))

	go func() {
		if err := r.Run(addr); err != nil {
			logger.Fatal("server failed", zap.Error(err))
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down gracefully")
}

func newLogger(level string) (*zap.Logger, error) {
	var cfg zap.Config
	if level == "debug" {
		cfg = zap.NewDevelopmentConfig()
	} else {
		cfg = zap.NewProductionConfig()
	}
	return cfg.Build()
}
