# هنی‌چیشی (Hanichishi) — پلن محصول و فنی

> «هنی‌چیشی» از اراکی: «هنوز چی؟» — یعنی «هنوز چی می‌خوای بگی که یادت بدم؟»
> یک همراه یادگیری شخصی: زبان، کد، R&D روی پکیج‌ها، بک‌اند/فرانت، یا خواندن کتاب و متن.

نسخه: پیش‌نویس ۱ — ۲۴ آذر ۱۴۰۵ (2026-12-14)

---

## ۱. اصل‌های طراحی

1. **فقط یادگیری.** هر صفحه یک کار اصلی دارد. منوی شلوغ، نوتیفیکیشن بی‌دلیل و گیمیفیکیشن پر سر و صدا نداریم.
2. **AI مربی است، نه چت‌بات.** AI همیشه در پس‌زمینه context جمع می‌کند و برنامه را برای همین کاربر بهتر می‌کند؛ کاربر لازم نیست برایش prompt بنویسد.
3. **هر یادگیری یک «پروژه» است** که کاربر هر روز همان را ادامه می‌دهد.
4. **داده‌ی هر کاربر کاملاً خصوصی است** (row-level isolation، کلیدهای API رمزشده).
5. **رابط فارسی و RTL، محتوا به هر زبانی.** متن انگلیسی/کد داخل صفحه‌ی فارسی درست نمایش داده شود (bidi per-block).

---

## ۲. سفر کاربر (User Journey)

```
ورود/ثبت‌نام
   → آشنایی (۶–۸ سؤال شخصیت یادگیری)
   → «چی می‌خوای یاد بگیری؟» (لینک / موضوع / PDF / متن)
   → AI قوی: مصاحبه‌ی کوتاه + تعیین سطح
   → نقشه‌ی یادگیری (پیش‌نیازها، چیزهایی که بلدی، ترتیب)
   → پروژه ساخته می‌شود + برنامه‌ی روزانه
   → هر روز: «امروز» ← بخوان / تمرین کن / فلش‌کارت / آزمون روزانه
   → AI بعد از هر جلسه مدل کاربر را به‌روز می‌کند و برنامه را تنظیم می‌کند
```

### ۲.۱ آشنایی و شخصیت یادگیری (Onboarding)

سؤال‌ها یکی‌یکی، تمام‌صفحه، با نوار پیشرفت بالای صفحه (الگو از Babbel و Codecademy، پایین ببینید):

| سؤال | چرا لازم است |
|---|---|
| چقدر اهل مطالعه‌ای؟ (کم / متوسط / زیاد) | طول هر جلسه و حجم متن |
| بیشتر چه ساعتی یاد می‌گیری؟ (صبح / ظهر / شب / متغیر) | زمان یادآوری و آزمون روزانه |
| روزی چقدر وقت داری؟ (۱۵، ۳۰، ۶۰، ۹۰+ دقیقه) | ظرفیت برنامه |
| چقدر جدی‌ای؟ (کنجکاوی / هدف شغلی / ددلاین مشخص) | سخت‌گیری برنامه و تکرار |
| ساختارمند یا آزاد؟ | برنامه‌ی دقیق روزانه یا فهرست پیشنهادی |
| ترجیح روش: خواندن، دیدن مثال، تمرین عملی، سؤال و جواب | ترکیب متدهای آموزشی |
| چیزهایی که از قبل بلدی (تگ آزاد: مثلاً React، Turbo، انگلیسی B1) | مقایسه با مفاهیم آشنا |

جواب‌ها در `learner_profile` ذخیره می‌شود و بعداً AI آن را از روی رفتار واقعی کاربر اصلاح می‌کند (مثلاً گفته شب، ولی همیشه صبح می‌خواند).

### ۲.۲ ورودی هدف یادگیری

یک باکس ساده، شبیه سرچ:

