# Hanichishi (هنی‌چیشی)

> "Hanichishi" (هنی‌چیشی) means "what else?" in the Araki dialect: what else do you want to learn?

A personal learning companion with AI. Full product and architecture plan: [docs/PLAN.md](docs/PLAN.md)

## Stack

| | |
|---|---|
| API contract | `api/openapi.yaml`, source of truth |
| Back-end | Go, chi, oapi-codegen (strict server), pgx, sqlc, goose |
| Front-end | React, Vite, TypeScript, TanStack Router, TanStack Query, Tailwind v4, react-aria |
| API client | orval: TanStack Query hooks, zod, and MSW mocks in `frontend/app/modules/API/Proxy` |
| Database | Postgres 17 + pgvector |
| Runtime | Docker Compose + nginx (self-hosted) |

## Getting Started

Prerequisites: Go, Node 22 + pnpm, Docker, gitleaks.

```sh
make setup        # dependencies + git hook (gitleaks) + create .env from .env.example
make fonts        # (optional) copy the Pelak font from PELAK_FONT_DIR — the font is never committed
make dev          # Postgres in Docker + back-end :8080 + front-end http://localhost:5173
```

Swagger UI: http://localhost:5173/api/docs

## API Change Workflow

1. Edit `api/openapi.yaml`.
2. `make gen`: the Go server code, the database layer (sqlc), and the front-end client (orval) are regenerated.
3. Implement the new handler in `backend/internal/modules/<module>`; until it is implemented, it does not compile.
4. In the front-end, use the hooks from `@API/Proxy/endpoints/...`. No manual `fetch`.

Generated code is committed, and CI checks that it matches the spec.

## Structure

```
api/openapi.yaml
backend/
  cmd/server/
  internal/{api,config,db,server,modules/<module>}
frontend/
  app/{routes.ts,root.tsx,components/{ui,core,widget},hooks,utils,libs,constants,modules/<Module>}
deploy/{docker-compose.yml,docker-compose.dev.yml,nginx.conf}
```

## Security

The repo is public. `.env`, keys, uploaded files, and Pelak fonts are not committed. Both the commit-time hook and CI run gitleaks.

## Self-host

```sh
cp .env.example .env   # set POSTGRES_PASSWORD and PELAK_FONT_DIR
make up                # http://<server>:${WEB_PORT}
```
