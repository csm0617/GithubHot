# Requirements: GithubHot

**Defined:** 2026-03-21
**Core Value:** Real-time discovery of developer efficiency tools on GitHub — one place to find, track, and stay updated on tools that make you more productive.

## v1 Requirements

Requirements for initial release. Each maps to roadmap phases.

### Data Fetching

- [ ] **TREND-01**: Display daily trending GitHub repositories
- [ ] **TREND-02**: Display weekly trending GitHub repositories
- [ ] **TREND-03**: Backend fetches trending data via GitHub API/scraping

### Filtering & Sorting

- [ ] **FILTER-01**: User can filter trending repos by programming language
- [ ] **FILTER-02**: User can sort repos by star count

### Repository Display

- [ ] **DISPLAY-01**: Show repo card with name, description, star count, language, and author
- [ ] **DISPLAY-02**: Show star velocity (stars gained today/this week)
- [ ] **DISPLAY-03**: Direct link to GitHub repository from each card
- [ ] **DISPLAY-04**: Responsive layout that works on mobile devices

### Bookmarks

- [ ] **BOOKMARK-01**: User can save/bookmark a repository
- [ ] **BOOKMARK-02**: Bookmarks stored in browser local storage (no login required)
- [ ] **BOOKMARK-03**: User can view bookmarked repositories list

### API

- [ ] **API-01**: REST API serves trending data as JSON
- [ ] **API-02**: API supports language filter and sort parameters
- [ ] **API-03**: API response includes metadata (cached status, update time)

## v2 Requirements

Deferred to future release. Tracked but not in current roadmap.

### Data Fetching

- **TREND-04**: Monthly trending view
- **TREND-05**: Background auto-refresh every 30 minutes
- **TREND-06**: Multi-platform aggregation (Hacker News, Product Hunt)

### Filtering & Search

- **FILTER-03**: Category filter (CLI tools, AI, automation, testing, etc.)
- **FILTER-04**: Keyword search across repositories
- **FILTER-05**: AI-powered semantic search

### Display

- **DISPLAY-05**: Repository health metrics (last update, open issues)
- **DISPLAY-06**: Dedicated bookmarks page with search/filter
- **DISPLAY-07**: Dark mode support

## Out of Scope

| Feature | Reason |
|---------|--------|
| User accounts / authentication | Keep v1 simple, no login required |
| Social features (comments, sharing) | Focus on discovery, not community |
| Historical trend analysis | Real-time trending only for v1 |
| Mobile app | Web-first responsive design sufficient |
| Real-time WebSocket updates | On-page-load refresh is simpler, sufficient for v1 |

## Traceability

Which phases cover which requirements. Updated during roadmap creation.

| Requirement | Phase | Status |
|-------------|-------|--------|
| TREND-01 | Phase 3 | Pending |
| TREND-02 | Phase 3 | Pending |
| TREND-03 | Phase 3 | Pending |
| FILTER-01 | Phase 7 | Pending |
| FILTER-02 | Phase 7 | Pending |
| DISPLAY-01 | Phase 6 | Pending |
| DISPLAY-02 | Phase 8 | Pending |
| DISPLAY-03 | Phase 6 | Pending |
| DISPLAY-04 | Phase 10 | Pending |
| BOOKMARK-01 | Phase 9 | Pending |
| BOOKMARK-02 | Phase 9 | Pending |
| BOOKMARK-03 | Phase 9 | Pending |
| API-01 | Phase 4 | Pending |
| API-02 | Phase 4 | Pending |
| API-03 | Phase 4 | Pending |

**Coverage:**
- v1 requirements: 15 total
- Mapped to phases: 15
- Unmapped: 0 ✓

---
*Requirements defined: 2026-03-21*
*Last updated: 2026-03-21 after roadmap creation*
