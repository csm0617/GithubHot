package repository

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/youruser/githubhot/internal/model"
)

func TestSQLiteRepositorySeparatesRecordsByPeriod(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	db := openTestDB(t)

	repoStore := NewSQLiteRepository(db)

	daily := model.Repository{
		ID:           "acme/toolkit",
		Name:         "toolkit",
		Owner:        "acme",
		Description:  "daily snapshot",
		Stars:        100,
		Forks:        10,
		Language:     "Go",
		URL:          "https://github.com/acme/toolkit",
		Period:       "daily",
		StarVelocity: 5,
		ScrapedAt:    time.Date(2026, 3, 23, 8, 0, 0, 0, time.UTC),
	}

	weekly := model.Repository{
		ID:           daily.ID,
		Name:         daily.Name,
		Owner:        daily.Owner,
		Description:  "weekly snapshot",
		Stars:        400,
		Forks:        20,
		Language:     "Go",
		URL:          daily.URL,
		Period:       "weekly",
		StarVelocity: 40,
		ScrapedAt:    time.Date(2026, 3, 23, 9, 0, 0, 0, time.UTC),
	}

	if err := repoStore.CreateBatch(ctx, []model.Repository{daily, weekly}); err != nil {
		t.Fatalf("CreateBatch() error = %v", err)
	}

	dailyRepos, err := repoStore.GetTrending(ctx, "daily", 10)
	if err != nil {
		t.Fatalf("GetTrending(daily) error = %v", err)
	}
	if len(dailyRepos) != 1 {
		t.Fatalf("GetTrending(daily) len = %d, want 1", len(dailyRepos))
	}
	if dailyRepos[0].Period != "daily" || dailyRepos[0].Stars != 100 {
		t.Fatalf("GetTrending(daily) repo = %+v, want daily snapshot", dailyRepos[0])
	}

	weeklyRepos, err := repoStore.GetTrending(ctx, "weekly", 10)
	if err != nil {
		t.Fatalf("GetTrending(weekly) error = %v", err)
	}
	if len(weeklyRepos) != 1 {
		t.Fatalf("GetTrending(weekly) len = %d, want 1", len(weeklyRepos))
	}
	if weeklyRepos[0].Period != "weekly" || weeklyRepos[0].Stars != 400 {
		t.Fatalf("GetTrending(weekly) repo = %+v, want weekly snapshot", weeklyRepos[0])
	}

	langRepos, err := repoStore.GetByLanguage(ctx, "weekly", "Go", 10)
	if err != nil {
		t.Fatalf("GetByLanguage() error = %v", err)
	}
	if len(langRepos) != 1 || langRepos[0].Period != "weekly" {
		t.Fatalf("GetByLanguage() repos = %+v, want one weekly repo", langRepos)
	}
}

func TestSQLiteRepositoryGetByIDReturnsLatestSnapshotAndPeriodLookup(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	db := openTestDB(t)

	repoStore := NewSQLiteRepository(db)

	earlier := model.Repository{
		ID:           "acme/insight",
		Name:         "insight",
		Owner:        "acme",
		Description:  "daily snapshot",
		Stars:        120,
		Forks:        12,
		Language:     "TypeScript",
		URL:          "https://github.com/acme/insight",
		Period:       "daily",
		StarVelocity: 8,
		ScrapedAt:    time.Date(2026, 3, 23, 8, 0, 0, 0, time.UTC),
	}

	later := model.Repository{
		ID:           earlier.ID,
		Name:         earlier.Name,
		Owner:        earlier.Owner,
		Description:  "monthly snapshot",
		Stars:        600,
		Forks:        50,
		Language:     earlier.Language,
		URL:          earlier.URL,
		Period:       "monthly",
		StarVelocity: 75,
		ScrapedAt:    time.Date(2026, 3, 23, 10, 0, 0, 0, time.UTC),
	}

	if err := repoStore.CreateBatch(ctx, []model.Repository{earlier, later}); err != nil {
		t.Fatalf("CreateBatch() error = %v", err)
	}

	gotLatest, err := repoStore.GetByID(ctx, earlier.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if gotLatest.Period != "monthly" || gotLatest.Stars != 600 {
		t.Fatalf("GetByID() repo = %+v, want latest monthly snapshot", gotLatest)
	}

	gotDaily, err := repoStore.GetByIDAndPeriod(ctx, earlier.ID, "daily")
	if err != nil {
		t.Fatalf("GetByIDAndPeriod() error = %v", err)
	}
	if gotDaily.Period != "daily" || gotDaily.Stars != 120 {
		t.Fatalf("GetByIDAndPeriod() repo = %+v, want daily snapshot", gotDaily)
	}
}

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "githubhot-test.db")
	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() {
		db.Close()
	})

	if err := Migrate(context.Background(), db); err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}

	return db
}
