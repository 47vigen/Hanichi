import {Link} from '@tanstack/react-router';
import {AlertCircle, Award, Calendar, Lock, RefreshCw, Share2, Sparkles} from 'lucide-react';
import {useMemo, useState} from 'react';
import {cn} from 'tailwind-variants';

import {useListBadges} from '@API/Proxy/endpoints/progress/progress';
import type {Badge as LearnerBadge, BadgeCategory} from '@API/Proxy/types';

import {Badge} from '@components/ui/Badge';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Dialog} from '@components/ui/Dialog';
import {ProgressBar} from '@components/ui/ProgressBar';
import {formatJalaliDateFa, getUserTimeZone} from '@utils/date';
import {toFaNumber} from '@utils/number';

type BadgeFilterKey = 'all' | 'unlocked' | BadgeCategory;

const BADGE_FILTER_OPTIONS: ReadonlyArray<{key: BadgeFilterKey; label: string}> = [
  {key: 'all', label: 'همه'},
  {key: 'unlocked', label: 'بازشده‌ها'},
  {key: 'milestone', label: 'مسیر'},
  {key: 'speed', label: 'سرعت'},
  {key: 'streak', label: 'استمرار'},
  {key: 'practice', label: 'تمرین'},
  {key: 'mastery', label: 'تسلط'},
  {key: 'surprise', label: 'رازآلود'}
];

const BADGE_CATEGORY_LABELS: Record<BadgeCategory, string> = {
  milestone: 'مسیر',
  speed: 'سرعت',
  streak: 'استمرار',
  practice: 'تمرین',
  mastery: 'تسلط',
  surprise: 'رازآلود'
};

export type BadgesSectionProps = {
  tz?: string;
};

