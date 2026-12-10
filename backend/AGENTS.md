# Backend

This directory contains the Kosmos HTTP API, built with AdonisJS, TypeScript, VineJS, and Drizzle ORM. Lucid remains temporarily available for integrations that still depend on Adonis auth and sessions.

## Conventions

- Follow AdonisJS application structure and the existing controller, service, model, validator, middleware, and route patterns.
- Validate request input with VineJS validators. Keep validation separate from business logic.
- Put reusable domain operations in services; keep controllers focused on HTTP concerns and responses.
- Define application tables in `database/drizzle_schema.ts`, query through `database/drizzle_client.ts`, and manage schema changes with Drizzle Kit migrations in `database/drizzle/`.
- Follow AdonisJS service-provider conventions for database lifecycle setup and shutdown.
- Use the configured `#...` import aliases and generated controller/route types where the project already does so.
- Preserve authentication and enrollment boundaries. Never log passwords, tokens, private keys, or enrollment secrets.
- Add or update tests for behavior changes using the existing Japa setup.

## Commands

- Run `pnpm --filter @kosmos/backend typecheck` for TypeScript checks.
- Run `pnpm --filter @kosmos/backend test` for backend tests.
