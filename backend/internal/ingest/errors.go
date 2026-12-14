// Package ingest turns sources (web pages, PDFs, pasted text) into Markdown documents
// and splits them into chunks. It does no database work.
package ingest

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/mahtifarahani/hanichishi/backend/internal/netguard"
)

// Sentinel failures. Wrap them with %w; UserMessage turns any error into short Persian text.
var (
	ErrNotHTML     = errors.New("ingest: response is not html")
	ErrTooLarge    = errors.New("ingest: response too large")
	ErrRobots      = errors.New("ingest: disallowed by robots.txt")
	ErrNoContent   = errors.New("ingest: no readable content")
	ErrBadURL      = errors.New("ingest: unsupported url")
	ErrScannedPDF  = errors.New("ingest: pdf has no extractable text")
	ErrPDFBroken   = errors.New("ingest: pdf cannot be read")
	ErrPDFLocked   = errors.New("ingest: pdf is encrypted")
	ErrPDFTooLong  = errors.New("ingest: pdf has too many pages")
	ErrPDFToolMiss = errors.New("ingest: pdf tools are not installed")
)

// HTTPStatusError is a non-2xx answer from the remote site.
type HTTPStatusError struct{ Code int }

func (e *HTTPStatusError) Error() string { return "ingest: http status " + strconv.Itoa(e.Code) }

// UserMessage maps an ingestion error to a short Persian sentence that is safe to show.
// It never includes the error text itself, which may contain user content or URLs.
func UserMessage(err error) string {
	var (
		status *HTTPStatusError
		dns    *net.DNSError
		unk    x509.UnknownAuthorityError
		host   x509.HostnameError
		cert   x509.CertificateInvalidError
		netErr net.Error
	)
	switch {
	case errors.Is(err, netguard.ErrBlocked):
		return "این نشانی مجاز نیست؛ نشانی‌های داخلی، محلی یا پورت‌های غیرمعمول پشتیبانی نمی‌شوند."
	case errors.Is(err, ErrBadURL):
		return "نشانی معتبر نیست؛ فقط نشانی http یا https پذیرفته می‌شود."
	case errors.Is(err, ErrRobots):
		return "سایت اجازه‌ی خواندن این صفحه را نداده است (robots.txt)."
	case errors.Is(err, ErrNotHTML):
		return "این نشانی یک صفحه‌ی وب (HTML) نیست."
	case errors.Is(err, ErrTooLarge):
		return "صفحه بیش از حد بزرگ است (بیشتر از ۵ مگابایت)."
	case errors.Is(err, ErrNoContent):
		return "متن قابل‌خواندنی پیدا نشد؛ ممکن است صفحه با جاوااسکریپت ساخته شود یا خالی باشد."
	case errors.Is(err, ErrScannedPDF):
		return "این PDF متن قابل‌استخراج ندارد (احتمالاً اسکن‌شده است). فعلاً OCR نداریم؛ نسخه‌ی متنی فایل را بارگذاری کنید."
	case errors.Is(err, ErrPDFLocked):
		return "این PDF رمز دارد و خوانده نمی‌شود."
	case errors.Is(err, ErrPDFTooLong):
		return "این PDF بیش از حد طولانی است."
	case errors.Is(err, ErrPDFBroken):
		return "فایل PDF خراب است یا خوانده نمی‌شود."
	case errors.Is(err, ErrPDFToolMiss):
		return "خواندن PDF روی این سرور در دسترس نیست؛ با مدیر سرور تماس بگیرید."
	case errors.As(err, &status):
		return fmt.Sprintf("سایت صفحه را برنگرداند (کد %s).", Digits(status.Code))
	case errors.As(err, &dns) && dns.IsNotFound:
		return "این نشانی پیدا نشد؛ آدرس را بررسی کنید."
	case errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()):
		return "پردازش بیش از حد طول کشید و متوقف شد."
	case errors.As(err, &unk), errors.As(err, &host), errors.As(err, &cert):
		return "گواهی امنیتی (HTTPS) سایت معتبر نیست."
	case strings.Contains(fmt.Sprint(err), "redirects"):
		return "نشانی بیش از حد به صفحه‌های دیگر هدایت می‌شود."
	case errors.As(err, &netErr), errors.As(err, &dns):
		return "اتصال به سایت برقرار نشد."
	}
	return "پردازش این منبع ناموفق بود؛ بعداً دوباره تلاش کنید."
}

const (
	faDigits = "۰۱۲۳۴۵۶۷۸۹"
)

// Digits writes n with Persian digits.
func Digits(n int) string {
	var b strings.Builder
	for _, r := range strconv.Itoa(n) {
		if r >= '0' && r <= '9' {
			b.WriteString(string([]rune(faDigits)[r-'0']))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}
