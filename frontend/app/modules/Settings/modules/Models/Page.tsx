import {createFileRoute} from '@tanstack/react-router';
import {AlertCircle, Palette, RefreshCw} from 'lucide-react';
import {useMemo} from 'react';

import {useGetAiCatalog, useGetAiSettings} from '@API/Proxy/endpoints/ai-settings/ai-settings';
import type {AiTierSetting} from '@API/Proxy/types';
import {ReaderSettingsControls} from '@Reader/components/ReaderSettingsPopover';

import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {useAppearance} from '@libs/Appearance';

import {TIER_ORDER} from '../../constants';
import {TierCard} from './components/TierCard';

export const Route = createFileRoute('/_protected/_page/settings/models')({
  component: ModelsSettingsPage
});

function ModelsSettingsPage() {
  const {settings: appearance, updateSettings: updateAppearance} = useAppearance();
  const settingsQuery = useGetAiSettings();
  const catalogQuery = useGetAiCatalog({query: {staleTime: 10 * 60_000}});

  const providers = useMemo(
    () => (catalogQuery.data?.status === 200 ? catalogQuery.data.data.providers : []),
    [catalogQuery.data]
  );

  const orderedTiers = useMemo<AiTierSetting[]>(() => {
    if (settingsQuery.data?.status !== 200) return [];
    const byTier = new Map(settingsQuery.data.data.tiers.map((item) => [item.tier, item]));
    return TIER_ORDER.map((tier) => byTier.get(tier)).filter((item): item is AiTierSetting => Boolean(item));
  }, [settingsQuery.data]);

  const isLoading = settingsQuery.isPending || catalogQuery.isPending;
  const error = settingsQuery.error ?? catalogQuery.error;

  return (
    <div className="flex flex-col gap-12">
      <section className="flex flex-col gap-6" aria-labelledby="settings-appearance-heading">
        <div>
          <h1 id="settings-appearance-heading" className="text-3xl font-black tracking-tight sm:text-4xl">
            تنظیمات
          </h1>
          <p className="mt-2 max-w-prose text-ink-soft">
            ظاهر برنامه و مدل‌های هوش مصنوعی را اینجا به سلیقه‌ی خودت تنظیم کن.
          </p>
        </div>

        <Card className="flex flex-col gap-5 p-6 sm:p-7">
          <div className="flex items-start gap-3">
            <span className="grid size-10 shrink-0 place-items-center rounded-2xl bg-accent-soft text-accent">
              <Palette className="size-5" />
            </span>
            <div>
              <h2 className="text-lg font-black text-ink">ظاهر</h2>
              <p className="mt-0.5 text-sm text-ink-soft">
                رنگ صفحه، فونت و اندازه‌ی متن روی همه‌ی صفحات اعمال می‌شود؛ فاصله‌ی خطوط و پهنای ستون برای متن‌های
                خواندنی است.
              </p>
            </div>
          </div>

          <ReaderSettingsControls
            settings={appearance}
            onUpdate={updateAppearance}
            className="grid gap-6 md:grid-cols-2 lg:grid-cols-3"
          />
        </Card>
      </section>

      <section className="flex flex-col gap-6" aria-labelledby="settings-models-heading">
        <div>
          <h2 id="settings-models-heading" className="text-2xl font-black tracking-tight sm:text-3xl">
            مدل‌های هوش مصنوعی
          </h2>
          <p className="mt-2 max-w-prose text-ink-soft">
            هنی‌چیشی برای هر نوع کار از یکی از سه سطح مدل استفاده می‌کند. می‌توانی با کلید پیش‌فرض سرور ادامه دهی
            یا کلید شخصی خودت را بگذاری.
          </p>
        </div>

        {isLoading && (
          <div className="grid gap-5 xl:grid-cols-3">
            {TIER_ORDER.map((tier) => (
              <Card key={tier} className="h-48 animate-pulse bg-surface/70" />
            ))}
          </div>
        )}

        {!isLoading && error && (
          <Card className="flex flex-col items-start gap-4 p-6">
            <div className="flex items-center gap-2 text-danger">
              <AlertCircle className="size-5 shrink-0" />
              <h3 className="font-bold">دریافت تنظیمات انجام نشد</h3>
            </div>
            <p className="text-sm text-ink-soft">{error.message}</p>
            <Button
              type="button"
              variant="outline"
              size="sm"
              onPress={() => {
                void settingsQuery.refetch();
                void catalogQuery.refetch();
              }}
            >
              <RefreshCw className="size-3.5" />
              تلاش دوباره
            </Button>
          </Card>
        )}

        {!isLoading && !error && (
          <div className="grid gap-5 xl:grid-cols-3">
            {orderedTiers.map((setting) => (
              <TierCard key={setting.tier} setting={setting} providers={providers} />
            ))}
          </div>
        )}
      </section>
    </div>
  );
}