export const BadgesSection = ({tz}: BadgesSectionProps) => {
  const effectiveTz = useMemo(() => tz ?? getUserTimeZone(), [tz]);
  const [filter, setFilter] = useState<BadgeFilterKey>('all');
  const [selectedBadge, setSelectedBadge] = useState<LearnerBadge | null>(null);

  const badgesQuery = useListBadges({tz: effectiveTz});
  const data = badgesQuery.data?.status === 200 ? badgesQuery.data.data : undefined;

  const filteredBadges = useMemo(() => {
    const badges = data?.badges ?? [];
    if (filter === 'all') return badges;
    if (filter === 'unlocked') return badges.filter((item) => item.unlocked);
    return badges.filter((item) => item.category === filter);
  }, [data, filter]);

  const unlockedCount = data?.unlockedCount ?? 0;
  const totalCount = data?.totalCount ?? 20;

  return (
    <Card className="flex flex-col gap-5 p-6">
      {/* Header */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-2.5">
          <span className="grid size-9 shrink-0 place-items-center rounded-2xl bg-accent-soft text-accent">
            <Award className="size-5" aria-hidden="true" />
          </span>
          <h2 className="text-base font-black text-ink">نشان‌ها و دستاوردها</h2>
          {data && (
            <Badge variant={unlockedCount > 0 ? 'accent' : 'neutral'}>
              {toFaNumber(unlockedCount)} از {toFaNumber(totalCount)} نشان باز شده
            </Badge>
          )}
        </div>

        <Link
          to="/settings/profile"
          className="inline-flex h-8 shrink-0 items-center gap-1.5 rounded-full border border-line bg-paper/70 px-3 text-xs font-bold text-ink-soft transition outline-none hover:border-ink/30 hover:text-ink focus-visible:ring-4 focus-visible:ring-accent/30"
        >
          <Share2 className="size-3.5 text-accent" aria-hidden="true" />
          اشتراک پروفایل
        </Link>
      </div>

      {/* Category filter pills */}
      <div role="group" aria-label="فیلتر دسته‌بندی نشان‌ها" className="flex flex-wrap items-center gap-1.5">
        {BADGE_FILTER_OPTIONS.map((opt) => {
          const isSelected = filter === opt.key;
          return (
            <button
              key={opt.key}
              type="button"
              aria-pressed={isSelected}
              onClick={() => setFilter(opt.key)}
              className={cn(
                'h-8 cursor-pointer rounded-full border px-3 text-xs font-bold transition outline-none focus-visible:ring-2 focus-visible:ring-accent/40',
                isSelected
                  ? 'border-ink bg-ink text-paper shadow-xs'
                  : 'border-line bg-paper/70 text-ink-soft hover:border-ink/30 hover:text-ink'
              )}
            >
              {opt.label}
            </button>
          );
        })}
      </div>

      {/* Loading */}
      {badgesQuery.isPending && (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5">
          {Array.from({length: 10}).map((_, index) => (
            <div key={index} className="h-52 animate-pulse rounded-2xl border border-line bg-paper/60" />
          ))}
        </div>
      )}

      {/* Error */}
      {!badgesQuery.isPending && badgesQuery.error && (
        <div className="flex flex-col items-start gap-3 rounded-2xl border border-danger/20 bg-danger-soft/60 p-4">
          <div className="flex items-center gap-2 text-danger">
            <AlertCircle className="size-4 shrink-0" />
            <span className="text-sm font-bold">دریافت نشان‌ها انجام نشد</span>
          </div>
          <p className="text-xs text-ink-soft">{badgesQuery.error.message}</p>
          <Button type="button" variant="outline" size="sm" onPress={() => void badgesQuery.refetch()}>
            <RefreshCw className="size-3.5" />
            تلاش دوباره
          </Button>
        </div>
      )}

      {/* Empty filter state */}
      {!badgesQuery.isPending && !badgesQuery.error && filteredBadges.length === 0 && (
        <p className="py-8 text-center text-sm text-ink-soft">
          {filter === 'unlocked'
            ? 'هنوز نشانی باز نکرده‌ای — با ادامه‌ی مطالعه اولین نشانت را بگیر!'
            : 'در این دسته نشانی وجود ندارد.'}
        </p>
      )}

      {/* Badges grid */}
      {!badgesQuery.isPending && !badgesQuery.error && filteredBadges.length > 0 && (
        <div className="grid grid-cols-2 gap-3.5 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5">
          {filteredBadges.map((badge) => {
            const isLockedSecret = badge.secret && !badge.unlocked;
            const unlockedDateFa = badge.unlockedAt ? formatJalaliDateFa(badge.unlockedAt) : null;
            const hasProgress =
              !badge.unlocked && !badge.secret && badge.progressTarget != null && badge.progressTarget > 0;
            const progressCurrent = Math.min(badge.progressCurrent ?? 0, badge.progressTarget ?? 0);

            if (badge.unlocked) {
              return (
                <button
                  key={badge.key}
                  type="button"
                  onClick={() => setSelectedBadge(badge)}
                  className={cn(
                    'group relative flex cursor-pointer flex-col items-center gap-3 rounded-2xl border border-accent/35 p-4 text-center transition outline-none',
                    'bg-gradient-to-b from-accent-soft/25 via-surface to-surface ring-1 ring-accent/15',
                    'hover:-translate-y-0.5 hover:border-accent/60 hover:shadow-md focus-visible:ring-4 focus-visible:ring-accent/30'
                  )}
                >
                  <div className="relative flex items-center justify-center">
                    <span
                      aria-hidden="true"
                      className="pointer-events-none absolute inset-1 rounded-full bg-accent/15 blur-lg transition group-hover:bg-accent/25"
                    />
                    <img
                      src={badge.imageUrl}
                      alt={badge.title}
                      loading="lazy"
                      className="relative size-20 object-contain drop-shadow-xs transition duration-200 group-hover:scale-105 sm:size-24"
                    />
                  </div>

                  <div className="flex flex-col items-center gap-1">
                    <h3 className="text-sm font-black text-ink">{badge.title}</h3>
                    <p className="line-clamp-2 text-xs leading-relaxed text-ink-soft">{badge.description}</p>
                  </div>

                  {unlockedDateFa && (
                    <span className="mt-auto inline-flex items-center gap-1 rounded-full bg-accent-soft/70 px-2.5 py-0.5 text-[11px] font-bold text-accent">
                      <Calendar className="size-3" aria-hidden="true" />
                      {unlockedDateFa}
                    </span>
                  )}
                </button>
              );
            }

            if (isLockedSecret) {
              return (
                <div
                  key={badge.key}
                  className="relative flex flex-col items-center gap-3 rounded-2xl border border-dashed border-line bg-paper/65 p-4 text-center backdrop-blur-xs"
                >
                  <div className="relative flex items-center justify-center">
                    <img
                      src={badge.imageUrl || '/badges/mystery_locked.svg'}
                      alt="نشان رازآلود"
                      loading="lazy"
                      className="size-20 object-contain opacity-80 sm:size-24"
                    />
                  </div>

                  <div className="flex flex-col items-center gap-1.5">
                    <Badge variant="neutral" className="gap-1">
                      <Sparkles className="size-3" aria-hidden="true" />
                      نشان رازآلود
                    </Badge>
                    <p className="text-xs leading-relaxed text-ink-soft">با ادامه‌ی مسیر کشفش می‌کنی</p>
                  </div>
                </div>
              );
            }

            return (
              <div
                key={badge.key}
                className="relative flex flex-col items-center gap-3 rounded-2xl border border-line bg-paper/45 p-4 text-center"
              >
                <span
                  aria-label="قفل"
                  className="absolute top-2.5 end-2.5 grid size-6 place-items-center rounded-full bg-paper text-ink-soft/75 ring-1 ring-line"
                >
                  <Lock className="size-3" aria-hidden="true" />
                </span>

                <img
                  src={badge.imageUrl}
                  alt={badge.title}
                  loading="lazy"
                  className="size-20 object-contain grayscale opacity-65 sm:size-24"
                />

                <div className="flex flex-col items-center gap-1">
                  <h3 className="text-sm font-bold text-ink/80">{badge.title}</h3>
                  <p className="line-clamp-2 text-xs leading-relaxed text-ink-soft">{badge.description}</p>
                </div>

                {hasProgress && badge.progressTarget != null && (
                  <div className="mt-auto flex w-full flex-col gap-1 pt-1">
                    <ProgressBar
                      aria-label={badge.title}
                      value={progressCurrent}
                      maxValue={badge.progressTarget}
                      size="xs"
                      tone="ink"
                    />
                    <span className="text-[11px] font-bold text-ink-soft">
                      {toFaNumber(progressCurrent)} از {toFaNumber(badge.progressTarget)}
                    </span>
                  </div>
                )}
              </div>
            );
          })}
        </div>
      )}

      {/* Unlocked badge detail preview dialog */}
      <Dialog
        isOpen={Boolean(selectedBadge)}
        onOpenChange={(open) => {
          if (!open) setSelectedBadge(null);
        }}
        title={selectedBadge?.title ?? ''}
        className="max-w-md"
      >
        {selectedBadge && (
          <div className="flex flex-col items-center gap-5 pt-1 text-center">
            <div className="relative flex items-center justify-center py-2">
              <span
                aria-hidden="true"
                className="pointer-events-none absolute inset-0 rounded-full bg-accent/20 blur-2xl"
              />
              <img
                src={selectedBadge.imageUrl}
                alt={selectedBadge.title}
                className="relative size-40 object-contain drop-shadow-sm"
              />
            </div>

            <div className="flex flex-col items-center gap-2">
              <div className="flex flex-wrap items-center justify-center gap-2">
                <Badge variant="accent">{BADGE_CATEGORY_LABELS[selectedBadge.category]}</Badge>
                {selectedBadge.secret && <Badge variant="neutral">نشان رازآلود</Badge>}
              </div>
              <p className="max-w-sm text-sm leading-relaxed text-ink-soft">{selectedBadge.description}</p>
            </div>

            {selectedBadge.unlockedAt && (
              <div className="inline-flex items-center gap-1.5 rounded-full border border-line bg-paper px-3.5 py-1.5 text-xs font-bold text-ink-soft">
                <Calendar className="size-3.5 text-accent" aria-hidden="true" />
                <span>تاریخ دریافت: {formatJalaliDateFa(selectedBadge.unlockedAt)}</span>
              </div>
            )}

            <Button type="button" variant="primary" block onPress={() => setSelectedBadge(null)}>
              بستن
            </Button>
          </div>
        )}
      </Dialog>
    </Card>
  );
};
