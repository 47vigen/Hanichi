package roadmap

import (
	"strings"
	"testing"
)

const persianBackendRoadmapFixture = `[2026/12/9 11:51] Mαhdı Farahani: دیدگاهت خیلی هوشمندانه‌ست؛ در دنیای امروز، ارزش اصلی در تصمیم‌گیری معماری، تشخیص گلوگاه‌ها و مچ‌گیری از خطاهای AI است، نه حفظ کردن سینتکس.

این مسیر آموزشی در ۶ فاز طراحی شده (معمولاً ۸ تا ۱۲ هفته با روزی ۱ تا ۲ ساعت مطالعه) و دقیقاً روی مفاهیم، Trade-offها و چیزهایی که باید از AI بخوای یا ریویو کنی تمرکز داره:

---

### فاز ۱: چرخه درخواست و طراحی API (هفته ۱ و ۲)
تو به عنوان فرانت‌اند دولوپر با API کار کردی، حالا باید پشت‌پرده‌اش رو ببینی.
* مفاهیم کلیدی:
  * مسیر یک درخواست از مرورگر تا سرور: DNS → CDN → Load Balancer → Reverse Proxy (Nginx) → App Server
  * سبک‌های ارتباطی: REST در برابر GraphQL در برابر gRPC و ارتباطات زنده (WebSockets در برابر SSE و Long Polling).
  * مفاهیم حیاتی API: Idempotency (اگه کاربر دو بار روی دکمه پرداخت کلیک کرد، دو بار پول کم نشه)، Rate Limiting**، **Pagination (تفاوت Offset با Cursor)، و Versioning.
* سوالی که باید بتونی از AI بپرسی: «چرا این endpoint رو idempotent نکردی؟ چرا برای لیست بزرگ از Offset pagination استفاده کردی نه Cursor؟»

---

### فاز ۲: دیتابیس و مدل‌سازی داده (هفته ۳ و ۴)
۹۰٪ مشکلات پرفورمنسی و باگ‌های خطرناک بکند، از طراحی بد دیتابیس میاد.
* مفاهیم کلیدی:
  * SQL (مثل PostgreSQL) در برابر NoSQL (مثل MongoDB / Redis): کی از کدوم استفاده کنیم؟
  * طراحی اسکیما: Normalization در برابر Denormalization (توازن بین سرعت خواندن و سلامت داده).
  * Indexing: ایندکس چیه، چطور کوئری رو سریع می‌کنه، و چرا ایندکس زیاد به نوشتن (Write) آسیب می‌زنه؟ (آشنایی با EXPLAIN ANALYZE و مشکل N+1 Query).
  * Transactions و ACID: چطور جلوی Race Condition رو بگیریم؟ (مفاهیم Locking: Optimistic vs Pessimistic).
  * Migrations و Connection Pooling: چطور بدون داون‌تایم ساختار دیتابیس رو تغییر بدیم؟
* سوالی که باید بتونی از AI بپرسی: «این کد در همزمانی بالا Race Condition نداره؟ آیا اینجا Transaction لازمه؟ این کوئری روی ۱ میلیون رکورد ایندکس می‌خوره؟»

---

### فاز ۳: کشینگ، صف‌ها و پردازش غیرهمزمان (هفته ۵ و ۶)
اینجا جاییه که یک سیستم معمولی از یک سیستم مقیاس‌پذیر جدا می‌شه.
* مفاهیم کلیدی:
  * Caching (معمولاً با Redis): استراتژی‌های کش (Cache-Aside, Write-Through)، تنظیم TTL، و سخت‌ترین مسئله کامپیوتر یعنی Cache Invalidation (کی کش رو پاک/آپدیت کنیم؟).
  * Message Queues و Background Jobs: (مثل RabbitMQ، BullMQ، SQS). چه کارهایی نباید داخل Request/Response انجام بشن؟ (ارسال ایمیل، پردازش فایل، وب‌هوک‌ها).
  * الگوهای صف: تفاوت Queue (یک مصرف‌کننده) با Pub/Sub (چند مصرف‌کننده) و معماری Event-Driven (مثل Kafka).
  * مدیریت خطا در صف: Retry با Exponential Backoff و Dead Letter Queue (DLQ) (پیام‌هایی که هر کاری می‌کنیم فیل می‌شن کجا برن؟).
* سوالی که باید بتونی از AI بپرسی: «چرا پردازش این فایل رو توی صف ننداختی؟ اگه سرویس ایمیل داون بود، جاب چند بار Retry می‌شه و بعدش کجا میره؟»

---

### فاز ۴: امنیت و احراز هویت (هفته ۷ و ۸)
مهم‌ترین فاز برای مدیریت AI**؛ چون AI اغلب کدهایی می‌زنه که کار می‌کنن ولی حفره امنیتی دارن.
* **مفاهیم کلیدی:
  * Authentication vs Authorization: تفاوت JWT با Session/Cookie**، نحوه امن ذخیره کردن توکن، **Refresh Token Rotation و آشنایی با OAuth2.
  * مدل‌های دسترسی: RBAC (بر اساس نقش) در برابر ABAC (بر اساس ویژگی).
  * حفره‌های رایج (OWASP Top 10): به‌ویژه IDOR (کاربر A با عوض کردن ID توی URL دیتای کاربر B رو نبینه)، SQL Injection، CSRF، Mass Assignment و تنظیم درست CORS.
  * مدیریت Secrets و رمزنگاری: تفاوت Hashing (برای پسورد مثل Argon2/bcrypt) با Encryption، و نگهداری کلیدها (Env vars / Vault).
* سوالی که باید بتونی از AI بپرسی: «توی این endpoint چک کردی که این رکورد واقعاً مال همین کاربره (IDOR)؟ ورودی‌ها سمت سرور validate شدن یا فقط به فرانت اعتماد کردی؟»

---
[2026/12/9 11:51] Mαhdı Farahani: ### فاز ۵: معماری، مقیاس‌پذیری و تاب‌آوری (هفته ۹ و ۱۰)
* مفاهیم کلیدی:
  * Monolith در برابر Modular Monolith در برابر Microservices: (قانون طلایی: تقریباً همیشه با Modular Monolith شروع کن؛ میکروسرویس مشکل سازمانی حل می‌کنه نه صرفاً فنی).
  * Stateless vs Stateful: چرا سرور اپلیکیشن باید Stateless باشه تا بشه راحت تعدادش رو زیاد کرد (Horizontal Scaling)؟
  * تاب‌آوری (Resilience): Timeout (هیچ درخواستی نباید تا ابد منتظر بمونه)، Circuit Breaker**، **Graceful Shutdown (وسط درخواست کاربر سرور رو نکشیم) و Health Checks.
* سوالی که باید بتونی از AI بپرسی: «اگه الان ۲ تا نمونه از این سرور همزمان اجرا کنیم، این متغیر داخل رم (In-memory) باعث باگ نمی‌شه؟»

---

### فاز ۶: استقرار، لاگ و مانیتورینگ (هفته ۱۱ و ۱۲)
کدی که روی سرور بالا میاد بدون دید (Visibility) مثل پرواز تو مه غلیظه.
* مفاهیم کلیدی:
  * Docker و Containerization: درک کانتینر، Image، Network و docker-compose در حد مدیریت محیط اجرا.
  * CI/CD و دیپلوی بدون قطعی: مفاهیم Zero-downtime deployment (مثل Rolling Update، Blue-Green و Canary).
  * Observability (سه ستون اصلی):
    1. Structured Logging (لاگ JSON با Request ID برای ردیابی).
    2. Metrics (مصرف CPU/RAM، تعداد خطاها، Latency در صدک P95/P99).
    3. Tracing (ردیابی یک درخواست بین چند سرویس و دیتابیس).

---

### روش تمرین پیشنهادی (مخصوص کار با AI)
به جای اینکه فقط بخونی، این چرخه رو برای ۳ پروژه واقعی (مثلاً: ۱. کوتاه‌کننده لینک، ۲. سیستم رزرو بلیط با ترافیک بالا، ۳. سیستم نوتیفیکیشن/چت) اجرا کن:
1. معماری روی کاغذ: خودت دیاگرام بکش (دیتابیس، کش، صف، APIها) و تصمیم بگیر چرا این اجزا رو انتخاب کردی.
2. چالش با AI: دیاگرامت رو به AI بده و بگو: *«نقش یک Staff Backend Engineer رو بگیر و به این معماری حمله کن؛ کجاها می‌شکنه؟»*
3. تولید و بازبینی: بده AI کدش رو بزنه، بعد تو با چک‌لیست هر فاز (Race Condition، Index، IDOR، Retry و...) کدش رو ریویو کن و اشکالاتش رو دربیار.

### منابع عالی (بدون درگیر شدن با سینتکس زبان خاص)
* ByteByteGo (ویدیوهای یوتیوب و خبرنامه‌اش — عالی برای درک بصری مفاهیم).
* System Design Primer (مخزن گیت‌هاب رایگان — مرجع خلاصه و دقیق مفاهیم).
* کتاب Designing Data-Intensive Applications (اثر Martin Kleppmann — کتاب مقدس معماری بکند؛ بعد از فاز ۳ کم‌کم شروعش کن).`

