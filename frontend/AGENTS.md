# Frontend

This directory contains the Kosmos web app, built with React, TypeScript, Vite, Mantine, and TanStack Router.

## Conventions

- Use function components and typed props; avoid `any` unless there is a specific, documented reason.
- Use Mantine components and the existing theme for UI. Reuse shared components in `src/components/` when they fit.
- Follow TanStack Router's file-based route conventions. Do not hand-edit `src/routeTree.gen.ts`; update route files and let the router plugin regenerate it.
- Keep route-specific UI near its route and shared UI in `src/components/` or `src/layouts/`, following existing structure.
- Keep API and form data typed, and provide clear loading, empty, and error states when relevant.
- Add or update tests only when the project has an established test setup for the behavior being changed.

## Commands

- Run `pnpm --filter @kosmos/frontend typecheck` for TypeScript checks.
- Run `pnpm --filter @kosmos/frontend build` to check the production build.