- **لینک** (مثلاً `https://tanstack.com/query/latest`) → خزش مستندات، تبدیل به متن تمیز، chunk و embedding.
- **موضوع آزاد** («می‌خوام TanStack Query یاد بگیرم»، «انگلیسی»، «بک‌اند») → AI منابع را پیشنهاد می‌کند و با تأیید کاربر اضافه می‌کند.
- **PDF / کتاب / متن** → استخراج متن، فصل‌بندی، خواندن در Reader.
- **لینک تمرین** (مثلاً صفحه‌ی مسائل LeetCode) → AI موضوع و الگوی مسائل را می‌فهمد و **تمرین‌های خودش** را با همان سبک می‌سازد. محتوای سایت‌ها را کپی نمی‌کنیم؛ کاربر اگر خواست متن یک مسئله را خودش paste می‌کند.

### ۲.۳ تعیین سطح و نقشه‌ی یادگیری

- AI قوی ۳ تا ۱۰ سؤال تطبیقی می‌پرسد (سخت‌تر اگر درست جواب داد، ساده‌تر اگر غلط).
- خروجی: **گراف مفاهیم** پروژه، با سه وضعیت: بلدی / نیمه / بلد نیستی.
- **Overview**: «پیش‌نیاز این چیه، بعدش چی، الان چی می‌تونی یاد بگیری».
- **پل از چیزهای آشنا**: «Turbo بلدی؟ Nx همان ایده‌ی task graph و cache است، فرقش اینجاست…» — جدول مقایسه‌ی مفهوم‌به‌مفهوم.

### ۲.۴ برنامه و «امروز»

- برنامه بر اساس شخصیت + اهمیت هدف + زمان روزانه ساخته می‌شود.
- صفحه‌ی **امروز**: فقط کارهای امروز (مثلاً «۲۰ دقیقه بخوان: useQuery»، «۱۰ فلش‌کارت مرور»، «آزمون ۵ سؤالی»).
- **پیشرفت**: «قدم ۷ از ۲۴ — ۱۷ قدم مانده»، ساعت مطالعه‌ی هر روز، و **heatmap ماهانه/سالانه شبیه GitHub** با شدت رنگ بر اساس ساعت مطالعه.

---

## ۳. امکانات

### ۳.۱ Reader (خواندن)

- تنظیمات خواندن: فونت (پلاک، و فونت‌های لاتین مثل Inter / Literata برای متن انگلیسی)، اندازه، فاصله‌ی خط، پهنای ستون، رنگ متن و پس‌زمینه.
- تم‌های آماده: **روشن**، **کاغذی (sepia)**، **شب**، **کنتراست بالا**، **سبز چشم‌نواز**. به‌علاوه تم دلخواه.
- با انتخاب متن با موس، یک نوار ابزار کوچک ظاهر می‌شود:
  - هایلایت (چند رنگ)
  - یادداشت (روی یک کلمه، یک جمله یا کل بخش)
  - «خوب یاد نگرفتم» → در آزمون‌های روزانه بیشتر پرسیده می‌شود
  - «بعداً دوباره بخوان» → به صف «امروز» در روزهای بعد اضافه می‌شود
  - «بپرس» → سؤال از agent درباره‌ی همین تکه، با context همان سند
  - «فلش‌کارت بساز»
  - «ترجمه/ساده کن»
  - ویرایش متن (نسخه‌ی شخصی کاربر از سند؛ اصل حفظ می‌شود)
- پنل کناری یادداشت‌ها (الگو از Matter، پایین ببینید).
- anchor هایلایت‌ها با W3C text-quote/position selector، تا بعد از تغییر جزئی متن هم سر جایشان بمانند.

### ۳.۲ متدهای آموزشی

| متد | توضیح |
|---|---|
| فلش‌کارت | زمان‌بندی با الگوریتم **FSRS** (`go-fsrs` سمت سرور). از هایلایت/یادداشت/کلمه‌ی جدید ساخته می‌شود. |
| تیک (چک‌لیست) | قدم‌های پروژه و تسک‌های روزانه |
| Cloze (جای خالی) | برای زبان و تعریف‌ها |
| آزمون روزانه | تعداد سؤال را AI تعیین می‌کند؛ موارد «خوب یاد نگرفتم» وزن بیشتری دارند |
| سؤال تشریحی | تصحیح با AI قوی و بازخورد |
| کدنویسی | ادیتور Monaco، اجرای JS/TS در Web Worker sandbox، زبان‌های دیگر با کانتینر Piston (self-host)؛ AI کد را review می‌کند |
| مثال از اینترنت | AI برای هر مفهوم نمونه‌ی واقعی پیدا می‌کند (web search) یا خودش می‌سازد |
| Feynman | «این را به زبان ساده برایم توضیح بده» و AI شکاف‌ها را پیدا می‌کند |

