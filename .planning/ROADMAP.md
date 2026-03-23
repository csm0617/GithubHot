# Roadmap: GithubHot

**Created:** 2026-03-21
**Granularity:** Fine (10 phases)
**Execution:** Parallel where possible

## Phases

### Phase 1: Go Backend Setup ✓
**Goal:** Initialize Go project with clean architecture structure
**Requirements:** (foundation — no direct req)
**Success Criteria:**
1. ✓ Go module initialized with proper structure (cmd/, internal/, pkg/)
2. ✓ Gin framework configured with middleware (CORS, logging, recovery)
3. ✓ Router skeleton ready for endpoints
4. ✓ Basic health check endpoint working

---

### Phase 2: Domain Models & Data Layer ✓
**Goal:** Define repository model and SQLite database setup
**Requirements:** TREND-03
**Success Criteria:**
1. ✓ Repository struct defined (name, owner, description, stars, language, url, star_velocity)
2. ✓ SQLite database schema created
3. ✓ Database connection and migration working
4. ✓ Repository CRUD operations implemented

---

### Phase 3: GitHub Data Fetching ✓
**Goal:** Fetch trending repositories from GitHub
**Requirements:** TREND-01, TREND-02, TREND-03
**Success Criteria:**
1. ✓ Can fetch daily trending repos from GitHub
2. ✓ Can fetch weekly trending repos from GitHub
3. ✓ Data persisted to SQLite database
4. ✓ Star velocity calculated (stars gained this period)

---

### Phase 4: REST API Endpoints ✓
**Goal:** Expose trending data via REST API
**Requirements:** API-01, API-02, API-03
**Success Criteria:**
1. ✓ GET /api/trending?period=daily|weekly returns repo list
2. ✓ GET /api/trending supports language filter parameter
3. ✓ GET /api/trending supports sort=stars parameter
4. ✓ Response includes metadata (cached status, update time)

---

### Phase 5: React Frontend Setup ✓
**Goal:** Initialize React project with Vite and shadcn/ui
**Requirements:** (foundation — no direct req)
**Success Criteria:**
1. ✓ Vite + React + TypeScript project created
2. ✓ shadcn/ui installed and configured
3. ✓ TanStack Query configured for data fetching
4. ✓ Basic layout and routing working

---

### Phase 6: Trending Display Page ✓
**Goal:** Display trending repositories in a list
**Requirements:** DISPLAY-01, DISPLAY-03
**Success Criteria:**
1. ✓ Repo cards show name, description, stars, language, author
2. ✓ Each card links to GitHub repository
3. ✓ Loading states displayed while fetching
4. ✓ Error states handled gracefully

---

### Phase 7: Filtering & Sorting ✓
**Goal:** Add language filter and star sort to trending page
**Requirements:** FILTER-01, FILTER-02
**Success Criteria:**
1. ✓ Language dropdown filters repos by selected language
2. ✓ Sort toggle switches between star count orders
3. ✓ Filter/sort state reflected in URL params (shareable)
4. ✓ Filter options populated from available languages

---

### Phase 8: Star Velocity Display ✓
**Goal:** Show star growth metrics for each repository
**Requirements:** DISPLAY-02
**Success Criteria:**
1. ✓ Each repo card shows stars gained today/this week
2. ✓ Velocity indicator highlights trending repos
3. ✓ Velocity data calculated from backend
4. ✓ Visual indicator distinguishes high-velocity repos

---

### Phase 9: Bookmark Feature ✓
**Goal:** Allow users to save repositories locally
**Requirements:** BOOKMARK-01, BOOKMARK-02, BOOKMARK-03
**Success Criteria:**
1. ✓ Bookmark button on each repo card
2. ✓ Bookmarks stored in browser localStorage
3. ✓ Bookmarked repos viewable in separate list
4. ✓ Bookmark state persists across page refreshes

---

### Phase 10: Responsive Design & Polish ✓
**Goal:** Ensure dashboard works on mobile and looks polished
**Requirements:** DISPLAY-04
**Success Criteria:**
1. ✓ Layout adapts to mobile screens (< 768px)
2. ✓ Touch-friendly interactions on mobile
3. ✓ Consistent spacing and typography
4. ✓ Loading skeletons for better perceived performance

---

## Coverage
- v1 requirements: 15 total
- Mapped to phases: 15
- Unmapped: 0 ✓

## Phase Dependencies

```
Phase 1 (Go Setup)
    ↓
Phase 2 (Models) → Phase 3 (Data Fetching) → Phase 4 (API)
                                                    ↓
Phase 5 (React Setup) → Phase 6 (Display) → Phase 7 (Filters) → Phase 8 (Velocity)
                                          → Phase 9 (Bookmarks)
                                          → Phase 10 (Responsive)
```

---
*Last updated: 2026-03-21 — MILESTONE COMPLETE 🎉*
