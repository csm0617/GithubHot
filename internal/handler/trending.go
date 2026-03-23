package handler

import (
	"fmt"
	"net/http"
	"sort"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/youruser/githubhot/internal/cache"
	"github.com/youruser/githubhot/internal/model"
	"github.com/youruser/githubhot/internal/repository"
	"github.com/youruser/githubhot/pkg/api"
)

type TrendingHandler struct {
	repo  repository.Repository
	cache *cache.Cache
}

func NewTrendingHandler(repo repository.Repository, c *cache.Cache) *TrendingHandler {
	return &TrendingHandler{repo: repo, cache: c}
}

func (h *TrendingHandler) GetTrending(c *gin.Context) {
	period := c.DefaultQuery("period", "daily")
	language := c.Query("language")
	sortBy := c.DefaultQuery("sort", "velocity")

	if !isValidPeriod(period) {
		c.JSON(http.StatusBadRequest, api.ErrorResponse{
			Error: api.ErrorDetail{
				Code:    "INVALID_PERIOD",
				Message: "invalid 'period' parameter",
			},
		})
		return
	}

	cacheKey := fmt.Sprintf("trending:%s:%s:%s", period, language, sortBy)

	if cached, ok := h.cache.Get(cacheKey); ok {
		if resp, ok := cached.(api.Response[[]model.Repository]); ok {
			resp.Meta.Cached = true
			c.JSON(http.StatusOK, resp)
			return
		}
	}

	limit := 30
	var repos []model.Repository
	var err error

	if language != "" {
		repos, err = h.repo.GetByLanguage(c.Request.Context(), period, language, limit)
	} else {
		repos, err = h.repo.GetTrending(c.Request.Context(), period, limit)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, api.ErrorResponse{
			Error: api.ErrorDetail{
				Code:    "FETCH_ERROR",
				Message: "failed to fetch trending repos",
			},
		})
		return
	}

	if sortBy == "stars" {
		sort.Slice(repos, func(i, j int) bool {
			return repos[i].Stars > repos[j].Stars
		})
	} else {
		sort.Slice(repos, func(i, j int) bool {
			return repos[i].StarVelocity > repos[j].StarVelocity
		})
	}

	now := time.Now()
	resp := api.Response[[]model.Repository]{
		Data: repos,
		Meta: &api.Meta{
			Count:    len(repos),
			Cached:   false,
			CachedAt: now.Format(time.RFC3339),
		},
	}

	h.cache.Set(cacheKey, resp)

	c.JSON(http.StatusOK, resp)
}