### ۳.۳ مدل کاربر (Learner Model) — حلقه‌ی یادگیری AI

- بعد از هر جلسه، یک job پس‌زمینه رویدادها را خلاصه می‌کند: زمان خواندن، اشتباه‌ها، هایلایت‌ها، سؤال‌هایی که پرسیده، سرعت.
- یک سند `learner_memory` برای هر کاربر نگه داشته می‌شود (نقاط قوت، ضعف، ترجیح‌ها، ساعت‌های واقعی مطالعه) و به همه‌ی promptها تزریق می‌شود.
- هفته‌ای یک بار AI قوی برنامه را بازبینی می‌کند و پیشنهاد تغییر می‌دهد (کاربر تأیید می‌کند).

---

## ۴. سه سطح مدل AI

کاربر برای هر سطح provider، مدل و API key خودش را وارد می‌کند (Anthropic، OpenAI، Google، OpenRouter، یا هر endpoint سازگار با OpenAI). پیش‌فرض‌ها:

| سطح | پیش‌فرض | کارها |
|---|---|---|
| **قوی** | `claude-opus-5-5` | مصاحبه‌ی شروع، تعیین سطح، ساخت نقشه و برنامه، تصحیح تشریحی و code review، بازبینی هفتگی مدل کاربر |
| **متوسط** | `claude-sonnet-5-5` | توضیح‌ها، «بپرس» در Reader، ساخت سؤال آزمون، مقایسه‌ی مفاهیم، پیدا کردن مثال |
| **ضعیف** | `claude-haiku-5-5` | ساخت فلش‌کارت از هایلایت، ترجمه‌ی تکه‌ی کوتاه، عنوان‌گذاری، دسته‌بندی، خلاصه‌ی جلسه |

- یک interface واحد `Provider` در Go (`backend/internal/ai`) با پیاده‌سازی روی SDKهای رسمی (`anthropic-sdk-go`، `openai-go` که endpointهای سازگار با OpenAI مثل OpenRouter را هم پوشش می‌دهد، `google.golang.org/genai`).
- کلیدها با AES-256-GCM (envelope encryption) رمز می‌شوند و هیچ‌وقت به کلاینت برنمی‌گردند.
- **شروع رایگان با کلید پیش‌فرض سرور:** کاربر بدون کلید هم می‌تواند شروع کند. سرور یک کلید پیش‌فرض برای هر سطح دارد (از env) با **سهمیه‌ی روزانه برای هر کاربر** (توکن و تعداد درخواست، در جدول `ai_usage`) و rate limit. وقتی سهمیه تمام شود، پیشنهاد می‌شود کلید خودش را بگذارد. کلید کاربر همیشه بر کلید پیش‌فرض اولویت دارد.
- هر فراخوانی با `tier` صدا زده می‌شود، نه نام مدل: `ai.Run(ctx, ai.Strong, tasks.Diagnostic, input)`.
- خروجی‌ها structured هستند (struct در Go → JSON Schema با `invopop/jsonschema`)، نه متن آزاد.

---

## ۵. معماری فنی

فقط **پوشه‌بندی** فرانت از `hamrahtel-app-frontend` گرفته شده؛ استک جداست. همه‌چیز self-host با Docker اجرا می‌شود.

```
           ┌──────────── api/openapi.yaml (قرارداد، منبع حقیقت) ────────────┐
           │                                                                 │
     oapi-codegen                                                          orval
           ▼                                                                 ▼
  backend/ (Go) ── Postgres + pgvector ── worker (river)        frontend/ (React + Vite)
           ▲                                                                 │
           └────────────── nginx: /api → backend ، / → SPA ◄────────────────┘
```

