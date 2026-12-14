import {createFileRoute} from '@tanstack/react-router';
import {AlertCircle, RefreshCw} from 'lucide-react';
import {useMemo} from 'react';

import {useGetAiCatalog, useGetAiSettings} from '@API/Proxy/endpoints/ai-settings/ai-settings';
import type {AiTierSetting} from '@API/Proxy/types';

import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';

import {TIER_ORDER} from '../../constants';
import {TierCard} from './components/TierCard';

export const Route = createFileRoute('/_protected/_page/settings/models')({
  component: ModelsSettingsPage
});

function ModelsSettingsPage() {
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
    <section className="mx-auto flex max-w-3xl flex-col gap-8">
      <div>
        <h1 className="text-3xl font-black tracking-tight sm:text-4xl">مدل‌های هوش مصنوعی</h1>
        <p className="mt-2 max-w-prose text-ink-soft">
          هنی‌چیشی برای هر نوع کار از یکی از سه سطح مدل استفاده می‌کند. می‌توانی با کلید پیش‌فرض سرور ادامه دهی یا
          کلید شخصی خودت را بگذاری.
        </p>
      </div>

      {isLoading && (
        <div className="flex flex-col gap-4">
          {TIER_ORDER.map((tier) => (
            <Card key={tier} className="h-48 animate-pulse bg-surface/70" />
          ))}
        </div>
      )}

      {!isLoading && error && (
        <Card className="flex flex-col items-start gap-4 p-6">
          <div className="flex items-center gap-2 text-danger">
            <AlertCircle className="size-5 shrink-0" />
            <h2 className="font-bold">دریافت تنظیمات انجام نشد</h2>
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
        <div className="flex flex-col gap-5">
          {orderedTiers.map((setting) => (
            <TierCard key={setting.tier} setting={setting} providers={providers} />
          ))}
        </div>
      )}
    </section>
  );
}
