FROM node:26-slim AS base
COPY --from=ghcr.io/pnpm/pnpm:12 /opt/pnpm /opt/pnpm
RUN for bin in pnpm pn pnpx pnx; do ln -s "/opt/pnpm/$bin" "/usr/local/bin/$bin"; done
WORKDIR /app

FROM base AS build
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY api/package.json api/
COPY frontend/package.json frontend/
RUN --mount=type=cache,id=pnpm,target=/var/cache/pnpm \
    pnpm install --frozen-lockfile --store-dir /var/cache/pnpm

COPY api api
COPY frontend frontend
RUN pnpm --filter @kosmos/frontend build && pnpm --filter @kosmos/api build
RUN pnpm --filter @kosmos/api deploy --prod /prod/api

FROM node:26-slim
ENV NODE_ENV=production FRONTEND_DIST=/app/public
WORKDIR /app
COPY --from=build /prod/api ./
COPY --from=build /app/api/dist ./dist
COPY --from=build /app/frontend/dist ./public
CMD ["node", "dist/main.js"]

FROM gcr.io/distroless/nodejs26-debian13:nonroot
ENV NODE_ENV=production FRONTEND_DIST=/app/public
WORKDIR /app
COPY --from=build /prod/api ./
COPY --from=build /app/api/dist ./dist
COPY --from=build /app/frontend/dist ./public
CMD ["dist/src/main.js"]