### ۵.۱ قرارداد API (spec-first)

- `api/openapi.yaml` (OpenAPI 3.0) **اول نوشته می‌شود**، بعد هر دو طرف از رویش کد می‌سازند:
  - **Go**: `oapi-codegen` با strict server → interfaceهایی که handlerها پیاده می‌کنند؛ اگر endpoint یا تایپی جا بیفتد، کامپایل نمی‌شود.
  - **فرانت**: `orval` با `client: 'react-query'` → hookهای TanStack Query + تایپ‌ها + zod schema + **mockهای MSW** در `frontend/app/modules/API/Proxy/` (همان جای پروژه‌ی مرجع).
- Swagger UI روی `/api/docs` سرو می‌شود.
- `make gen` هر دو generator را اجرا می‌کند؛ CI چک می‌کند کد generate‌شده با spec یکی باشد.
- مزیت برای کار چندمدلی: Opus قرارداد را می‌نویسد؛ بک‌اند و فرانت **هم‌زمان** کار می‌کنند و فرانت تا آماده شدن بک‌اند روی mockهای MSW جلو می‌رود.

### ۵.۲ بک‌اند (Go)

| لایه | انتخاب |
|---|---|
| HTTP | `chi` + handlerهای strict از `oapi-codegen` |
| دیتابیس | Postgres 17 + **pgvector**، درایور `pgx`، کوئری‌های type-safe با **sqlc**، migration با `goose` |
| صف کارها | **river** (صف روی خود Postgres) در باینری جدای `cmd/worker` |
| Auth | session cookie (HttpOnly، در Postgres)، رمز با argon2id، OAuth گوگل و گیت‌هاب با `x/oauth2` |
| AI | interface `Provider` روی SDKهای رسمی Anthropic / OpenAI / Google (بخش ۴) |
| ingestion | `go-shiori/go-readability` برای لینک + crawler محدود به دامنه؛ `pdftotext` (poppler) داخل image برای PDF |
| تکرار فاصله‌دار | `open-spaced-repetition/go-fsrs` |
| اجرای کد | کانتینر Piston برای زبان‌های غیر JS |
| لاگ و کانفیگ | `log/slog` + env |

```
backend/
  cmd/
    server/main.go
    worker/main.go
  internal/
    api/                 # کد generate‌شده‌ی oapi-codegen (دست نزن)
    modules/             # هم‌نام ماژول‌های فرانت
      auth/          handler.go service.go
      onboarding/
      projects/
      reader/        # اسناد، annotationها
      practice/      # فلش‌کارت، آزمون، کد
      progress/      # جلسه‌ها، heatmap
      ask/
      settings/      # سطح‌های مدل و کلیدها
    ai/                  # tier router، providerها، promptها، task schemaها
    ingest/
    srs/
    crypto/
    db/
      migrations/
      queries/           # فایل‌های .sql برای sqlc
      sqlc/              # کد generate‌شده
    jobs/                # تعریف jobهای river
  go.mod
  sqlc.yaml
  oapi-codegen.yaml
```

قاعده: هر query در `queries/` شرط `user_id = $1` دارد (به‌علاوه‌ی Postgres RLS) تا داده‌ی هر کاربر خصوصی بماند.

### ۵.۳ فرانت (React + Vite + TypeScript + TanStack)

