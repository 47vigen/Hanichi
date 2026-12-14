import {createFileRoute, Link} from '@tanstack/react-router';
import {AlertCircle, ArrowLeft, Brain, Cable, Cpu, Headphones, Palette, RefreshCw, User} from 'lucide-react';
import {useMemo} from 'react';
import {Tab, TabList, TabPanel, Tabs} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import {useGetAiCatalog, useGetAiSettings} from '@API/Proxy/endpoints/ai-settings/ai-settings';
import type {AiTierSetting} from '@API/Proxy/types';
import {ReaderSettingsControls} from '@Reader/components/ReaderSettingsPopover';

import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {PageTitle} from '@components/ui/PageTitle';
import {PageHeader} from '@components/widget/AppBar';
import {useAppearance} from '@libs/Appearance';

import {TIER_ORDER} from '../../constants';
import {McpSection} from '../Mcp/components/McpSection';
import {ProfileSettingsPanel} from '../Profile/components';
import {VoiceSettingsSection} from '../Voice/components/VoiceSettingsSection';
import {PersonaSection} from './components/PersonaSection';
import {TierCard} from './components/TierCard';

export const Route = createFileRoute('/_protected/_page/settings/models')({
  component: ModelsSettingsPage
});

export type SettingsTabKey = 'appearance' | 'models' | 'voice' | 'mcp' | 'profile';

