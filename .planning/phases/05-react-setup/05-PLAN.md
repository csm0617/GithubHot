# Phase 5: React Frontend Setup — Execution Plan

**Generated:** 2026-03-21
**Goal:** Initialize React project with Vite and shadcn/ui

## Context Summary

Phase 5 creates the frontend foundation. Key decisions:
- D-01: Vite + React 19 + TypeScript
- D-03: shadcn/ui (Radix + Tailwind)
- D-05: TanStack Query for API calls
- D-07: React Router v7

---

## Implementation Steps

### Step 1: Create Vite + React project

**Files:** `frontend/` directory
**Commands:**
```bash
npm create vite@latest frontend -- --template react-ts
cd frontend && npm install
```
**Verification:** `npm run dev` starts dev server

---

### Step 2: Install Tailwind CSS v4

**Commands:**
```bash
npm install tailwindcss @tailwindcss/vite
```
**Files:** `vite.config.ts` — add Tailwind plugin
**Verification:** Tailwind classes work

---

### Step 3: Initialize shadcn/ui

**Commands:**
```bash
npx shadcn@latest init
```
**Files:** `components.json`, `src/components/ui/`
**Verification:** shadcn components available

---

### Step 4: Install TanStack Query

**Commands:**
```bash
npm install @tanstack/react-query
```
**Files:** `src/main.tsx` — add QueryClientProvider
**Verification:** QueryClient configured

---

### Step 5: Install React Router

**Commands:**
```bash
npm install react-router-dom
```
**Files:** `src/App.tsx` — add BrowserRouter + Routes
**Verification:** Routing works

---

### Step 6: Create API client

**Files:** `src/api/client.ts`
**Details:**
- Base URL: `http://localhost:8080/api/v1`
- Typed fetch wrapper
- Error handling
**Verification:** Client compiles

---

### Step 7: Create API hooks

**Files:** `src/hooks/useTrending.ts`
**Details:**
- `useTrending(period, language, sort)` — TanStack Query hook
- `useRepo(owner, name)` — single repo hook
**Verification:** Hooks compile

---

### Step 8: Create type definitions

**Files:** `src/types/api.ts`
**Details:**
- `Repository` type matching Go backend
- `TrendingResponse` type with meta
**Verification:** Types match backend JSON

---

### Step 9: Create basic layout

**Files:** `src/components/layout/`
**Details:**
- Header with title
- Main content area
- Responsive container
**Verification:** Layout renders

---

### Step 10: Configure proxy for dev

**Files:** `vite.config.ts`
**Details:**
- Proxy `/api` to `http://localhost:8080`
**Verification:** API calls work in dev

---

## Verification Checklist

- [ ] `npm run dev` starts frontend on port 5173
- [ ] `npm run build` compiles without errors
- [ ] shadcn/ui components available
- [ ] TanStack Query configured
- [ ] React Router working
- [ ] API client connects to backend
- [ ] Basic layout renders

## Success Criteria (from ROADMAP.md)

1. ✓ Vite + React + TypeScript project created
2. ✓ shadcn/ui installed and configured
3. ✓ TanStack Query configured for data fetching
4. ✓ Basic layout and routing working
