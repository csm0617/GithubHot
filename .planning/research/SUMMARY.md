# Research Summary: GithubHot

**Date:** 2026-03-21
**Project:** GitHub Trending Dashboard for Developer Efficiency Tools

## Core Stack

| Layer | Recommendation | Confidence |
|-------|----------------|------------|
| **Frontend** | React 19 + Vite + shadcn/ui + TanStack Query | High |
| **Backend** | Go + Gin v1.9 + Colly (scraper) | High |
| **Database** | SQLite (v1) → PostgreSQL (production) | High |
| **Deployment** | Railway | High |

**Key Insight:** GitHub has no official "trending" API endpoint. Must scrape `github.com/trending` page or use third-party APIs.

## Table Stakes Features

- GitHub Trending data (daily/weekly/monthly)
- Language filtering (JS, Python, Go, Rust, etc.)
- Basic repo metadata (stars, forks, description)
- Direct GitHub links for each repo
- Responsive design with fast load times

## Top Differentiators

1. **Functional Categorization** — Beyond language, organize by use case (CLI tools, AI, automation, testing)
2. **Star Velocity Tracking** — Show "stars gained today/week" vs total stars
3. **Multi-Platform Aggregation** — GitHub + Hacker News + Product Hunt
4. **AI-Powered Search** — Semantic search for "find a CLI tool to boost terminal productivity"

## Architecture: Monolith for v1

- Single Go binary + React SPA (no microservices needed)
- Go backend: Clean Architecture (handler → service → repository)
- React frontend: Feature-based structure with TanStack Query
- GitHub data fetching: Background refresh (every 30 min) + in-memory cache
- API design: REST with standard JSON responses

## Critical Pitfalls to Avoid

| Pitfall | Severity | Prevention |
|---------|----------|------------|
| GitHub rate limits (dual-layered) | Critical | Use `go-github-ratelimit`, ETag conditional requests |
| Scraping fragility | High | Prefer API over scraping; fallback to scraping only |
| API key exposure | Critical | Never expose GitHub tokens to frontend |
| Cache stampedes | Medium | Use `singleflight` on cache miss |
| Large list rendering | Medium | Virtualization with `@tanstack/react-virtual` |

## Recommended Build Order

1. Go backend: domain models → GitHub adapter → service layer → HTTP handlers
2. React frontend: Vite setup → shadcn/ui → TanStack Query → trending page
3. Integration: API connection → filtering → search → bookmarks
4. Polish: responsive design → error handling → loading states

---

*Based on research from: STACK.md, FEATURES.md, ARCHITECTURE.md, PITFALLS.md*
