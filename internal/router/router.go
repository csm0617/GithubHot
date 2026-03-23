package router

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/youruser/githubhot/internal/config"
	"github.com/youruser/githubhot/internal/handler"
	"github.com/youruser/githubhot/internal/middleware"
	"github.com/youruser/githubhot/internal/repository"
)

func Setup(cfg *config.Config, log *zap.Logger,
	repoRepo repository.Repository,
	bookmarkRepo repository.BookmarkRepository,
	scraperHandler *handler.ScraperHandler,
	trendingHandler *handler.TrendingHandler,
	repoHandler *handler.RepoHandler) *gin.Engine {

	r := gin.New()

	r.Use(middleware.Recovery(log))
	r.Use(middleware.Logger(log))
	r.Use(middleware.CORS(cfg.CORS.AllowedOrigins))

	r.GET("/health", handler.HealthCheck)

	v1 := r.Group("/api/v1")
	{
		v1.GET("/ping", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "pong"})
		})
		v1.POST("/scrape", scraperHandler.TriggerScrape)
		v1.GET("/trending", trendingHandler.GetTrending)
		v1.GET("/repos/:owner/:name", repoHandler.GetRepo)
	}

	return r
}
