import {Download, Smartphone} from 'lucide-react';
import {useState} from 'react';
import {toast} from 'sonner';

import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {APP_VERSION, BUILD_ID, formatVersionFa, useInstallPrompt} from '@libs/Pwa';

/** App version and «install as app» (PWA) in settings. */
export const AppInstallCard = () => {
  const {installed, canPrompt, iosHint, install} = useInstallPrompt();
  const [busy, setBusy] = useState(false);

  const onInstall = async () => {
    setBusy(true);
    try {
      if (await install()) toast.success('هنی‌چی نصب شد');
    } finally {
      setBusy(false);
    }
  };

  return (
    <Card className="flex flex-col gap-4 p-6 sm:flex-row sm:items-center sm:p-7">
      <div className="flex flex-1 items-start gap-3">
        <span className="grid size-10 shrink-0 place-items-center rounded-2xl bg-accent-soft text-accent">
          <Smartphone className="size-5" />
        </span>
        <div className="min-w-0">
          <h2 className="text-lg font-black text-ink">اپ هنی‌چی</h2>
          <p className="mt-0.5 text-sm text-ink-soft">
            {installed
              ? 'هنی‌چی روی این دستگاه نصب است و به‌روزرسانی‌ها خودکار بررسی می‌شوند.'
              : iosHint
                ? 'در سافاری دکمهٔ «اشتراک‌گذاری» و بعد «افزودن به صفحهٔ اصلی» را بزن تا هنی‌چی مثل یک اپ نصب شود.'
                : 'هنی‌چی را مثل یک اپ نصب کن: با آیکون خودش، تمام‌صفحه و سریع‌تر باز می‌شود.'}
          </p>
          <p className="mt-2 text-xs text-ink-soft" title={BUILD_ID}>
            نسخهٔ {formatVersionFa(APP_VERSION)}
          </p>
        </div>
      </div>
      {canPrompt && (
        <Button
          variant="accent"
          size="sm"
          isDisabled={busy}
          onPress={onInstall}
          className="self-start sm:self-center"
        >
          <Download className="size-4" />
          نصب اپ
        </Button>
      )}
    </Card>
  );
};
