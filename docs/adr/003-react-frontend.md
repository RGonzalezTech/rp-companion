# ADR-003: React + TypeScript Frontend

**Date:** 2025-12-05
**Status:** Accepted

## Context

RP Companion needs a desktop UI with character management forms, translation input, quick-phrase buttons, history list, and a settings panel. The Wails v3 bridge auto-generates TypeScript bindings from Go structs, giving us end-to-end type safety across the frontend-backend boundary.

Alternatives considered: Svelte, Vue, vanilla TypeScript.

## Decision

**Use React 18 with TypeScript as the frontend framework.**

### Why React?
- Wails v3's `react` template is first-class — it ships with Vite, TypeScript, and hot-module replacement out of the box
- Generated TypeScript bindings (`wails3 generate bindings -ts`) produce types that are native to React's prop/state patterns
- Vitest + React Testing Library give us component-level TDD with a mature ecosystem
- The Wails v3 community documentation and examples are React-heavy, reducing onboarding friction

### Why not Svelte?
Svelte is a Wails v3 supported template, but the community patterns and plugin ecosystem are smaller. React's useEffect/useState patterns map cleanly to the Wails bridge's Promise-based API (call Go → await → set state). Svelte's reactive stores would require an adapter layer.

### Why not Vue?
Vue is also supported, but the same ecosystem argument applies. React has the largest TypeScript community, most testing tooling, and the most Go+React Wails examples.

### Why not vanilla TypeScript?
Vanilla would avoid framework overhead but would require hand-rolling state management, DOM diffing, and component composition — all of which React provides. The bundle size difference (~40KB gzipped for React) is negligible for a desktop app where the WebView2 runtime is already 120MB.

## Consequences

- **Positive:** Generated TypeScript bindings → full type safety from Go structs to React props
- **Positive:** Vitest + React Testing Library → TDD workflow with fast feedback
- **Positive:** Large ecosystem of components, hooks, and patterns
- **Positive:** Wails v3 default template — minimal config, works immediately
- **Negative:** React bundle adds ~40KB gzipped — negligible in a desktop app
- **Negative:** React's hook rules and re-render model have a learning curve, but this is a small app with straightforward state
