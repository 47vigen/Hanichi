import {Download, EllipsisVertical, PlusSquare, Share, X} from 'lucide-react';
import {useState} from 'react';
import {toast} from 'sonner';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';

import {useInstallPrompt} from './useInstallPrompt';

const DISMISS_STORAGE_KEY = 'hanichi:pwa-install-dismissed-at';
const DISMISS_COOLDOWN_MS = 7 * 24 * 60 * 60 * 1000; // 7 days

function isDismissedRecently(): boolean {
  try {
    const raw = window.localStorage.getItem(DISMISS_STORAGE_KEY);
    if (!raw) return false;
    const ts = Number(raw);
    if (!Number.isFinite(ts)) return false;
    return Date.now() - ts < DISMISS_COOLDOWN_MS;
  } catch {
    return false;
  }
}

function recordDismissal(): void {
  try {
    window.localStorage.setItem(DISMISS_STORAGE_KEY, String(Date.now()));
  } catch {
    // ignore storage errors in private mode
  }
}

/**
 * Mobile-only PWA install banner tailored to iOS (Safari Share -> Add to Home Screen)
 * and Android (native install prompt when available, or Chrome menu steps fallback).
 */
export const MobileInstallBanner = () => {
  const {installed, isMobile, canPrompt, iosHint, androidHint, install} = useInstallPrompt();
  const [dismissed, setDismissed] = useState(() => isDismissedRecently());
  const [busy, setBusy] = useState(false);

  if (installed || !isMobile || dismissed) return null;
  if (!canPrompt && !iosHint && !androidHint) return null;

  const handleDismiss = () => {
    recordDismissal();
    setDismissed(true);
  };

  const handleInstall = async () => {
    setBusy(true);
    try {
      const accepted = await install();
      if (accepted) {
        toast.success('اپ HaniChi نصب شد');
        setDismissed(true);
      }
    } finally {
      setBusy(false);
    }
  };

  return (
    <aside
      aria-label="پیشنهاد نصب اپلیکیشن HaniChi"
      className="fixed inset-x-3 bottom-[calc(4.75rem+env(safe-area-inset-bottom))] z-40 mx-auto max-w-md lg:hidden"
    >
      <div className="flex flex-col gap-3 rounded-2xl border border-line bg-surface/95 p-4 shadow-xl backdrop-blur-md">
        <div className="flex items-start gap-3">
          <img
            src="/logo.svg"
            alt=""
            width={40}
            height={40}
            className="size-10 shrink-0 rounded-xl border border-line bg-paper p-1.5"
          />

          <div className="min-w-0 flex-1">
            <h2 className="text-sm font-black text-ink">
              <BidiText>نصب اپ HaniChi روی گوشی</BidiText>
            </h2>

            {canPrompt ? (
              <p className="mt-0.5 text-xs leading-relaxed text-ink-soft">
                تمام‌صفحه، سریع‌تر و با آیکون اختصاصی روی صفحهٔ اصلی گوشی‌ات باز می‌شود.
              </p>
            ) : iosHint ? (
              <p className="mt-1 text-xs leading-relaxed text-ink-soft">
                در سافاری دکمهٔ{' '}
                <span className="inline-flex items-center gap-0.5 font-bold text-ink">
                  <Share className="inline size-3.5 text-accent" aria-hidden="true" />
                  Share
                </span>{' '}
                را بزن و سپس{' '}
                <span className="inline-flex items-center gap-0.5 font-bold text-ink">
                  <PlusSquare className="inline size-3.5 text-accent" aria-hidden="true" />
                  Add to Home Screen
                </span>{' '}
                را انتخاب کن.
              </p>
            ) : (
              <p className="mt-1 text-xs leading-relaxed text-ink-soft">
                در مرورگر روی منوی{' '}
                <span className="inline-flex items-center gap-0.5 font-bold text-ink">
                  <EllipsisVertical className="inline size-3.5 text-accent" aria-hidden="true" />
                  سه‌نقطه
                </span>{' '}
                بزن و گزینهٔ <strong className="text-ink">Install app</strong> یا{' '}
                <strong className="text-ink">افزودن به صفحهٔ اصلی</strong> را انتخاب کن.
              </p>
            )}
          </div>

          <button
            type="button"
            onClick={handleDismiss}
            aria-label="بستن پیشنهاد نصب"
            className="grid size-7 shrink-0 cursor-pointer place-items-center rounded-full text-ink-soft transition hover:bg-ink/5 hover:text-ink"
          >
            <X className="size-4" />
          </button>
        </div>

        {canPrompt && (
          <div className="flex items-center justify-end gap-2">
            <Button type="button" variant="ghost" size="sm" onPress={handleDismiss}>
              فعلاً نه
            </Button>
            <Button type="button" variant="accent" size="sm" isDisabled={busy} onPress={handleInstall}>
              <Download className="size-4" />
              <BidiText>نصب HaniChi</BidiText>
            </Button>
          </div>
        )}
      </div>
    </aside>
  );
};
