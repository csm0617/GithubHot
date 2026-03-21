<!-- GSD:project-start source:PROJECT.md -->
## Project

**GithubHot**

A web dashboard for discovering and monitoring trending GitHub projects focused on developer efficiency tools. The user wants to stay current with tools like gsd, superpowers, gitnexus, and skills that boost development productivity. The dashboard pulls GitHub trending data in real-time and allows browsing all trending repos with a focus on dev tools.

**Core Value:** Real-time discovery of developer efficiency tools on GitHub — one place to find, track, and stay updated on tools that make you more productive.

### Constraints

- **Tech Stack**: React frontend, Go backend — user's explicit preference
- **Data Source**: GitHub trending page or API — no premium API access assumed
- **Deployment**: Self-hosted for v1 (no cloud deployment target specified)
- **Performance**: Page load should feel instant — trending data cached server-side
<!-- GSD:project-end -->

<!-- GSD:stack-start source:research/STACK.md -->
## Technology Stack

## Overview
## 1. Frontend Stack (React)
### Recommended Stack
| Layer | Tool | Confidence |
|-------|------|------------|
| Framework | React 19 + Vite | **High** |
| State Management | TanStack Query (server state) + Zustand (client state) | **High** |
| UI Library | shadcn/ui (Radix UI + Tailwind) | **High** |
| Data Tables | TanStack Table v8 | **High** |
| Routing | React Router v7 | **High** |
| Forms | React Hook Form + Zod | **High** |
| Charts | Recharts | **Medium** |
### Rationale
- Faster dev server startup
- Simpler deployment (static files)
- No SSR overhead for dashboard-style apps
- Next.js adds complexity you don't need
- Built-in caching and background refetching
- Reduces data-fetching code by 60-70% vs manual useEffect
- Handles loading states, errors, and stale data automatically
- Query key system makes cache management predictable
- Copy-paste model (zero runtime dependencies)
- ~50KB gzipped vs 100KB+ for MUI
- Full code ownership and customization
- Built on accessible Radix UI primitives
- Works seamlessly with Tailwind CSS v4
### Code Structure
## 2. Backend Stack (Go)
### Recommended Framework: Gin
| Aspect | Recommendation | Confidence |
|--------|---------------|------------|
| Framework | Gin v1.9+ | **High** |
| Scraper | Colly v2 | **High** |
| Database Driver | pgx v5 (for PostgreSQL) | **High** |
### Why Gin over alternatives?
| Framework | Pros | Cons | Best For |
|-----------|------|------|----------|
| **Gin** | Largest ecosystem, easy learning curve, production-proven | Slightly slower than Fiber | Most projects ✓ |
| Fiber | Fastest raw performance (fasthttp) | Uses non-standard net/http, smaller ecosystem | Microservices, edge |
| Echo | Built-in features, good docs | Slightly slower | Enterprise |
| Chi | Lightest, standard library compatible | Minimal features | Clean architecture |
- Largest community and middleware ecosystem
- Easy JSON validation and binding (critical for API responses)
- 1-2 day learning curve
- Battle-tested at scale
### Scraper Strategy
### Backend Structure
## 3. Data Fetching Strategy
### The GitHub Trending Problem
| Method | Pros | Cons | Cost |
|--------|------|------|------|
| GitHub Search API | Reliable, structured | Doesn't give "trending", only search | Free tier: 10 req/min |
| HTML Scraping | Full trending data | Fragile to HTML changes | Free |
| Third-party scrapers | Already built | Dependency, cost | ~$0.001/run |
### Recommended Hybrid Approach
- No "trending" endpoint exists
- Would need to query repositories by star growth (complex, rate-limited)
- Scraping is simpler for this use case
- GitHub updated unauthenticated rate limits in May 2025
- Scraping the HTML page is not affected by API rate limits
- Use authentication for API calls if needed
## 4. Database Choice
### Recommendation: SQLite (v1) → PostgreSQL (production)
| Database | Pros | Cons | Confidence |
|----------|------|------|------------|
| **SQLite** | Zero setup, file-based, great for v1 | Limited concurrency | **High** for v1 |
| **PostgreSQL** | Production-ready, better concurrency | Requires separate service | **High** for production |
| **Redis** | Fast caching | Another dependency | **Medium** |
### Why SQLite first?
- Data is mostly append-only (scraped repos, user bookmarks)
- Write volume is low (30-60 min scraping interval)
- No real-time requirements (page load = on demand)
- Zero infrastructure overhead
- Single-file database (easy backup)
- Handles 100K+ reads per second
- Upgrade path to PostgreSQL is straightforward
### Schema Design
### When to use Redis?
- You need sub-millisecond caching beyond what DB provides
- Real-time WebSocket updates
- Session management
## 5. Deployment Recommendations
### Recommended Platform: Railway
| Platform | Pros | Cons | Best For |
|----------|------|------|----------|
| **Railway** | Fastest deploy, GitHub integration | Newer platform | **Side projects, v1** |
| Render | Complete PaaS, free tier | Slower deploys | Production apps |
| Fly.io | Global edge, multi-region | Complex setup | Global apps |
- GitHub push → production in seconds
- Built-in PostgreSQL (with SQLite option)
- $5/month credit on free tier
- No Docker knowledge required
- Handles both frontend and backend
### Deployment Architecture
- Single repository
- Single deployment
- Go serves React build in production
### Docker Setup (if needed)
# Backend
## Summary Table
| Layer | Recommended | Confidence | Alternative |
|-------|-------------|------------|-------------|
| Frontend | React 19 + Vite + shadcn/ui | High | Next.js 15 |
| State | TanStack Query + Zustand | High | Redux Toolkit |
| Tables | TanStack Table v8 | High | AG Grid |
| Backend | Gin v1.9 | High | Echo, Fiber |
| Scraper | Colly v2 | High | chromedp |
| Database | SQLite → PostgreSQL | High | - |
| Deploy | Railway | High | Render, Fly.io |
## Implementation Priority
<!-- GSD:stack-end -->

<!-- GSD:conventions-start source:CONVENTIONS.md -->
## Conventions

Conventions not yet established. Will populate as patterns emerge during development.
<!-- GSD:conventions-end -->

<!-- GSD:architecture-start source:ARCHITECTURE.md -->
## Architecture

Architecture not yet mapped. Follow existing patterns found in the codebase.
<!-- GSD:architecture-end -->

<!-- GSD:workflow-start source:GSD defaults -->
## GSD Workflow Enforcement

Before using Edit, Write, or other file-changing tools, start work through a GSD command so planning artifacts and execution context stay in sync.

Use these entry points:
- `/gsd:quick` for small fixes, doc updates, and ad-hoc tasks
- `/gsd:debug` for investigation and bug fixing
- `/gsd:execute-phase` for planned phase work

Do not make direct repo edits outside a GSD workflow unless the user explicitly asks to bypass it.
<!-- GSD:workflow-end -->



<!-- GSD:profile-start -->
## Developer Profile

> Profile not yet configured. Run `/gsd:profile-user` to generate your developer profile.
> This section is managed by `generate-claude-profile` -- do not edit manually.
<!-- GSD:profile-end -->
