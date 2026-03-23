# Phase 8: Star Velocity Display — Execution Plan

**Generated:** 2026-03-21
**Goal:** Show star growth metrics for each repository

## Context Summary

Phase 8 enhances velocity display on repo cards. Velocity data already exists from Phase 3.

---

## Implementation Steps

### Step 1: Create VelocityBadge component

**Files:** `frontend/src/components/VelocityBadge.tsx`
**Details:**
- Large velocity number with arrow icon
- Color coding: green (positive), red (negative), gray (zero)
- Period suffix: "stars/{period}"
**Verification:** Component renders correctly

---

### Step 2: Update RepoCard with enhanced velocity

**Files:** `frontend/src/components/RepoCard.tsx`
**Details:**
- Replace simple badge with VelocityBadge
- Add "Trending" badge for high-velocity repos
- Add subtle background for top repos
**Verification:** Cards show enhanced velocity

---

### Step 3: Add Trending badge to shadcn Badge variants

**Files:** `frontend/src/components/ui/badge.tsx`
**Details:**
- Add "trending" variant with orange/yellow color
**Verification:** Badge variant available

---

## Verification Checklist

- [ ] `npm run build` compiles
- [ ] Velocity displayed prominently on cards
- [ ] Color coding works (green/red/gray)
- [ ] "Trending" badge shows for high-velocity repos
- [ ] Sorting by velocity works (default)

## Success Criteria (from ROADMAP.md)

1. ✓ Each repo card shows stars gained today/this week
2. ✓ Velocity indicator highlights trending repos
3. ✓ Velocity data calculated from backend
4. ✓ Visual indicator distinguishes high-velocity repos
