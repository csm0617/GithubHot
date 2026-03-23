# Phase 6: Trending Display Page - Context

**Gathered:** 2026-03-21
**Status:** Ready for planning

<domain>
## Phase Boundary

Display trending repositories in a polished card layout. Uses API from Phase 4, frontend from Phase 5. Visual phase — use visual-engineering category.

</domain>

<decisions>
## Implementation Decisions

### Layout
- **D-01:** Grid layout (responsive: 1/2/3 columns)
- **D-02:** Card component per repo (shadcn Card)
- **D-03:** Header with title, period selector, sort selector

### Repo Card
- **D-04:** Show: owner/name, description, stars, forks, language, star_velocity
- **D-05:** Click opens GitHub URL in new tab
- **D-06:** Language color badge (GitHub colors)
- **D-07:** Velocity indicator (green badge for positive)

### States
- **D-08:** Loading skeleton cards
- **D-09:** Empty state with message
- **D-10:** Error state with retry button

</decisions>
