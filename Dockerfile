FROM node:26-slim as base

FROM ghcr.io/pnpm/pnpm:12
WORKDIR /app
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY frontend/package.json frontend
RUN pnpm install --frozen-lockfile
COPY . .
CMD ["pnpm", "start"]
