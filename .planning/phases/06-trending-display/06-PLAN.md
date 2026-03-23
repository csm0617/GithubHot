# Phase 6: Trending Display Page — Execution Plan

**Generated:** 2026-03-21
**Goal:** Display trending repositories in a list

## Context Summary

Phase 6 creates the main trending display with repo cards. Visual phase using shadcn/ui components.

---

## Implementation Steps

### Step 1: Create RepoCard component

**Files:** `frontend/src/components/RepoCard.tsx`
**Details:**
- shadcn Card with owner/name, description, stats
- Language badge with color
- Star velocity indicator
- Link to GitHub repo
**Verification:** Component renders

---

### Step 2: Create RepoGrid component

**Files:** `frontend/src/components/RepoGrid.tsx`
**Details:**
- Responsive grid (1/2/3 columns)
- Loading skeletons
- Empty state
- Error state with retry
**Verification:** Grid renders with data

---

### Step 3: Create PeriodSelector component

**Files:** `frontend/src/components/PeriodSelector.tsx`
**Details:**
- Toggle between daily/weekly/monthly
- shadcn Tabs component
**Verification:** Selector works

---

### Step 4: Create language colors utility

**Files:** `frontend/src/lib/languages.ts`
**Details:**
- Map of language → hex color
- GitHub's standard language colors
**Verification:** Colors display correctly

---

### Step 5: Update HomePage with full UI

**Files:** `frontend/src/pages/HomePage.tsx`
**Details:**
- Integrate PeriodSelector + RepoGrid
- Wire state for period/language/sort
- Use useTrending hook
**Verification:** Page renders with API data

---

### Step 6: Add shadcn Card component

**Commands:**
```bash
npx shadcn@latest add card badge skeleton tabs
```
**Verification:** Components installed

---

## Verification Checklist

- [ ] `npm run build` compiles
- [ ] Repo cards display with all fields
- [ ] Period selector switches between daily/weekly
- [ ] Loading skeletons show while fetching
- [ ] Error state shows retry button
- [ ] Links open GitHub in new tab
- [ ] Responsive grid on mobile/tablet/desktop

## Success Criteria (from ROADMAP.md)

1. ✓ Repo cards show name, description, stars, language, author
2. ✓ Each card links to GitHub repository
3. ✓ Loading states displayed while fetching
4. ✓ Error states handled gracefully