export function SettingsContent({defaultTab = 'appearance'}: {defaultTab?: SettingsTabKey}) {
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
    <section className="flex flex-col gap-7 lg:gap-8">
      <PageHeader back={{to: '/', label: 'بازگشت به امروز'}} title="تنظیمات" />

      <PageTitle
        title="تنظیمات"
        subtitle="ظاهر برنامه و مدل‌های هوش مصنوعی را اینجا به سلیقه‌ی خودت تنظیم کن."
      />

      <Tabs defaultSelectedKey={defaultTab} className="flex flex-col gap-6">
        <TabList
          aria-label="بخش‌های تنظیمات"
          className="inline-flex w-fit flex-wrap items-center gap-1 rounded-full border border-line bg-surface p-1"
        >
          <Tab
            id="appearance"
            className={({isSelected, isFocusVisible}) =>
              cn(
                'inline-flex h-9 cursor-pointer items-center gap-2 rounded-full px-4 text-sm font-bold transition outline-none',
                isSelected ? 'bg-ink text-paper shadow-xs' : 'text-ink-soft hover:text-ink',
                isFocusVisible && 'ring-4 ring-accent/30'
              )
            }
          >
            <Palette className="size-4" />
            ظاهر
          </Tab>
          <Tab
            id="models"
            className={({isSelected, isFocusVisible}) =>
              cn(
                'inline-flex h-9 cursor-pointer items-center gap-2 rounded-full px-4 text-sm font-bold transition outline-none',
                isSelected ? 'bg-ink text-paper shadow-xs' : 'text-ink-soft hover:text-ink',
                isFocusVisible && 'ring-4 ring-accent/30'
              )
            }
          >
            <Cpu className="size-4" />
            مدل‌های هوش مصنوعی
          </Tab>
          <Tab
            id="voice"
            className={({isSelected, isFocusVisible}) =>
              cn(
                'inline-flex h-9 cursor-pointer items-center gap-2 rounded-full px-4 text-sm font-bold transition outline-none',
                isSelected ? 'bg-ink text-paper shadow-xs' : 'text-ink-soft hover:text-ink',
                isFocusVisible && 'ring-4 ring-accent/30'
              )
            }
          >
            <Headphones className="size-4" />
            صدا و پادکست
          </Tab>
          <Tab
            id="mcp"
            className={({isSelected, isFocusVisible}) =>
              cn(
                'inline-flex h-9 cursor-pointer items-center gap-2 rounded-full px-4 text-sm font-bold transition outline-none',
                isSelected ? 'bg-ink text-paper shadow-xs' : 'text-ink-soft hover:text-ink',
                isFocusVisible && 'ring-4 ring-accent/30'
              )
            }
          >
            <Cable className="size-4" />
            اتصال MCP
          </Tab>
          <Tab
            id="profile"
            className={({isSelected, isFocusVisible}) =>
              cn(
                'inline-flex h-9 cursor-pointer items-center gap-2 rounded-full px-4 text-sm font-bold transition outline-none',
                isSelected ? 'bg-ink text-paper shadow-xs' : 'text-ink-soft hover:text-ink',
                isFocusVisible && 'ring-4 ring-accent/30'
              )
            }
          >
            <User className="size-4" />
            پروفایل
          </Tab>
        </TabList>

        <TabPanel id="appearance" className="outline-none">
          <Card className="flex flex-col gap-5 p-6 sm:p-7">
            <div className="flex items-start gap-3">
              <span className="grid size-10 shrink-0 place-items-center rounded-2xl bg-accent-soft text-accent">
                <Palette className="size-5" />
              </span>
              <div>
                <h2 className="text-lg font-black text-ink">ظاهر</h2>
                <p className="mt-0.5 text-sm text-ink-soft">
                  رنگ صفحه، فونت و اندازه‌ی متن روی همه‌ی صفحات اعمال می‌شود؛ فاصله‌ی خطوط و پهنای ستون برای
                  متن‌های خواندنی است.
                </p>
              </div>
            </div>

            <ReaderSettingsControls
              settings={appearance}
              onUpdate={updateAppearance}
              className="grid gap-6 md:grid-cols-2 lg:grid-cols-3"
            />
          </Card>
        </TabPanel>

        <TabPanel id="models" className="flex flex-col gap-8 outline-none">
          <PersonaSection />

          <Card className="flex flex-wrap items-center justify-between gap-4 p-5 sm:p-6">
            <div className="flex items-start gap-3">
              <span className="grid size-10 shrink-0 place-items-center rounded-2xl bg-accent-soft text-accent">
                <Brain className="size-5" aria-hidden="true" />
              </span>
              <div className="flex flex-col gap-0.5">
                <h2 className="text-base font-black text-ink">حافظه‌ی من</h2>
                <p className="max-w-prose text-sm text-ink-soft">
                  ببین هنی چه چیزهایی از سبک یادگیری و هدف‌هایت در خاطر دارد؛ هر مورد را می‌توانی ویرایش، پین یا
                  حذف کنی.
                </p>
              </div>
            </div>

            <Link
              to="/memory"
              className="inline-flex h-10 shrink-0 items-center gap-1.5 rounded-full border border-line bg-paper/70 px-4 text-sm font-bold text-ink transition outline-none hover:border-ink/40 focus-visible:ring-4 focus-visible:ring-accent/30"
            >
              مدیریت حافظه
              <ArrowLeft className="size-4" />
            </Link>
          </Card>

          <hr className="border-line/80" />

          <section className="flex flex-col gap-5">
            <div className="flex flex-col gap-1">
              <h2 className="text-lg font-black text-ink">سطح‌های مدل هوش مصنوعی</h2>
              <p className="max-w-prose text-sm text-ink-soft">
                هنی‌چی برای هر نوع کار از یکی از سه سطح مدل استفاده می‌کند. می‌توانی با کلید پیش‌فرض سرور ادامه
                دهی یا کلید شخصی خودت را بگذاری.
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
        </TabPanel>

        <TabPanel id="voice" className="outline-none">
          <VoiceSettingsSection />
        </TabPanel>

        <TabPanel id="mcp" className="outline-none">
          <McpSection />
        </TabPanel>

        <TabPanel id="profile" className="outline-none">
          <ProfileSettingsPanel />
        </TabPanel>
      </Tabs>
    </section>
  );
}

function ModelsSettingsPage() {
  return <SettingsContent defaultTab="models" />;
}
