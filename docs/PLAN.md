# Hanichi (هنی‌چی) — Product and Technical Plan

> "Hanichi" (هنی‌چی) means "what else?" in the Araki dialect — roughly: "What else do you want me to teach you?"
> A personal learning companion: languages, code, R&D on packages, back-end/front-end, or reading books and texts.

Version: Draft 1 — 24 Azar 1405 (2026-12-14)

---

## 1. Design Principles

1. **Learning only.** Every page has one main job. We have no cluttered menus, pointless notifications, or loud gamification.
2. **AI is a coach, not a chatbot.** AI always collects context in the background and improves the plan for this specific user; the user does not need to write prompts for it.
3. **Every learning goal is a "project"** that the user continues every day.
4. **Each user's data is completely private** (row-level isolation, encrypted API keys).
5. **Persian, RTL interface; content in any language.** English text/code inside a Persian page is displayed correctly (bidi per-block).

---

## 2. User Journey

```
Sign-in / sign-up
   → Onboarding (6–8 learning-personality questions)
   → «چی می‌خوای یاد بگیری؟» ("What do you want to learn?") (link / topic / PDF / text)
   → Strong AI: short interview + level assessment
   → Learning map (prerequisites, things you already know, the order)
   → Project is created + daily plan
   → Every day: «امروز» ("Today") → read / practice / flashcards / daily quiz
   → After each session, AI updates the user model and adjusts the plan
```

### 2.1 Onboarding and Learning Personality (Onboarding)

Questions one at a time, full-screen, with a progress bar at the top of the page (pattern from Babbel and Codecademy, see below):

| Question | Why it is needed |
|---|---|
| How much do you study? (little / medium / a lot) | Length of each session and amount of text |
| At what time do you usually learn? (morning / noon / night / variable) | Reminder time and daily quiz |
| How much time do you have per day? (15, 30, 60, 90+ minutes) | Plan capacity |
| How serious are you? (curiosity / career goal / specific deadline) | Strictness of the plan and repetition |
| Structured or free-form? | Precise daily plan or a suggested list |
| Preferred method: reading, seeing examples, hands-on practice, Q&A | Mix of teaching methods |
| Things you already know (free tags: e.g. React, Turbo, English B1) | Comparison with familiar concepts |

Answers are stored in `learner_profile`, and AI later corrects it based on the user's actual behaviour (e.g. they said night, but always read in the morning).

### 2.2 Learning Goal Input

A simple box, similar to a search box:

- **Link** (e.g. `https://tanstack.com/query/latest`) → crawl the documentation, convert to clean text, chunk and embed.
- **Free topic** («می‌خوام TanStack Query یاد بگیرم» ("I want to learn TanStack Query"), «انگلیسی» ("English"), «بک‌اند» ("back-end")) → AI suggests resources and adds them with the user's approval.
- **PDF / book / text** → extract text, split into chapters, read in the Reader.
- **Practice link** (e.g. a LeetCode problems page) → AI understands the topic and pattern of the problems and creates **its own exercises** in the same style. We do not copy content from websites; if the user wants, they paste the text of a problem themselves.

### 2.3 Level Assessment and Learning Map

- Strong AI asks 3 to 10 adaptive questions (harder if answered correctly, easier if answered incorrectly).
- Output: the project's **concept graph**, with three states: «بلدی» ("you know it") / «نیمه» ("partially") / «بلد نیستی» ("you don't know it").
- **Overview**: "What is the prerequisite for this, what comes after it, what can you learn now?"
- **Bridge from familiar things**: «Turbo بلدی؟ Nx همان ایده‌ی task graph و cache است، فرقش اینجاست…» ("You know Turbo? Nx is the same task graph and cache idea; the difference is here…") — a concept-by-concept comparison table.

### 2.4 Plan and «امروز» ("Today")

- The plan is built based on personality + importance of the goal + daily available time.
- **«امروز» ("Today")** page: only today's tasks (e.g. «۲۰ دقیقه بخوان: useQuery» ("read for 20 minutes: useQuery"), «۱۰ فلش‌کارت مرور» ("review 10 flashcards"), «آزمون ۵ سؤالی» ("a 5-question quiz")).
- **Progress**: «قدم ۷ از ۲۴ — ۱۷ قدم مانده» ("Step 7 of 24 — 17 steps left"), study hours for each day, and a **monthly/yearly heatmap similar to GitHub** with colour intensity based on study hours.