| لایه | انتخاب |
|---|---|
| build | Vite + React 19 + TypeScript، SPA |
| routing | **TanStack Router** با *virtual file routes*: یک `app/routes.ts` صریح که به `Page.tsx`ِ هر ماژول اشاره می‌کند؛ همان حس پروژه‌ی مرجع، به‌علاوه‌ی search param و loaderهای type-safe |
| server state | **TanStack Query** با hookهای orval؛ `queryClient.ensureQueryData` در loaderهای router |
| app state | Jotai (تنظیمات Reader، تم) |
| UI | Tailwind v4 + react-aria-components + `tailwind-variants` (`tv` + `cn`) + lucide |
| فرم | react-hook-form + zod (zod از orval) |
| تاریخ | date-fns + date-fns-jalali |
| ادیتور کد | Monaco + Web Worker |
| mock | MSW با mockهای orval |
| کیفیت | oxlint + oxfmt (مرتب‌سازی importها) + git hook با gitleaks |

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
      Authentication/            # وضعیت session، guard برای routeهای protected
      Http/                      # mutator مشترک orval (fetch، خطاهای تایپ‌شده)
    modules/
      API/
        Proxy/                   # خروجی orval: endpoints/ types/ zod/ mocks/
      Layouts/      Layout.tsx  modules/{Protected,Page,Focus}/Layout.tsx
      Login/        Page.tsx Layout.tsx hooks/ modules/{Register}/
      Onboarding/   Page.tsx components/ constants.ts modules/{Personality,Goal,Diagnostic}/
      Home/         Page.tsx  ← «امروز»
      Projects/     Page.tsx  modules/{Detail,Overview,Map,Plan}/
      Reader/       Page.tsx  components/{SelectionToolbar,NotesPanel,ReaderSettings}/ hooks/ utils/anchors.ts
      Practice/     modules/{Flashcards,DailyQuiz,Code,Cloze}/
      Progress/     Page.tsx  components/{Heatmap,StepCounter}/
      Ask/          components/AskDrawer/ hooks/useAsk.ts
      Settings/     Page.tsx  modules/{Models,Reading,Profile}/
      Error/
  public/webfont/                # پلاک (gitignore) + Vazirmatn fallback
  orval.config.ts
  vite.config.ts
  tsconfig.json                  # alias برای هر ماژول: @Reader/* @Practice/* @API/* ...
  package.json
```

قراردادهای فرانت (از مرجع):

- هر ماژول: `Page.tsx`، `Layout.tsx` در صورت نیاز، `components/`، `hooks/` با `index.ts`، `utils/`، `constants.ts`، `types.ts`، و زیرصفحه‌ها در `modules/<Sub>/Page.tsx`.
- هر کامپوننت در پوشه‌ی خودش با `index.ts` که `export *` می‌کند.
- هیچ `fetch` دستی نداریم؛ همه از hookهای orval.

### ۵.۴ ریشه‌ی ریپو و Docker

```
Hanichishi/
  api/openapi.yaml
  backend/
  frontend/
  deploy/
    nginx.conf                   # /api → backend:8080 ، بقیه → SPA
    docker-compose.yml           # postgres(pgvector) backend worker web piston
    docker-compose.dev.yml       # فقط Postgres؛ بک‌اند و فرانت با `make dev` روی خود سیستم اجرا می‌شوند
  Makefile                       # gen, dev, migrate, test, lint
  docs/
```

- فرانت و بک‌اند پشت یک nginx و یک دامنه‌اند، پس CORS لازم نیست و cookie ساده کار می‌کند.
- imageها multi-stage: Go → distroless (+ poppler برای worker)، فرانت → nginx:alpine.
- volume برای Postgres و فایل‌های آپلودی (PDFها).

### ۵.۵ مدل داده (خلاصه)

```
users, sessions, accounts
learner_profiles      (onboarding answers, preferences)
learner_memory        (AI-maintained summary, versioned)
ai_settings           (user_id, tier, provider, model, enc_key)
ai_usage              (user_id, day, tier, tokens_in, tokens_out, requests)  → سهمیه‌ی کلید پیش‌فرض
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

همه‌ی جدول‌ها `user_id` دارند و همه‌ی query‌ها از یک لایه‌ی repository که `user_id` را اجباری می‌کند رد می‌شوند (به‌علاوه‌ی Postgres RLS).

---

### ۵.۶ امنیت و GitHub

ریپو public است، پس **هیچ چیز حساس روی GitHub نمی‌رود**:

