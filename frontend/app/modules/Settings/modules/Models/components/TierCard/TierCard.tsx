import {useQueryClient} from '@tanstack/react-query';
import {AlertCircle, CheckCircle2, KeyRound, Pencil, PlugZap, RotateCcw} from 'lucide-react';
import {useState} from 'react';

import {getGetAiSettingsQueryKey, useTestAiTier} from '@API/Proxy/endpoints/ai-settings/ai-settings';
import type {AiCatalogProvider, AiTestResult, AiTierSetting} from '@API/Proxy/types';
import {SOURCE_META, TIER_META} from '@Settings/constants';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {ProgressBar} from '@components/ui/ProgressBar';
import {toFaNumber} from '@utils/number';

import {ResetTierDialog} from '../ResetTierDialog';
import {TierEditDialog} from '../TierEditDialog';

type TierCardProps = {
  setting: AiTierSetting;
  providers: AiCatalogProvider[];
};

type TestFeedback =
  | {kind: 'result'; result: AiTestResult}
  | {kind: 'error'; message: string; isQuota: boolean};

export const TierCard = ({setting, providers}: TierCardProps) => {
  const queryClient = useQueryClient();
  const [isEditOpen, setIsEditOpen] = useState(false);
  const [isResetOpen, setIsResetOpen] = useState(false);
  const [feedback, setFeedback] = useState<TestFeedback | null>(null);

  const testMutation = useTestAiTier({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 200) {
          setFeedback({kind: 'result', result: res.data});
        }
      },
      onError: (error) => {
        setFeedback({
          kind: 'error',
          message: error.message,
          isQuota: error.status === 429
        });
      },
      onSettled: () => {
        // Testing with the server default key consumes 1 request from daily quota.
        void queryClient.invalidateQueries({queryKey: getGetAiSettingsQueryKey()});
      }
    }
  });

  const tierMeta = TIER_META[setting.tier];
  const sourceMeta = SOURCE_META[setting.source];
  const providerName = providers.find((p) => p.id === setting.provider)?.name ?? setting.provider ?? '—';

  const quota = setting.source === 'default' ? setting.quota : undefined;
  const isQuotaFull = Boolean(quota && quota.dailyLimit > 0 && quota.usedToday >= quota.dailyLimit);

  return (
    <>
      <Card className="flex h-full flex-col gap-5 p-6">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div className="min-w-0 flex-1">
            <div className="flex flex-wrap items-center gap-2.5">
              <h2 className="text-xl font-bold text-ink">{tierMeta.title}</h2>
              <Badge variant={sourceMeta.variant}>{sourceMeta.label}</Badge>
            </div>
            <p className="mt-1.5 text-sm text-ink-soft">{tierMeta.description}</p>
          </div>
        </div>

        <div className="grid gap-3 rounded-2xl bg-paper/70 p-4 text-sm sm:grid-cols-2 xl:grid-cols-1">
          <div className="flex flex-col gap-0.5">
            <span className="text-xs font-semibold text-ink-soft">سرویس‌دهنده</span>
            <span className="font-bold text-ink">
              {setting.source === 'none' ? 'تنظیم نشده' : <BidiText>{providerName}</BidiText>}
            </span>
          </div>

          <div className="flex flex-col gap-0.5">
            <span className="text-xs font-semibold text-ink-soft">مدل</span>
            {setting.model ? (
              <span
                dir="ltr"
                className="truncate text-start font-mono text-xs font-semibold text-ink sm:text-sm"
              >
                {setting.model}
              </span>
            ) : (
              <span className="text-ink-soft">—</span>
            )}
          </div>

          {setting.keyHint && (
            <div className="flex flex-col gap-0.5">
              <span className="text-xs font-semibold text-ink-soft">کلید API</span>
              <span className="inline-flex items-center gap-1.5 font-mono text-xs font-semibold text-ink">
                <KeyRound className="size-3.5 text-ink-soft" />
                <span dir="ltr">{setting.keyHint}</span>
              </span>
            </div>
          )}

          {setting.baseUrl && (
            <div className="flex flex-col gap-0.5">
              <span className="text-xs font-semibold text-ink-soft">آدرس سرور</span>
              <span dir="ltr" className="truncate text-start font-mono text-xs text-ink-soft">
                {setting.baseUrl}
              </span>
            </div>
          )}
        </div>

        {quota && (
          <ProgressBar
            label="سهمیه‌ی روزانه‌ی رایگان"
            valueLabel={`${toFaNumber(quota.usedToday)} از ${toFaNumber(quota.dailyLimit)} درخواست`}
            value={Math.min(quota.usedToday, quota.dailyLimit)}
            maxValue={Math.max(1, quota.dailyLimit)}
            size="sm"
            tone={isQuotaFull ? 'danger' : 'accent'}
          />
        )}

        {feedback && (
          <div
            role="status"
            className={
              feedback.kind === 'result' && feedback.result.ok
                ? 'flex items-start gap-2.5 rounded-2xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900'
                : 'flex items-start gap-2.5 rounded-2xl border border-danger/20 bg-red-50 px-4 py-3 text-sm text-danger'
            }
          >
            {feedback.kind === 'result' && feedback.result.ok ? (
              <CheckCircle2 className="mt-0.5 size-4 shrink-0 text-emerald-700" />
            ) : (
              <AlertCircle className="mt-0.5 size-4 shrink-0 text-danger" />
            )}
            <div className="flex min-w-0 flex-1 flex-col gap-0.5">
              {feedback.kind === 'result' ? (
                <>
                  <span className="font-bold">
                    {feedback.result.ok ? 'اتصال برقرار شد' : 'اتصال برقرار نشد'} ·{' '}
                    {toFaNumber(feedback.result.latencyMs)} میلی‌ثانیه
                  </span>
                  {feedback.result.message && <p className="text-xs opacity-90">{feedback.result.message}</p>}
                </>
              ) : (
                <>
                  <span className="font-bold">
                    {feedback.isQuota ? 'سهمیه‌ی امروز تمام شده' : 'خطا در تست اتصال'}
                  </span>
                  <p className="text-xs opacity-90">{feedback.message}</p>
                </>
              )}
            </div>
          </div>
        )}

        <div className="mt-auto flex flex-wrap items-center gap-2 pt-1">
          <Button type="button" variant="primary" size="sm" onPress={() => setIsEditOpen(true)}>
            <Pencil className="size-3.5" />
            ویرایش
          </Button>

          <Button
            type="button"
            variant="outline"
            size="sm"
            isDisabled={setting.source === 'none'}
            isPending={testMutation.isPending}
            onPress={() => {
              setFeedback(null);
              testMutation.mutate({tier: setting.tier});
            }}
          >
            <PlugZap className="size-3.5" />
            تست اتصال
          </Button>

          {setting.source === 'user' && (
            <Button type="button" variant="ghost" size="sm" onPress={() => setIsResetOpen(true)}>
              <RotateCcw className="size-3.5" />
              استفاده از پیش‌فرض
            </Button>
          )}
        </div>
      </Card>

      <TierEditDialog
        setting={setting}
        providers={providers}
        isOpen={isEditOpen}
        onOpenChange={setIsEditOpen}
        onSaved={() => setFeedback(null)}
      />

      <ResetTierDialog
        tier={setting.tier}
        isOpen={isResetOpen}
        onOpenChange={setIsResetOpen}
        onReset={() => setFeedback(null)}
      />
    </>
  );
};