func TestParsePersianBackendRoadmap(t *testing.T) {
	p := Parse(persianBackendRoadmapFixture)
	if !p.HasStructure {
		t.Fatalf("expected HasStructure=true")
	}
	if len(p.Phases) != 6 {
		t.Fatalf("expected 6 phases, got %d: %+v", len(p.Phases), p.Phases)
	}
	if !strings.Contains(p.Intro, "مچ‌گیری از خطاهای AI") {
		t.Fatalf("expected intro framing to be preserved, got %q", p.Intro)
	}
	if p.Duration == nil || p.Duration.WeeksMin != 8 || p.Duration.WeeksMax != 12 {
		t.Fatalf("expected 8..12 weeks duration hint, got %+v", p.Duration)
	}
	if p.Duration.DailyMinutesMin != 60 || p.Duration.DailyMinutesMax != 120 {
		t.Fatalf("expected 60..120 daily minutes hint, got %+v", p.Duration)
	}

	// Verify phase week ranges and topics.
	for i, ph := range p.Phases {
		wantW1 := i*2 + 1
		wantW2 := i*2 + 2
		if ph.Index != i+1 {
			t.Errorf("phase %d index=%d", i, ph.Index)
		}
		if ph.WeeksMin != wantW1 || ph.WeeksMax != wantW2 {
			t.Errorf("phase %d (%s) weeks=%d..%d want %d..%d", ph.Index, ph.Title, ph.WeeksMin, ph.WeeksMax, wantW1, wantW2)
		}
		if len(ph.Topics) < 3 {
			t.Errorf("phase %d (%s) expected >=3 topics, got %d", ph.Index, ph.Title, len(ph.Topics))
		}
	}
	// Phases 1..5 have AI review questions.
	for i := 0; i < 5; i++ {
		if len(p.Phases[i].ReviewQuestions) != 1 {
			t.Errorf("phase %d expected 1 review question, got %d (%v)", i+1, len(p.Phases[i].ReviewQuestions), p.Phases[i].ReviewQuestions)
		}
	}
	if len(p.PracticeProjects) != 3 {
		t.Fatalf("expected 3 practice projects, got %d: %v", len(p.PracticeProjects), p.PracticeProjects)
	}
	if len(p.PracticeLoop) != 3 {
		t.Fatalf("expected 3 practice loop steps, got %d: %v", len(p.PracticeLoop), p.PracticeLoop)
	}
	if len(p.Resources) != 3 {
		t.Fatalf("expected 3 resources, got %d: %+v", len(p.Resources), p.Resources)
	}

	formatted := FormatForPrompt(p, 25000)
	for _, needle := range []string{"Phase 1:", "Phase 6:", "ByteByteGo", "Designing Data-Intensive Applications", "کوتاه‌کننده لینک", "IDOR"} {
		if !strings.Contains(formatted, needle) {
			t.Errorf("formatted prompt missing %q", needle)
		}
	}

	concepts := SynthesizeConcepts(p)
	if len(concepts) < 6 || len(concepts) > MaxSynthesizedConcepts {
		t.Fatalf("unexpected synthesized concepts count: %d", len(concepts))
	}
	if concepts[0].PhaseIndex != 1 || concepts[len(concepts)-1].PhaseIndex != 6 {
		t.Fatalf("expected synthesized concepts spanning phases 1..6, got %d..%d", concepts[0].PhaseIndex, concepts[len(concepts)-1].PhaseIndex)
	}
}

func TestParseEnglishRoadmapAndPlainText(t *testing.T) {
	en := `Goal: Learn distributed systems in 6 weeks (60-90 mins/day).

## Phase 1: Networking Basics (Week 1-2)
- TCP vs UDP
- HTTP/2 and TLS

## Phase 2: Replication & Consensus (Week 3-6)
- Leader-follower replication
- Raft consensus
`
	p := Parse(en)
	if !p.HasStructure || len(p.Phases) != 2 {
		t.Fatalf("expected structured 2-phase English roadmap, got %+v", p)
	}
	if p.Duration == nil || p.Duration.WeeksMin != 6 || p.Duration.DailyMinutesMin != 60 || p.Duration.DailyMinutesMax != 90 {
		t.Fatalf("unexpected English duration hint: %+v", p.Duration)
	}

	plain := "I want to learn Go concurrency and build a small web scraper in my spare time."
	if LooksLikeRoadmap(plain) {
		t.Fatalf("plain goal must not be flagged as structured roadmap")
	}
}
