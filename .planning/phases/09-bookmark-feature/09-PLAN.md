# Phase 9: Bookmark Feature — Execution Plan

**Generated:** 2026-03-21
**Goal:** Allow users to save repositories locally

## Context Summary

Phase 9 adds bookmark feature using localStorage. Pure frontend — no backend changes.

---

## Implementation Steps

### Step 1: Install Zustand

**Commands:**
```bash
npm install zustand
```
**Verification:** Package installed

---

### Step 2: Create bookmark store

**Files:** `frontend/src/store/bookmarks.ts`
**Details:**
- Zustand store with bookmarked repo IDs
- Toggle, add, remove actions
- localStorage persistence
- isBookmarked(id) selector
**Verification:** Store compiles

---

### Step 3: Create BookmarkButton component

**Files:** `frontend/src/components/BookmarkButton.tsx`
**Details:**
- Heart icon (filled/outline)
- Toggle on click
- Stop propagation (don't open repo link)
**Verification:** Button renders and toggles

---

### Step 4: Add BookmarkButton to RepoCard

**Files:** `frontend/src/components/RepoCard.tsx`
**Details:**
- Add BookmarkButton in header
- Pass repo ID
**Verification:** Button appears on cards

---

### Step 5: Create BookmarksPage

**Files:** `frontend/src/pages/BookmarksPage.tsx`
**Details:**
- Show only bookmarked repos
- Empty state if no bookmarks
- Uses useTrending hook + filter by bookmarked IDs
**Verification:** Page shows bookmarked repos

---

### Step 6: Add Bookmarks route

**Files:** `frontend/src/App.tsx`
**Details:**
- Add /bookmarks route
- Add nav link in Layout
**Verification:** Route works

---

### Step 7: Update Layout with nav

**Files:** `frontend/src/components/layout/Layout.tsx`
**Details:**
- Add navigation links: Trending, Bookmarks
- Use shadcn navigation or simple links
**Verification:** Nav renders

---

## Verification Checklist

- [ ] `npm run build` compiles
- [ ] Bookmark button on repo cards
- [ ] Toggle bookmark works
- [ ] Bookmarks persist in localStorage
- [ ] /bookmarks page shows bookmarked repos
- [ ] Empty state when no bookmarks
- [ ] Nav links work

## Success Criteria (from ROADMAP.md)

1. ✓ Bookmark button on each repo card
2. ✓ Bookmarks stored in browser localStorage
3. ✓ Bookmarked repos viewable in separate list
4. ✓ Bookmark state persists across page refreshes
