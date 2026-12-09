# Backend

This directory contains the Kosmos HTTP API, built with AdonisJS, TypeScript, VineJS, and Lucid.

## Conventions

- Follow AdonisJS application structure and the existing controller, service, model, validator, middleware, and route patterns.
- Validate request input with VineJS validators. Keep validation separate from business logic.
- Put reusable domain operations in services; keep controllers focused on HTTP concerns and responses.
- Use Lucid models and migrations for database access and schema changes. Keep migrations additive and consistent with existing schema conventions.
- Use the configured `#...` import aliases and generated controller/route types where the project already does so.
- Preserve authentication and enrollment boundaries. Never log passwords, tokens, private keys, or enrollment secrets.
- Add or update tests for behavior changes using the existing Japa setup.

## Commands

- Run `pnpm --filter @kosmos/backend typecheck` for TypeScript checks.
- Run `pnpm --filter @kosmos/backend test` for backend tests.
