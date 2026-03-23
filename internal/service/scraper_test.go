package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/youruser/githubhot/internal/model"
)

func TestScraperServiceRefreshAllFetchesAllSupportedPeriods(t *testing.T) {
	t.Parallel()

	repoStore := &stubRepository{}
	scraper := &stubScraper{
		results: map[string][]model.Repository{
			"daily": {
				{ID: "acme/tool", Name: "tool", Owner: "acme", URL: "https://github.com/acme/tool"},
			},
			"weekly": {
				{ID: "acme/tool", Name: "tool", Owner: "acme", URL: "https://github.com/acme/tool"},
			},
			"monthly": {
				{ID: "acme/tool", Name: "tool", Owner: "acme", URL: "https://github.com/acme/tool"},
			},
		},
	}

	svc := NewScraperService(scraper, repoStore, zap.NewNop())

	if err := svc.RefreshAll(context.Background()); err != nil {
		t.Fatalf("RefreshAll() error = %v", err)
	}

	want := []string{"daily", "weekly", "monthly"}
	if len(scraper.calls) != len(want) {
		t.Fatalf("ScrapeTrending() calls = %v, want %v", scraper.calls, want)
	}
	for i, period := range want {
		if scraper.calls[i] != period {
			t.Fatalf("ScrapeTrending() calls = %v, want %v", scraper.calls, want)
		}
	}
}

func TestScraperServiceFetchAndStoreUsesSamePeriodForVelocity(t *testing.T) {
	t.Parallel()

	repoStore := &stubRepository{
		byIDAndPeriod: map[string]*model.Repository{
			"acme/tool|daily": {
				ID:     "acme/tool",
				Stars:  90,
				Period: "daily",
			},
			"acme/tool|weekly": {
				ID:     "acme/tool",
				Stars:  20,
				Period: "weekly",
			},
		},
	}
	scraper := &stubScraper{
		results: map[string][]model.Repository{
			"daily": {
				{
					ID:     "acme/tool",
					Name:   "tool",
					Owner:  "acme",
					URL:    "https://github.com/acme/tool",
					Stars:  100,
					Period: "daily",
				},
			},
		},
	}

	svc := NewScraperService(scraper, repoStore, zap.NewNop())

	if _, err := svc.FetchAndStore(context.Background(), "daily"); err != nil {
		t.Fatalf("FetchAndStore() error = %v", err)
	}

	if len(repoStore.savedBatches) != 1 {
		t.Fatalf("saved batches = %d, want 1", len(repoStore.savedBatches))
	}
	saved := repoStore.savedBatches[0]
	if len(saved) != 1 {
		t.Fatalf("saved repos len = %d, want 1", len(saved))
	}
	if saved[0].StarVelocity != 10 {
		t.Fatalf("StarVelocity = %d, want 10", saved[0].StarVelocity)
	}
	if saved[0].Period != "daily" {
		t.Fatalf("Period = %q, want daily", saved[0].Period)
	}
}

type stubScraper struct {
	calls   []string
	results map[string][]model.Repository
	err     error
}

func (s *stubScraper) ScrapeTrending(since string) ([]model.Repository, error) {
	s.calls = append(s.calls, since)
	if s.err != nil {
		return nil, s.err
	}
	repos, ok := s.results[since]
	if !ok {
		return nil, errors.New("missing result for period")
	}
	return repos, nil
}

type stubRepository struct {
	byIDAndPeriod map[string]*model.Repository
	savedBatches  [][]model.Repository
}

func (r *stubRepository) GetByID(context.Context, string) (*model.Repository, error) {
	return nil, errors.New("not implemented")
}

func (r *stubRepository) GetByIDAndPeriod(_ context.Context, id string, period string) (*model.Repository, error) {
	repo, ok := r.byIDAndPeriod[id+"|"+period]
	if !ok {
		return nil, errors.New("not found")
	}
	return repo, nil
}

func (r *stubRepository) GetByLanguage(context.Context, string, string, int) ([]model.Repository, error) {
	return nil, errors.New("not implemented")
}

func (r *stubRepository) GetTrending(context.Context, string, int) ([]model.Repository, error) {
	return nil, errors.New("not implemented")
}

func (r *stubRepository) Create(context.Context, model.Repository) error {
	return errors.New("not implemented")
}

func (r *stubRepository) CreateBatch(_ context.Context, repos []model.Repository) error {
	cp := append([]model.Repository(nil), repos...)
	r.savedBatches = append(r.savedBatches, cp)
	return nil
}

func (r *stubRepository) DeleteOlderThan(context.Context, time.Time) error {
	return errors.New("not implemented")
}
