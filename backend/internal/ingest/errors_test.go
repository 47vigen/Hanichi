package ingest

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/mahtifarahani/hanichishi/backend/internal/netguard"
)

func TestUserMessage(t *testing.T) {
	blocked := fmt.Errorf("fetch: %w", &url.Error{Op: "Get", URL: "http://10.0.0.1/", Err: fmt.Errorf("dial: %w", netguard.ErrBlocked)})
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"ssrf", blocked, "این نشانی مجاز نیست؛ نشانی‌های داخلی، محلی یا پورت‌های غیرمعمول پشتیبانی نمی‌شوند."},
		{"404", &HTTPStatusError{Code: 404}, "سایت صفحه را برنگرداند (کد ۴۰۴)."},
		{"503", fmt.Errorf("x: %w", &HTTPStatusError{Code: 503}), "سایت صفحه را برنگرداند (کد ۵۰۳)."},
		{"dns", &net.DNSError{Err: "no such host", Name: "nope.invalid", IsNotFound: true}, "این نشانی پیدا نشد؛ آدرس را بررسی کنید."},
		{"deadline", context.DeadlineExceeded, "پردازش بیش از حد طول کشید و متوقف شد."},
		{"not html", ErrNotHTML, "این نشانی یک صفحه‌ی وب (HTML) نیست."},
		{"robots", ErrRobots, "سایت اجازه‌ی خواندن این صفحه را نداده است (robots.txt)."},
		{"scanned", ErrScannedPDF, "این PDF متن قابل‌استخراج ندارد (احتمالاً اسکن‌شده است). فعلاً OCR نداریم؛ نسخه‌ی متنی فایل را بارگذاری کنید."},
		{"locked", fmt.Errorf("%w: exit 3", ErrPDFLocked), "این PDF رمز دارد و خوانده نمی‌شود."},
		{"unknown", errors.New("pq: connection reset secret-user-content"), "پردازش این منبع ناموفق بود؛ بعداً دوباره تلاش کنید."},
	}
	for _, tt := range tests {
		got := UserMessage(tt.err)
		if got != tt.want {
			t.Errorf("%s: %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestUserMessageRealNetworkFailures(t *testing.T) {
	// Connection refused: a closed port.
	srv := httptest.NewServer(http.NotFoundHandler())
	addr := srv.URL
	srv.Close()
	_, err := http.Get(addr)
	if got := UserMessage(err); got != "اتصال به سایت برقرار نشد." {
		t.Errorf("refused: %q", got)
	}
	// Redirect loops.
	loop := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/", http.StatusFound) }))
	defer loop.Close()
	c := netguard.NewClient(netguard.Policy{AnyPort: true, Permit: netguard.LoopbackOnly})
	_, err = c.Get(loop.URL)
	if got := UserMessage(err); got != "نشانی بیش از حد به صفحه‌های دیگر هدایت می‌شود." {
		t.Errorf("loop: %q (%v)", got, err)
	}
}

func TestDigits(t *testing.T) {
	for in, want := range map[int]string{0: "۰", 12: "۱۲", 1405: "۱۴۰۵", 987654321: "۹۸۷۶۵۴۳۲۱"} {
		if got := Digits(in); got != want {
			t.Errorf("Digits(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestTextDocument(t *testing.T) {
	d, err := TextDocument("t", "  hello\r\nworld\x00  ")
	if err != nil || d.Markdown != "hello\nworld" || d.Title != "t" {
		t.Errorf("d=%+v err=%v", d, err)
	}
	if _, err := TextDocument("t", " \n\t \x00"); !errors.Is(err, ErrNoContent) {
		t.Errorf("err = %v", err)
	}
}
