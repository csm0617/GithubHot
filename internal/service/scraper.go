package service

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/youruser/githubhot/internal/model"
	"github.com/youruser/githubhot/internal/repository"
)

type TrendingScraper interface {
	ScrapeTrending(since string) ([]model.Repository, error)
}

type ScraperService struct {
	scraper TrendingScraper
	repo    repository.Repository
	logger  *zap.Logger
}

func NewScraperService(
	scraper TrendingScraper,
	repo repository.Repository,
	logger *zap.Logger,
) *ScraperService {
	return &ScraperService{
		scraper: scraper,
		repo:    repo,
		logger:  logger,
	}
}

type ScrapeResult struct {
	Count   int    `json:"count"`
	Since   string `json:"since"`
	Message string `json:"message"`
}

func (s *ScraperService) FetchAndStore(ctx context.Context, since string) (*ScrapeResult, error) {
	s.logger.Info("scraping trending repos", zap.String("since", since))

	repos, err := s.scraper.ScrapeTrending(since)
	if err != nil {
		return nil, fmt.Errorf("scrape: %w", err)
	}

	s.logger.Info("scraped repos", zap.Int("count", len(repos)))

	for i := range repos {
		repos[i].Period = since

		existing, err := s.repo.GetByIDAndPeriod(ctx, repos[i].ID, since)
		if err == nil && existing != nil {
			repos[i].StarVelocity = repos[i].Stars - existing.Stars
		}
	}

	if err := s.repo.CreateBatch(ctx, repos); err != nil {
		return nil, fmt.Errorf("persist: %w", err)
	}

	s.logger.Info("stored repos",
		zap.Int("count", len(repos)),
		zap.String("since", since),
	)

	return &ScrapeResult{
		Count:   len(repos),
		Since:   since,
		Message: fmt.Sprintf("scraped %d trending repos (%s)", len(repos), since),
	}, nil
}

func (s *ScraperService) RefreshAll(ctx context.Context) error {
	s.logger.Info("refreshing all trending data")

	for _, period := range []string{"daily", "weekly", "monthly"} {
		if _, err := s.FetchAndStore(ctx, period); err != nil {
			s.logger.Error("failed to fetch trending period",
				zap.String("period", period),
				zap.Error(err),
			)
			return err
		}
	}

	s.logger.Info("refresh complete")
	return nil
}
