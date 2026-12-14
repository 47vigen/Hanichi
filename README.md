# هنی‌چیشی (Hanichishi)

> «هنی‌چیشی» به اراکی یعنی «هنوز چی؟»: هنوز چی می‌خوای یاد بگیری؟

یک همراه یادگیری شخصی با AI. پلن کامل محصول و معماری: [docs/PLAN.md](docs/PLAN.md)

## استک

| | |
|---|---|
| قرارداد API | `api/openapi.yaml`، منبع حقیقت |
| بک‌اند | Go، chi، oapi-codegen (strict server)، pgx، sqlc، goose |
| فرانت | React، Vite، TypeScript، TanStack Router، TanStack Query، Tailwind v4، react-aria |
| کلاینت API | orval: hookهای TanStack Query، zod و mockهای MSW در `frontend/app/modules/API/Proxy` |
| دیتابیس | Postgres 17 + pgvector |
| اجرا | Docker compose + nginx (self-hosted) |

## شروع

پیش‌نیازها: Go، Node 22 + pnpm، Docker، gitleaks.

```sh
make setup        # وابستگی‌ها + git hook (gitleaks) + ساخت .env از .env.example
make fonts        # (اختیاری) کپی فونت پلاک از PELAK_FONT_DIR — فونت هرگز commit نمی‌شود
make dev          # Postgres در Docker + بک‌اند :8080 + فرانت http://localhost:5173
```

Swagger UI: http://localhost:5173/api/docs

## روال تغییر API

1. `api/openapi.yaml` را تغییر بده.
2. `make gen`: کد سرور Go، لایه‌ی دیتابیس (sqlc) و کلاینت فرانت (orval) بازتولید می‌شوند.
3. handler جدید را در `backend/internal/modules/<module>` پیاده کن؛ تا پیاده نشود، کامپایل نمی‌شود.
4. در فرانت از hookهای `@API/Proxy/endpoints/...` استفاده کن. `fetch` دستی نداریم.

کد generate‌شده commit می‌شود و CI چک می‌کند که با spec یکی باشد.

## ساختار

```
api/openapi.yaml
backend/
  cmd/server/
  internal/{api,config,db,server,modules/<module>}
frontend/
  app/{routes.ts,root.tsx,components/{ui,core,widget},hooks,utils,libs,constants,modules/<Module>}
deploy/{docker-compose.yml,docker-compose.dev.yml,nginx.conf}
```

## امنیت

ریپو public است. `.env`، کلیدها، فایل‌های آپلودی و فونت‌های پلاک commit نمی‌شوند. hook موقع commit و CI هر دو gitleaks اجرا می‌کنند.

## Self-host

```sh
cp .env.example .env   # POSTGRES_PASSWORD و PELAK_FONT_DIR را تنظیم کن
make up                # http://<server>:${WEB_PORT}
```
