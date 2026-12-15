import {Download, Sparkles, X} from 'lucide-react';
import {useState} from 'react';
import {toast} from 'sonner';

import {Button} from '@components/ui/Button';

import {APP_VERSION, formatVersionFa} from './version';

const FALLBACK_RELOAD_MS = 8_000;

type UpdateToastProps = {
  toastId: string | number;
  nextVersion: string | null;
  onConfirm: () => Promise<void>;
};

export const UpdateToastContent = ({toastId, nextVersion, onConfirm}: UpdateToastProps) => {
  const [updating, setUpdating] = useState(false);

  const confirm = async () => {
    if (updating) return;
    setUpdating(true);
    // If the new worker never takes control (old Safari), reload anyway.
    const fallback = window.setTimeout(() => window.location.reload(), FALLBACK_RELOAD_MS);
    try {
      await onConfirm();
    } catch {
      window.clearTimeout(fallback);
      window.location.reload();
    }
  };

  return (
    <div
      role="status"
      aria-live="polite"
      className="flex w-[min(100vw-2rem,24rem)] flex-col gap-3 rounded-card border border-line bg-surface p-4 text-ink shadow-lg"
    >
      <div className="flex items-start gap-3">
        <span className="grid size-10 shrink-0 place-items-center rounded-2xl bg-accent-soft text-accent">
          <Sparkles className="size-5" />
        </span>
        <div className="flex min-w-0 flex-1 flex-col gap-0.5">
          <p className="text-sm font-black">نسخهٔ جدید هنی‌چی آماده است</p>
          <p className="text-xs text-ink-soft">
            {nextVersion && nextVersion !== APP_VERSION
              ? `نسخهٔ ${formatVersionFa(nextVersion)} · نسخهٔ فعلی تو ${formatVersionFa(APP_VERSION)}`
              : `بهبودها و رفع اشکال‌ها · نسخهٔ فعلی ${formatVersionFa(APP_VERSION)}`}
          </p>
        </div>
        <button
          type="button"
          aria-label="بستن"
          disabled={updating}
          onClick={() => toast.dismiss(toastId)}
          className="grid size-8 shrink-0 cursor-pointer place-items-center rounded-full text-ink-soft hover:bg-ink/5 hover:text-ink disabled:opacity-50"
        >
          <X className="size-4" />
        </button>
      </div>
      <div className="flex gap-2">
        <Button size="sm" variant="accent" className="flex-1" isDisabled={updating} onPress={confirm}>
          <Download className={updating ? 'size-4 animate-bounce' : 'size-4'} />
          {updating ? 'در حال به‌روزرسانی…' : 'به‌روزرسانی'}
        </Button>
        <Button size="sm" variant="ghost" isDisabled={updating} onPress={() => toast.dismiss(toastId)}>
          بعداً
        </Button>
      </div>
    </div>
  );
};
