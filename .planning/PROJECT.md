# GithubHot

## What This Is

A web dashboard for discovering and monitoring trending GitHub projects focused on developer efficiency tools. The user wants to stay current with tools like gsd, superpowers, gitnexus, and skills that boost development productivity. The dashboard pulls GitHub trending data in real-time and allows browsing all trending repos with a focus on dev tools.

## Core Value

Real-time discovery of developer efficiency tools on GitHub — one place to find, track, and stay updated on tools that make you more productive.

## Requirements

### Validated

(None yet — ship to validate)

### Active

- [ ] Dashboard displays GitHub trending repositories in real-time
- [ ] Repositories are categorized by type (CLI tools, web frameworks, AI tools, etc.)
- [ ] Users can filter trending repos by category
- [ ] Users can search across trending repositories
- [ ] Users can bookmark/favorite repositories for later
- [ ] Star count and trend indicators visible for each repo
- [ ] Dev tools are highlighted/promoted in the UI

### Out of Scope

- User accounts / authentication — keep it simple for v1, no login required
- Social features (comments, sharing) — focus on discovery, not community
- Historical trend analysis — real-time trending only for v1
- Mobile app — web-first responsive design

## Context

- The user specifically wants to track tools like gsd, superpowers, gitnexus, skills
- GitHub trending data can be scraped from github.com/trending or via GitHub API
- Real-time means on-page-load refresh (not WebSocket live updates)
- The project should be a monorepo with React frontend and Go backend

## Constraints

- **Tech Stack**: React frontend, Go backend — user's explicit preference
- **Data Source**: GitHub trending page or API — no premium API access assumed
- **Deployment**: Self-hosted for v1 (no cloud deployment target specified)
- **Performance**: Page load should feel instant — trending data cached server-side

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| React + Go stack | User preference for familiar, performant stack | — Pending |
| Real-time on load | Balance freshness with simplicity (no WebSocket complexity) | — Pending |
| No auth for v1 | Faster shipping, can add later if needed | — Pending |
| Category-based filtering | Primary discovery mechanism for dev tools | — Pending |

## Evolution

This document evolves at phase transitions and milestone boundaries.

**After each phase transition** (via `/gsd-transition`):
1. Requirements invalidated? → Move to Out of Scope with reason
2. Requirements validated? → Move to Validated with phase reference
3. New requirements emerged? → Add to Active
4. Decisions to log? → Add to Key Decisions
5. "What This Is" still accurate? → Update if drifted

**After each milestone** (via `/gsd-complete-milestone`):
1. Full review of all sections
2. Core Value check — still the right priority?
3. Audit Out of Scope — reasons still valid?
4. Update Context with current state

---
*Last updated: 2026-03-21 after initialization*
