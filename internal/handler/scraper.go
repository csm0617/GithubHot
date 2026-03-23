package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/youruser/githubhot/internal/service"
)

type ScraperHandler struct {
	service *service.ScraperService
}

func NewScraperHandler(svc *service.ScraperService) *ScraperHandler {
	return &ScraperHandler{service: svc}
}

func (h *ScraperHandler) TriggerScrape(c *gin.Context) {
	since := c.DefaultQuery("since", "daily")
	if since != "daily" && since != "weekly" && since != "monthly" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid 'since' parameter"})
		return
	}

	result, err := h.service.FetchAndStore(c.Request.Context(), since)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
