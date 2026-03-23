package service

import (
	"context"
	"time"

	"go.uber.org/zap"
)

type Scheduler struct {
	service  *ScraperService
	interval time.Duration
	logger   *zap.Logger
	stop     context.CancelFunc
}

func NewScheduler(
	service *ScraperService,
	interval time.Duration,
	logger *zap.Logger,
) *Scheduler {
	return &Scheduler{
		service:  service,
		interval: interval,
		logger:   logger,
	}
}

func (s *Scheduler) Start(ctx context.Context) {
	ctx, s.stop = context.WithCancel(ctx)

	s.logger.Info("starting scraper scheduler",
		zap.Duration("interval", s.interval),
	)

	go func() {
		ticker := time.NewTicker(s.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				s.logger.Info("scheduler stopped")
				return
			case <-ticker.C:
				s.logger.Info("running scheduled scrape")
				if err := s.service.RefreshAll(ctx); err != nil {
					s.logger.Error("scheduled scrape failed", zap.Error(err))
				}
			}
		}
	}()
}

func (s *Scheduler) Stop() {
	if s.stop != nil {
		s.stop()
	}
}
