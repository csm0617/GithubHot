# Phase 8: Star Velocity Display - Context

**Gathered:** 2026-03-21
**Status:** Ready for planning

<domain>
## Phase Boundary

Enhance star velocity display on repo cards. Phase 6 already has a basic velocity badge. Phase 8 adds more prominent velocity display, sorting by velocity, and visual distinction for high-velocity repos.

</domain>

<decisions>
## Implementation Decisions

### Velocity Display
- **D-01:** Show velocity prominently (large number + arrow)
- **D-02:** Different colors: green (positive), red (negative), gray (zero)
- **D-03:** Tooltip showing "stars gained this {period}"

### Visual Distinction
- **D-04:** "Trending" badge for repos with velocity > threshold
- **D-05:** Background highlight for top velocity repos
- **D-06:** Sort by velocity as default (already done)

### Backend
- **D-07:** Velocity already calculated in Phase 3
- **D-08:** API already returns star_velocity field

</decisions>
