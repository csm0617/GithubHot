package scraper

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gocolly/colly/v2"

	"github.com/youruser/githubhot/internal/model"
)

type GitHubScraper struct {
	userAgent string
}

func NewGitHubScraper() *GitHubScraper {
	return &GitHubScraper{userAgent: "githubhot/1.0"}
}

func (s *GitHubScraper) ScrapeTrending(since string) ([]model.Repository, error) {
	url := "https://github.com/trending"
	if since == "weekly" {
		url += "?since=weekly"
	} else if since == "monthly" {
		url += "?since=monthly"
	}

	c := colly.NewCollector(
		colly.UserAgent(s.userAgent),
	)

	var repos []model.Repository
	var scrapeErr error

	c.OnHTML("article.Box-row", func(e *colly.HTMLElement) {
		repo := model.Repository{
			Period:    since,
			ScrapedAt: time.Now(),
		}

		linkEl := e.DOM.Find("h2 a")
		if linkEl.Length() == 0 {
			return
		}

		href, _ := linkEl.Attr("href")
		href = strings.Trim(href, "/")
		parts := strings.Split(href, "/")
		if len(parts) >= 2 {
			repo.Owner = parts[0]
			repo.Name = parts[1]
			repo.ID = fmt.Sprintf("%s/%s", repo.Owner, repo.Name)
			repo.URL = fmt.Sprintf("https://github.com/%s", repo.ID)
		}

		descEl := e.DOM.Find("p")
		if descEl.Length() > 0 {
			repo.Description = strings.TrimSpace(descEl.Text())
		}

		langEl := e.DOM.Find("[itemprop='programmingLanguage']")
		if langEl.Length() > 0 {
			repo.Language = strings.TrimSpace(langEl.Text())
		}

		starEl := e.DOM.Find("a[href*='/stargazers']")
		if starEl.Length() > 0 {
			starText := strings.TrimSpace(starEl.Text())
			starText = strings.ReplaceAll(starText, ",", "")
			starText = strings.TrimSpace(starText)
			if stars, err := strconv.Atoi(starText); err == nil {
				repo.Stars = stars
			}
		}

		forkEl := e.DOM.Find("a[href*='/forks']")
		if forkEl.Length() > 0 {
			forkText := strings.TrimSpace(forkEl.Text())
			forkText = strings.ReplaceAll(forkText, ",", "")
			forkText = strings.TrimSpace(forkText)
			if forks, err := strconv.Atoi(forkText); err == nil {
				repo.Forks = forks
			}
		}

		repos = append(repos, repo)
	})

	c.OnError(func(r *colly.Response, err error) {
		scrapeErr = fmt.Errorf("scrape failed: %w", err)
	})

	if err := c.Visit(url); err != nil {
		return nil, fmt.Errorf("visit failed: %w", err)
	}

	if scrapeErr != nil {
		return nil, scrapeErr
	}

	return repos, nil
}
