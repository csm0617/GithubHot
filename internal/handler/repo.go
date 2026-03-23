package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/youruser/githubhot/internal/model"
	"github.com/youruser/githubhot/internal/repository"
	"github.com/youruser/githubhot/pkg/api"
)

type RepoHandler struct {
	repo repository.Repository
}

func NewRepoHandler(repo repository.Repository) *RepoHandler {
	return &RepoHandler{repo: repo}
}

func (h *RepoHandler) GetRepo(c *gin.Context) {
	owner := c.Param("owner")
	name := c.Param("name")
	id := fmt.Sprintf("%s/%s", owner, name)
	period := c.Query("period")

	var (
		repo *model.Repository
		err  error
	)

	if period != "" {
		if !isValidPeriod(period) {
			c.JSON(http.StatusBadRequest, api.ErrorResponse{
				Error: api.ErrorDetail{
					Code:    "INVALID_PERIOD",
					Message: "invalid 'period' parameter",
				},
			})
			return
		}
		repo, err = h.repo.GetByIDAndPeriod(c.Request.Context(), id, period)
	} else {
		repo, err = h.repo.GetByID(c.Request.Context(), id)
	}

	if err != nil {
		c.JSON(http.StatusNotFound, api.ErrorResponse{
			Error: api.ErrorDetail{
				Code:    "NOT_FOUND",
				Message: "repository not found",
			},
		})
		return
	}

	c.JSON(http.StatusOK, api.Response[model.Repository]{
		Data: *repo,
	})
}