---

## 3. Features

### 3.1 Reader (Reading)

- Reading settings: font (Pelak, and Latin fonts such as Inter / Literata for English text), size, line spacing, column width, text and background colour.
- Built-in themes: «روشن» ("light"), «کاغذی (sepia)» ("paper (sepia)"), «شب» ("night"), «کنتراست بالا» ("high contrast"), «سبز چشم‌نواز» ("easy-on-the-eyes green"). Plus a custom theme.
- When text is selected with the mouse, a small toolbar appears:
  - Highlight (multiple colours)
  - Note (on a word, a sentence, or the whole section)
  - «خوب یاد نگرفتم» ("I didn't learn this well") → asked more often in daily quizzes
  - «بعداً دوباره بخوان» ("Read again later") → added to the "Today" queue on following days
  - «بپرس» ("Ask") → ask the agent about this passage, with the same document as context
  - «فلش‌کارت بساز» ("Create a flashcard")
  - «ترجمه/ساده کن» ("Translate / simplify")
  - Edit text (the user's personal version of the document; the original is preserved)
- Side notes panel (pattern from Matter, see below).
- Highlight anchors use the W3C text-quote/position selector, so they stay in place even after minor changes to the text.

### 3.2 Teaching Methods

| Method | Description |
|---|---|
| Flashcards | Scheduling with the **FSRS** algorithm (`go-fsrs` server-side). Created from highlights/notes/new words. |
| Tick (checklist) | Project steps and daily tasks |
| Cloze (fill in the blank) | For language and definitions |
| Daily quiz | AI decides the number of questions; items marked "didn't learn well" carry more weight |
| Essay question | Correction with strong AI and feedback |
| Coding | Monaco editor, running JS/TS in a Web Worker sandbox, other languages with the Piston container (self-host); AI reviews the code |
| Example from the internet | AI finds a real example for each concept (web search) or creates one itself |
| Feynman | «این را به زبان ساده برایم توضیح بده» ("Explain this to me in simple language") and AI finds the gaps |

### 3.3 Learner Model — The AI Learning Loop

- After each session, a background job summarises the events: reading time, mistakes, highlights, questions asked, speed.
- A `learner_memory` document is kept for each user (strengths, weaknesses, preferences, real study hours) and injected into all prompts.
- Once a week, strong AI reviews the plan and suggests changes (the user approves).

---

## 4. Three AI Model Tiers

The user enters their own provider, model, and API key for each tier (Anthropic, OpenAI, Google, OpenRouter, or any OpenAI-compatible endpoint). Defaults:

| Tier | Default | Tasks |
|---|---|---|
| **«قوی» ("Strong")** | `claude-opus-5-5` | Starting interview, level assessment, building the map and plan, essay correction and code review, weekly review of the learner model |
| **«متوسط» ("Medium")** | `claude-sonnet-5-5` | Explanations, "Ask" in the Reader, generating quiz questions, concept comparison, finding examples |
| **«ضعیف» ("Weak")** | `claude-haiku-5-5` | Creating flashcards from highlights, translating short passages, titling, categorising, session summary |

- A single `Provider` interface in Go (`backend/internal/ai`) with implementations on the official SDKs (`anthropic-sdk-go`, `openai-go`, which also covers OpenAI-compatible endpoints such as OpenRouter, `google.golang.org/genai`).
- Keys are encrypted with AES-256-GCM (envelope encryption) and are never returned to the client.
- **Free start with a server default key:** the user can start without a key. The server has a default key for each tier (from env) with a **daily quota per user** (tokens and number of requests, in the `ai_usage` table) and rate limiting. When the quota runs out, the user is prompted to add their own key. The user's key always takes priority over the default key.
- Every call is made with a `tier`, not a model name: `ai.Run(ctx, ai.Strong, tasks.Diagnostic, input)`.
- Outputs are structured (a Go struct → JSON Schema with `invopop/jsonschema`), not free text.

---

## 5. Technical Architecture

Only the **folder layout** of the front-end is taken from `hamrahtel-app-frontend`; the stack is separate. Everything runs self-hosted with Docker.

```
           ┌──────────── api/openapi.yaml (contract, source of truth) ────────────┐
           │                                                                 │
     oapi-codegen                                                          orval
           ▼                                                                 ▼
  backend/ (Go) ── Postgres + pgvector ── worker (river)        frontend/ (React + Vite)
           ▲                                                                 │
           └────────────── nginx: /api → backend, / → SPA ◄────────────────┘
```

### 5.1 API Contract (spec-first)

- `api/openapi.yaml` (OpenAPI 3.0) is **written first**, then both sides generate code from it:
  - **Go**: `oapi-codegen` with a strict server → interfaces that handlers implement; if an endpoint or type is missing, it does not compile.
  - **Front-end**: `orval` with `client: 'react-query'` → TanStack Query hooks + types + zod schema + **MSW mocks** in `frontend/app/modules/API/Proxy/` (the same place as in the reference project).
- Swagger UI is served at `/api/docs`.
- `make gen` runs both generators; CI checks that the generated code matches the spec.
- Benefit for multi-model work: Opus writes the contract; back-end and front-end work **in parallel**, and the front-end proceeds on the MSW mocks until the back-end is ready.

### 5.2 Back-end (Go)

| Layer | Choice |
|---|---|
| HTTP | `chi` + strict handlers from `oapi-codegen` |
| Database | Postgres 17 + **pgvector**, `pgx` driver, type-safe queries with **sqlc**, migrations with `goose` |
| Job queue | **river** (queue on Postgres itself) in a separate `cmd/worker` binary |
| Auth | Session cookie (HttpOnly, in Postgres), password hashing with argon2id, Google and GitHub OAuth with `x/oauth2` |
| AI | `Provider` interface over the official Anthropic / OpenAI / Google SDKs (section 4) |
| Ingestion | `go-shiori/go-readability` for links + a domain-limited crawler; `pdftotext` (poppler) inside the image for PDFs |
| Spaced repetition | `open-spaced-repetition/go-fsrs` |
| Code execution | Piston container for non-JS languages |
| Logging and config | `log/slog` + env |

```
backend/
  cmd/
    server/main.go
    worker/main.go
  internal/
    api/                 # oapi-codegen generated code (don't touch)
    modules/             # same-named as the front-end modules
      auth/          handler.go service.go
      onboarding/
      projects/
      reader/        # documents, annotations
      practice/      # flashcards, quizzes, code
      progress/      # sessions, heatmap
      ask/
      settings/      # model tiers and keys
    ai/                  # tier router, providers, prompts, task schemas
    ingest/
    srs/
    crypto/
    db/
      migrations/
      queries/           # .sql files for sqlc
      sqlc/              # generated code
    jobs/                # river job definitions
  go.mod
  sqlc.yaml
  oapi-codegen.yaml
```

Rule: every query in `queries/` has a `user_id = $1` condition (plus Postgres RLS) so each user's data stays private.

### 5.3 Front-end (React + Vite + TypeScript + TanStack)

| Layer | Choice |
|---|---|
| Build | Vite + React 19 + TypeScript, SPA |
| Routing | **TanStack Router** with *virtual file routes*: an explicit `app/routes.ts` that points to each module's `Page.tsx`; the same feel as the reference project, plus search params and type-safe loaders |
| Server state | **TanStack Query** with orval hooks; `queryClient.ensureQueryData` in the router loaders |
| App state | Jotai (Reader settings, theme) |
| UI | Tailwind v4 + react-aria-components + `tailwind-variants` (`tv` + `cn`) + lucide |
| Forms | react-hook-form + zod (zod from orval) |
| Dates | date-fns + date-fns-jalali |
| Code editor | Monaco + Web Worker |
| Mock | MSW with orval mocks |
| Quality | oxlint + oxfmt (import sorting) + git hook with gitleaks |

```
frontend/
  app/
    main.tsx
    routes.ts                    # virtual route config (rootRoute/layout/route/index)
    app.css
    assets/svg/
    components/
      ui/        Button/ Card/ Dialog/ Drawer/ Chip/ Progress/ Stepper/ Tabs/ Toast/ ...
                 └─ Button/{Button.tsx, index.ts}
      core/      Providers/ ConditionalWrapper/ Lazy/ ProgressBar/
      widget/    AppBar/ Heatmap/ StreakBadge/ SelectionToolbar/ ModelTierBadge/
    hooks/       useToast.ts useActiveTime.ts useReaderPrefs.ts index.ts
    utils/       dateHelper.ts numberHelper.ts stringHelper.ts style.ts env.ts
    constants/
    libs/
      Authentication/            # session state, guard for protected routes
      Http/                      # shared orval mutator (fetch, typed errors)
    modules/
      API/
        Proxy/                   # orval output: endpoints/ types/ zod/ mocks/
      Layouts/      Layout.tsx  modules/{Protected,Page,Focus}/Layout.tsx
      Login/        Page.tsx Layout.tsx hooks/ modules/{Register}/
      Onboarding/   Page.tsx components/ constants.ts modules/{Personality,Goal,Diagnostic}/
      Home/         Page.tsx  ← «امروز» ("Today")
      Projects/     Page.tsx  modules/{Detail,Overview,Map,Plan}/
      Reader/       Page.tsx  components/{SelectionToolbar,NotesPanel,ReaderSettings}/ hooks/ utils/anchors.ts
      Practice/     modules/{Flashcards,DailyQuiz,Code,Cloze}/
      Progress/     Page.tsx  components/{Heatmap,StepCounter}/
      Ask/          components/AskDrawer/ hooks/useAsk.ts
      Settings/     Page.tsx  modules/{Models,Reading,Profile}/
      Error/
  public/webfont/                # Pelak (gitignore) + Vazirmatn fallback
  orval.config.ts
  vite.config.ts
  tsconfig.json                  # alias for each module: @Reader/* @Practice/* @API/* ...
  package.json
```

Front-end conventions (from the reference):

- Each module: `Page.tsx`, `Layout.tsx` if needed, `components/`, `hooks/` with `index.ts`, `utils/`, `constants.ts`, `types.ts`, and sub-pages in `modules/<Sub>/Page.tsx`.
- Each component in its own folder with an `index.ts` that does `export *`.
- No manual `fetch`; everything goes through orval hooks.

### 5.4 Repository Root and Docker

```
Hanichi/
  api/openapi.yaml
  backend/
  frontend/
  deploy/
    nginx.conf                   # /api → backend:8080, rest → SPA
    docker-compose.yml           # postgres(pgvector) backend worker web piston
    docker-compose.dev.yml       # Postgres only; back-end and front-end run on the host with `make dev`
  Makefile                       # gen, dev, migrate, test, lint
  docs/
```

- Front-end and back-end are behind one nginx and one domain, so CORS is not needed and simple cookies work.
- Images are multi-stage: Go → distroless (+ poppler for the worker), front-end → nginx:alpine.
- A volume for Postgres and uploaded files (PDFs).

### 5.5 Data Model (Summary)

```
users, sessions, accounts
learner_profiles      (onboarding answers, preferences)
learner_memory        (AI-maintained summary, versioned)
ai_settings           (user_id, tier, provider, model, enc_key)
ai_usage              (user_id, day, tier, tokens_in, tokens_out, requests)  → default-key quota
projects              (goal, status, importance)
sources               (project_id, kind: url|pdf|topic|text, meta)
documents, chunks     (text, embedding vector)
concepts, concept_edges, concept_mastery
plans, plan_steps     (day, tasks, done_at)
study_sessions        (start, end, active_seconds)  → heatmap
annotations           (doc_id, selector, kind: highlight|note|weak|reread|question|edit, color, body)
cards, card_reviews   (FSRS state)
quizzes, quiz_items, attempts
events                (raw learning events for the AI loop)
```

All tables have `user_id`, and all queries go through a repository layer that enforces `user_id` (plus Postgres RLS).

---

### 5.6 Security and GitHub

The repo is public, so **nothing sensitive goes on GitHub**:

- `.gitignore` from day one: `.env*` (except `.env.example`), `frontend/public/webfont/Pelak*`, font licence files, `uploads/`, database dumps, `*.pem`/`*.key`, `.claude/settings.local.json`.
- Only `.env.example` with empty values is committed.
- Secrets (the master encryption key, the default AI keys, the OAuth secrets, the Postgres password) only in `.env` on the server or in Docker secrets.
- **gitleaks** in the pre-commit hook (husky) and in CI, so that if a key is accidentally staged, the commit is rejected.
- User data and uploaded files only in server volumes.
- The Pelak font is added to the image/volume at deploy time from a private path on the server; in the dev environment it is also mounted from a folder outside the repo.

## 6. Visual Design

User references: IFTTT, Writer, Adobe Express (Mobbin links). Direction:

- Light, warm background (not pure white), bold dark text, **large dark pill buttons** (the IFTTT pattern), lots of whitespace.
- One warm accent colour for primary actions and the heatmap.
- Large headings in Pelak Bold/Black, body text in Pelak Regular.
- Rounded cards with a very subtle shadow.
- Reader completely uncluttered; tools appear only when text is selected.
- **Desktop-first, responsive.** From `lg` up: a fixed side navigation (sections + the learner's projects), content up to `max-w-7xl`, multi-column grids (project cards, tier cards, concept maps) and two-column pages (project: material + sources; reader: document list + text). Reading text stays ~70ch wide. Below `lg`: a top bar and single-column layouts.

References found on Mobbin:

- Question-by-question onboarding with a progress bar: [Babbel onboarding](https://mobbin.com/flows/332ff84d-d0f2-4669-bed6-7f1992729eb4), [Codecademy onboarding](https://mobbin.com/flows/9e0051c2-a775-4a37-adcd-a9649df80a60), [Preply lesson setup](https://mobbin.com/flows/65654ae5-4244-480c-8eff-b098e726dbe2) (question about hours per week and focus, with chips)
- Reader with highlighting and a notes panel: [Matter](https://mobbin.com/screens/0ace1526-12c5-4a54-b135-e7d525e8c363)
- Floating toolbar over selected text: [Superhuman Docs](https://mobbin.com/screens/e8c06974-1e47-4018-9f34-99f7f5ed0038), [Canva «Ask Canva»](https://mobbin.com/screens/7b5e3beb-9ff1-46ce-9741-0b17a4afd629)
- IFTTT button style and typography: [IFTTT applet](https://mobbin.com/screens/fed1816a-005c-4efc-b672-b9584fc044f5)

### Pelak Font — Licence Warning

Pelak is a commercial font (FontIran) and the `Hanichi` repo is **public**. Decision: **Pelak stays private and never goes on GitHub.**

- Font files are **not committed** (`frontend/public/webfont/Pelak*` is in `.gitignore`).
- At build time they are copied from a private path (env/secret or private storage).
- The 6-digit licence code is included in `FontLicense.txt` next to the fonts.
- Public fallback: Vazirmatn (OFL) for when the font is not available.
- We use the `PelakFA` version (Persian digits) for the UI and `Pelak` for mixed texts.

---

## 7. Phases

| Phase | Output | Testable when… |
|---|---|---|
| **M0 Foundation** ✅ (part one) | Docker Compose, Go + front-end skeleton, initial `openapi.yaml` and the `make gen` pipeline (oapi-codegen + orval), RTL + Pelak, design tokens and themes, Auth, DB, three-tier AI settings with an encrypted key | The user logs in, sets an API key, and «تست اتصال» ("connection test") turns green |
| **M1 Onboarding and goal** (M1a ✅: project, sources, ingestion, and a simple Reader; M1b ✅: level assessment with concept map, self-check, targeted questions and grading) | Onboarding, goal box (link/topic/PDF), ingestion, level assessment | A project is created from a TanStack Query link and the level assessment quiz runs |
| **M2 Map and plan** ✅ | Concept graph, prerequisite/follow-on overview, comparison with familiar concepts, daily plan, "Today" page | The Today page has real tasks |
| **M3 Reader** ✅ | Reading settings, highlighting, notes, weak/reread marking, "Ask", personal editing | A book PDF can be read and annotated |
| **M4 Practice** ✅ (M4a: FSRS flashcards, AI cards, daily quiz with cloze; M4b: code exercises run in the browser — JS/TS Web Worker, Python via self-hosted Pyodide — with AI review) | FSRS flashcards, daily quiz, cloze, code practice with execution and review | The daily quiz asks weak items more often |
| **M5 Progress** ✅ (plus sidebar pin, urgency/importance priority, 1–5 step feedback, AI coach personas, 20 badges with SVG art, source suggestions) | Active-time tracking, heatmap, streak, «چند قدم مانده» ("how many steps left") | The heatmap fills with real data |
| **M6 AI loop** ✅ (learner memory injected into every prompt, «امروز چی یاد گرفتم؟» reflections, weekly plan reviews with approve/apply, real web examples per task) | Learner memory, weekly plan review, finding examples from the web | After a week of use, the plan adjusts itself |
| **M7 Rename + profile** ✅ | Brand «هنی‌چی» / HaniChi, 10 avatars, bio, public profile with badges and share link | The user picks an avatar and shares their profile link |
| **M8 MCP** ✅ | Remote MCP server + personal tokens; the user's own model (e.g. Claude Code) defines projects, generates queued lessons/quizzes/cards and moves forward; «prepared until» runway on the dashboard | Without a server model, Claude Code fills the next 3 days of content via MCP |
| **M9 Teams** ✅ | Teams, email invites, manager-defined shared plans, per-member progress dashboard, visibility setting | A manager sees each member's steps, quiz scores and card retention |
| **M10 Podcast** ✅ (Piper, self-hosted; Token Harbor has no TTS) | Fourth «صوت» (voice/TTS) tier; per-step two-host Persian podcast with transcript and player | Each step has a playable podcast that counts as study time |

---

## 8. Division of Work Between Models

| Role | Model | Responsibility |
|---|---|---|
| Manager and architect | Claude Opus 5.5 | This plan, **`api/openapi.yaml`**, the database schema, AI task schemas, task division, review and merge of every PR |
| Back-end and AI | Claude Sonnet 5.5 (effort: high) | Go: `internal/{modules,ai,ingest,srs,db,jobs}`, worker, plan building, quizzes, learner memory |
| Front-end and UI | Gemini 4 Neon (thought: medium) | `frontend/`: `components/{ui,widget}`, RTL, routes, the Onboarding, Home, Reader, and Progress modules |
| Small parallel tasks | muse-ember-1.1 | Onboarding question bank, Persian UI texts, themes, seed data, tests |

Each task runs in a separate worktree; Opus reviews before merging. Opus builds M0 itself so the rest can work on a stable foundation.

---

## 9. Additional Ideas (Optional)

- **Focus mode**: a Pomodoro timer inside the Reader that records directly into the heatmap.
- **«امروز چی یاد گرفتم؟» ("What did I learn today?")**: at the end of each session, one sentence from the user; the best data for the learner model.
- **Voice**: reading text aloud with TTS for language; pronunciation recording and feedback.
- **Offline PWA** for flashcards.
- **Export** of notes and highlights to Markdown.
- **Final hands-on project**: AI defines a small real project for each goal (e.g. «یک اپ todo با TanStack Query و optimistic update» ("a todo app with TanStack Query and optimistic update")).

---

## 10. Open Questions

1. ~~Stack~~ → Decision: front-end React + Vite + TS + TanStack Router/Query with the `hamrahtel-app-frontend` folder layout; back-end Go; OpenAPI contract + orval.
2. ~~Hosting~~ → Decision: self-hosted with Docker.
3. ~~Pelak~~ → Decision: it stays private and reaches the image only via a volume or a build secret.
4. ~~Platform~~ → Decision: web only for now.
5. ~~API key~~ → Decision: server default key with a daily quota + the option of a personal key.
6. The daily quota cap for the free tier → not decided for now; in the code it is a configurable value from env.

---

## 11. Next Milestones (M7–M10) — Detail

### M7 — Rename to «هنی‌چی» + profile, avatars and sharing
- **Rename:** user-facing brand «هنی‌چی» → «هنی‌چی» (Latin: HaniChi) in UI copy, `<title>`, manifest, logo text, AI prompts that name the app, README and docs. Internal identifiers (Go module path, DB name, compose project, cookies) and the GitHub repo name change only if the user confirms, because they break existing sessions, volumes and links.
- **Avatars:** 10 bespoke SVG avatars (gpt-6.3-astra, reasoning low) in `frontend/public/avatars/`, each with a different background hue so they are clearly distinct, matching the badge art style.
- **Profile:** `users.avatar_key`, `display_name`, `bio` (≤160 chars), `handle` (unique, Latin). Settings → «پروفایل» to choose an avatar, write a bio, and pick which badges to feature.
- **Sharing:** public page `/u/{handle}` (off by default). A toggle plus per-section switches (badges, streak, heatmap, finished projects). Only what is switched on is exposed; never notes, memory, or AI settings. Copy-link button and OG meta tags.

### M8 — MCP: bring your own model
- **Server:** remote MCP over Streamable HTTP at `/mcp` (Go). Auth with personal access tokens created in Settings → «اتصال MCP»: scoped (read / write / generate), revocable, stored hashed, shown once, last-used time. OAuth 2.1 later.
- **Generation queue:** every AI job (lesson, quiz, cards, plan, plan review, examples, memory refresh) gets a mode: `server` (own model tiers), `agent` (wait for an MCP client), or `auto` (server if configured, otherwise agent). Without a server model, jobs go to `awaiting_agent` instead of failing.
- **Tools:**
  - project setup: `list_projects`, `create_project` (goal/link/topic), `get_assessment` / `submit_assessment`;
  - plan and content: `get_plan`, `get_today`, `get_task`;
  - generation queue: `list_pending_jobs` / `claim_job` / `submit_job_result` (validated by the same JSON schemas as the server models, treated as data, Markdown sanitized);
  - learner actions: `mark_task_done`, `answer_quiz_item`, `add_cards`;
  - memory and progress: `get_learner_memory` / `add_memory_item`, `save_reflection`, `get_progress`.
  - MCP prompts (`prepare_next_days`, `define_project`) and resources (plan, memory).
- **Runway:** «آماده تا …» = how many upcoming days of plan already have generated content. Dashboard messages:
  - model or MCP on: «با توجه به مدل AI و MCP روشن، تا N روز آینده آماده است»;
  - runway low and MCP is the only source: «من هم باید به‌روز شوم؛ دوباره وصلم کن», with a copyable Claude Code command/prompt;
  - neither: «یک مدل AI اضافه کن یا MCP را روشن کن».
  - Project creation offers «با MCP بساز».
- **Safety:** per-token rate limits, user-scoped everything, audit log of MCP calls, size caps on submitted content.

### M9 — Teams
- `teams`, `team_members` (owner / manager / member), `team_invites` (email + signed expiring token). Email sending needs SMTP settings in `.env`; until then invites are copyable links.
- The manager defines a team project and its steps (or generates them with AI and edits). Each member gets their own copy with personal progress.
- Manager dashboard: per member — steps done / remaining, active time, quiz scores, card retention and lapses, code exercise scores, last activity.
- Visibility: manager-only (default) or the whole team, set by the manager. Personal notes, highlights and memory stay private.

### M10 — Podcast per step
- Yes, possible: a fourth AI tier «صوت» (TTS provider + voice + key, e.g. OpenAI TTS, ElevenLabs, Google), set up like the other tiers.
- Per step: the medium tier writes a short two-host Persian dialogue (5–10 min) from the step's lessons and the learner memory. The worker synthesises each segment and joins them with ffmpeg. Audio is stored privately (gitignored volume) and served only to the owner.
- Player on the step/task page: speed, ±15 s, synced transcript. Listening sends heartbeats with a new activity kind `listen`. Can be prefetched like lessons. Through MCP an agent can write the script; synthesis still needs a TTS key.
- Risk: Persian TTS quality varies by provider. Test voices before choosing a default.

### Suggested order
M7 (small, visible) → M8 (largest value: works without paying for a server model) → M9 (needs email) → M10 (needs a TTS provider).
