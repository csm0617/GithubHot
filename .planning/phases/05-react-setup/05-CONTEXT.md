# Phase 5: React Frontend Setup - Context

**Gathered:** 2026-03-21
**Status:** Ready for planning

<domain>
## Phase Boundary

Initialize React project with Vite and shadcn/ui. This phase creates the frontend foundation that Phase 6+ will build UI features on. Uses the REST API from Phase 4.

</domain>

<decisions>
## Implementation Decisions

### Framework
- **D-01:** Vite + React 19 + TypeScript
- **D-02:** Separate `frontend/` directory (monorepo-style)

### UI Library
- **D-03:** shadcn/ui (Radix UI + Tailwind CSS v4)
- **D-04:** Copy-paste model — components live in `src/components/ui/`

### State Management
- **D-05:** TanStack Query for server state (API calls)
- **D-06:** Zustand for client state (filters, preferences)

### Routing
- **D-07:** React Router v7

### API Client
- **D-08:** Fetch wrapper in `src/api/client.ts`
- **D-09:** Type-safe API responses matching Go backend

</decisions>

<canonical_refs>
## Canonical References

- `.planning/research/STACK.md` — Frontend stack recommendations
- Backend API: GET /api/v1/trending, GET /api/v1/repos/:owner/:name

</canonical_refs>
