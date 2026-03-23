# Phase 7: Filtering & Sorting - Context

**Gathered:** 2026-03-21
**Status:** Ready for planning

<domain>
## Phase Boundary

Add language filter dropdown and sort toggle to the trending page. Uses API from Phase 4 (supports language and sort params), frontend from Phase 6 (RepoGrid, PeriodSelector).

</domain>

<decisions>
## Implementation Decisions

### Language Filter
- **D-01:** Dropdown select populated from available languages in data
- **D-02:** "All Languages" option as default
- **D-03:** Language list extracted from repos returned by API

### Sort Toggle
- **D-04:** Toggle between "Trending" (star_velocity) and "Most Stars" (stars)
- **D-05:** shadcn Select or ToggleGroup component

### URL State
- **D-06:** URL search params for period, language, sort
- **D-07:** Shareable URLs (copy link preserves filters)
- **D-08:** useSearchParams hook from React Router

### API Integration
- **D-09:** Pass language and sort params to existing useTrending hook
- **D-10:** API already supports these params

</decisions>