- `.gitignore` از روز اول: `.env*` (به‌جز `.env.example`)، `frontend/public/webfont/Pelak*`، فایل‌های لایسنس فونت، `uploads/`، dumpهای دیتابیس، `*.pem`/`*.key`، `.claude/settings.local.json`.
- فقط `.env.example` با مقدارهای خالی commit می‌شود.
- secretها (کلید رمزنگاری master، کلیدهای AI پیش‌فرض، OAuth secretها، رمز Postgres) فقط در `.env` روی سرور یا Docker secrets.
- **gitleaks** در pre-commit hook (husky) و در CI، تا اگر کلیدی اشتباهی stage شد commit رد شود.
- داده‌ی کاربران و فایل‌های آپلودی فقط در volumeهای سرور.
- فونت پلاک موقع deploy از یک مسیر خصوصی روی سرور به image/volume اضافه می‌شود؛ در محیط dev هم از یک پوشه‌ی خارج از ریپو mount می‌شود.

## ۶. طراحی بصری

مرجع‌های کاربر: IFTTT، Writer، Adobe Express (لینک‌های Mobbin). جهت:

- پس‌زمینه‌ی روشن و گرم (نه سفید خالص)، متن تیره‌ی پررنگ، **دکمه‌های pill بزرگ و تیره** (الگوی IFTTT)، فضای خالی زیاد.
- یک رنگ اکسنت گرم برای کارهای اصلی و heatmap.
- تیترهای درشت با پلاک Bold/Black، متن با پلاک Regular.
- کارت‌های گرد با سایه‌ی خیلی کم.
- Reader کاملاً خلوت، ابزارها فقط وقتی متن انتخاب می‌شود.

مرجع‌هایی که در Mobbin پیدا شد:

