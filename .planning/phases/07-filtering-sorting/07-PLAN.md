# Phase 7: Filtering & Sorting — Execution Plan

**Generated:** 2026-03-21
**Goal:** Add language filter and sort toggle to trending page

## Context Summary

Phase 7 adds filtering and sorting UI to the trending page. API already supports language and sort params.

---

## Implementation Steps

### Step 1: Create LanguageFilter component

**Files:** `frontend/src/components/LanguageFilter.tsx`
**Details:**
- shadcn Select dropdown
- Options: "All Languages" + unique languages from data
- onChange callback
**Verification:** Component renders, options populate

---

### Step 2: Create SortToggle component

**Files:** `frontend/src/components/SortToggle.tsx`
**Details:**
- Toggle between "Trending" and "Most Stars"
- shadcn ToggleGroup or Select
**Verification:** Toggle switches sort

---

### Step 3: Add shadcn Select component

**Commands:**
```bash
npx shadcn@latest add select -y
```
**Verification:** Component installed

---

### Step 4: Update HomePage with URL state

**Files:** `frontend/src/pages/HomePage.tsx`
**Details:**
- useSearchParams for period, language, sort
- Wire LanguageFilter + SortToggle
- Extract unique languages from API data
- Update URL on filter/sort change
**Verification:** Filters work, URL updates

---

## Verification Checklist

- [ ] `npm run build` compiles
- [ ] Language dropdown shows available languages
- [ ] Language filter updates grid
- [ ] Sort toggle switches between trending/stars
- [ ] URL params reflect filter/sort state
- [ ] Shareable URL preserves filters

## Success Criteria (from ROADMAP.md)

1. ✓ Language dropdown filters repos by selected language
2. ✓ Sort toggle switches between star count orders
3. ✓ Filter/sort state reflected in URL params (shareable)
4. ✓ Filter options populated from available languages
