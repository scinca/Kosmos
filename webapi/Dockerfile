FROM node:26.14.0-slim AS base
WORKDIR /app

ENV PNPM_HOME=/pnpm
ENV PATH="$PNPM_HOME/bin:$PATH"
ENV SHELL=/bin/bash

RUN npx --yes get-pnpm 12

FROM base AS deps
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml .npmrc ./
RUN pnpm install --frozen-lockfile

FROM deps AS build
COPY . .
RUN pnpm build

FROM node:26.14.0-slim AS runner
WORKDIR /app
ENV NODE_ENV=production
ENV HOST=0.0.0.0
ENV PORT=3000

COPY --from=build --chown=node:node /app/.output ./.output

USER node
EXPOSE 3000
CMD ["node", ".output/server/index.mjs"]