- آنبوردینگ سؤال‌به‌سؤال با نوار پیشرفت: [Babbel onboarding](https://mobbin.com/flows/332ff84d-d0f2-4669-bed6-7f1992729eb4)، [Codecademy onboarding](https://mobbin.com/flows/9e0051c2-a775-4a37-adcd-a9649df80a60)، [Preply lesson setup](https://mobbin.com/flows/65654ae5-4244-480c-8eff-b098e726dbe2) (سؤال ساعت در هفته و تمرکز با chipها)
- Reader با هایلایت و پنل یادداشت: [Matter](https://mobbin.com/screens/0ace1526-12c5-4a54-b135-e7d525e8c363)
- نوار ابزار شناور روی متن انتخاب‌شده: [Superhuman Docs](https://mobbin.com/screens/e8c06974-1e47-4018-9f34-99f7f5ed0038)، [Canva «Ask Canva»](https://mobbin.com/screens/7b5e3beb-9ff1-46ce-9741-0b17a4afd629)
- سبک دکمه و تایپوگرافی IFTTT: [IFTTT applet](https://mobbin.com/screens/fed1816a-005c-4efc-b672-b9584fc044f5)

### فونت پلاک — هشدار لایسنس

پلاک فونت تجاری (فونت‌ایران) است و ریپوی `Hanichishi` **public** است. تصمیم: **پلاک خصوصی می‌ماند و هرگز روی GitHub نمی‌رود.**

- فایل‌های فونت **commit نمی‌شوند** (`frontend/public/webfont/Pelak*` در `.gitignore`).
- در build از یک مسیر خصوصی (env/secret یا storage خصوصی) کپی می‌شوند.
- کد ۶ رقمی لایسنس در `FontLicense.txt` کنار فونت‌ها درج می‌شود.
- fallback عمومی: Vazirmatn (OFL) برای وقتی فونت در دسترس نیست.
- از نسخه‌ی `PelakFA` (اعداد فارسی) برای UI و `Pelak` برای متن‌های مخلوط استفاده می‌کنیم.

---

## ۷. فازها

| فاز | خروجی | قابل تست وقتی… |
|---|---|---|
| **M0 پایه** ✅ (بخش اول) | Docker compose، اسکلت Go + فرانت، `openapi.yaml` اولیه و pipeline `make gen` (oapi-codegen + orval)، RTL + پلاک، design tokens و تم‌ها، Auth، DB، تنظیمات سه سطح AI با کلید رمزشده | کاربر لاگین می‌کند و کلید API می‌گذارد و «تست اتصال» سبز می‌شود |
| **M1 آشنایی و هدف** (M1a ✅: پروژه، منابع، ingestion و Reader ساده؛ M1b: تعیین سطح) | onboarding، باکس هدف (لینک/موضوع/PDF)، ingestion، تعیین سطح | با لینک TanStack Query پروژه ساخته می‌شود و آزمون تعیین سطح اجرا می‌شود |
| **M2 نقشه و برنامه** | گراف مفاهیم، overview پیش‌نیاز/پس‌نیاز، مقایسه با مفاهیم آشنا، برنامه‌ی روزانه، صفحه‌ی «امروز» | صفحه‌ی امروز تسک‌های واقعی دارد |
| **M3 Reader** | تنظیمات خواندن، هایلایت، یادداشت، علامت ضعیف/بازخوانی، «بپرس»، ویرایش شخصی | PDF یک کتاب خوانده و حاشیه‌نویسی می‌شود |
| **M4 تمرین** | فلش‌کارت FSRS، آزمون روزانه، cloze، تمرین کد با اجرا و review | آزمون روزانه موارد ضعیف را بیشتر می‌پرسد |
| **M5 پیشرفت** | ردیابی زمان فعال، heatmap، استریک، «چند قدم مانده» | heatmap با داده‌ی واقعی پر می‌شود |
| **M6 حلقه‌ی AI** | learner memory، بازبینی هفتگی برنامه، پیدا کردن مثال از وب | برنامه بعد از یک هفته استفاده خودش را تنظیم می‌کند |

---

## ۸. تقسیم کار بین مدل‌ها

| نقش | مدل | مسئولیت |
|---|---|---|
| مدیر و معمار | Claude Opus 5.5 | این پلن، **`api/openapi.yaml`**، schema دیتابیس، task schemaهای AI، تقسیم تسک، review و merge هر PR |
| بک‌اند و AI | Claude Sonnet 5.5 (effort: high) | Go: `internal/{modules,ai,ingest,srs,db,jobs}`، worker، ساخت برنامه، آزمون، learner memory |
| فرانت و UI | Gemini 4 Neon (thought: medium) | `frontend/`: `components/{ui,widget}`، RTL، routes، ماژول‌های Onboarding، Home، Reader، Progress |
| تسک‌های موازی کوچک | muse-ember-1.1 | بانک سؤال onboarding، متن‌های فارسی UI، تم‌ها، seed data، تست‌ها |

هر تسک در worktree جدا اجرا می‌شود؛ Opus قبل از merge review می‌کند. M0 را Opus خودش می‌سازد تا بقیه روی پایه‌ی ثابت کار کنند.

---

## ۹. ایده‌های اضافه (اختیاری)

- **حالت تمرکز**: تایمر پومودورو داخل Reader که مستقیم در heatmap ثبت می‌شود.
- **«امروز چی یاد گرفتم؟»**: آخر هر جلسه یک جمله از کاربر؛ بهترین داده برای مدل کاربر.
- **صدا**: خواندن متن با TTS برای زبان؛ ضبط تلفظ و بازخورد.
- **PWA آفلاین** برای فلش‌کارت‌ها.
- **Export** یادداشت‌ها و هایلایت‌ها به Markdown.
- **پروژه‌ی عملی پایانی**: AI برای هر هدف یک پروژه‌ی کوچک واقعی تعریف می‌کند (مثلاً «یک اپ todo با TanStack Query و optimistic update»).

---

## ۱۰. سؤال‌های باز

1. ~~استک~~ → تصمیم: فرانت React + Vite + TS + TanStack Router/Query با پوشه‌بندی `hamrahtel-app-frontend`؛ بک‌اند Go؛ قرارداد OpenAPI + orval.
2. ~~میزبانی~~ → تصمیم: self-host با Docker.
3. ~~پلاک~~ → تصمیم: خصوصی می‌ماند و فقط از طریق volume یا build secret به image می‌رسد.
4. ~~پلتفرم~~ → تصمیم: فعلاً فقط وب.
5. ~~کلید API~~ → تصمیم: کلید پیش‌فرض سرور با سهمیه‌ی روزانه + امکان کلید شخصی.
6. سقف سهمیه‌ی روزانه‌ی رایگان → فعلاً تعیین نمی‌شود؛ در کد یک مقدار قابل تنظیم از env است.
