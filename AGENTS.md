# AGENTS.md

## Project Overview

Kosmos is a monorepo containing both a frontend, a backend and an device agent.

## Repository structure

- `agent/` – Go application that runs on an end device
- `frontend/` – React frontend.
- `api/` – Backend application (NestJS).
- `pnpm-workspace.yaml` – pnpm workspace configuration.
- `.agents/skills/` – Shared agent skills.

## General Instructions

- Understand the existing architecture before making changes.
- Follow existing project conventions and patterns.
- Prefer simple, maintainable solutions.
- Avoid unnecessary dependencies.
- Do not introduce abstractions without a clear benefit.
- Do not modify unrelated files.
- Preserve existing functionality unless explicitly asked otherwise.
- Prefer editing existing components over creating duplicates.
- Use TypeScript types properly. Avoid any unless genuinely necessary.

## Dependencies

- Use pnpm for package management in the frontend and backend. Use `go` for the `agent/`.
- Avoid adding dependencies unless necessary.
- Do not update dependencies without an explicit request.
- Do not install anything without explicit approval.

## Security

- Never expose environment variables, API keys, tokens or credentials.
- Do not modify files outside the repository unless explicitly requested.
- Do not execute destructive commands without explaining their consequences and obtaining approval.
- Do not disable security mechanisms or sandbox restrictions.

## Git Workflow

- Do not commit changes unless explicitly requested.
- Do not push changes unless explicitly requested.
- Do not modify or delete existing branches.
- Keep changes focused on the requested task.

## Before Finishing a Task

- Summarize the changes.
- List modified files.
- Run relevant tests, linting and type checks when possible.
- Report any checks that failed or could not be executed.
