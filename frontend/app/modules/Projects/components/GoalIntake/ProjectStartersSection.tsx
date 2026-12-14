import {useQueryClient} from '@tanstack/react-query';
import {AlertCircle, RefreshCw, Sparkles, TrendingUp, Users} from 'lucide-react';
import {useEffect, useRef, useState} from 'react';
import {Button as AriaButton} from 'react-aria-components';
import {tv} from 'tailwind-variants';

import {
  getListProjectStartersQueryKey,
  listProjectStarters,
  useListProjectStarters
} from '@API/Proxy/endpoints/projects/projects';
import type {ProjectStarter} from '@API/Proxy/types';
import {getGroupErrorMessage} from '@Groups/utils';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Chip} from '@components/ui/Chip';
import {ApiError} from '@libs/Http';
import {toFaNumber} from '@utils/number';

const POLL_INTERVAL_MS = 4_000;
const MAX_POLL_DURATION_MS = 60_000;

const SKELETON_WIDTHS = ['w-28', 'w-36', 'w-24', 'w-40', 'w-32', 'w-28', 'w-36', 'w-24'] as const;

const personalChipVariants = tv({
  base: 'inline-flex max-w-full cursor-pointer items-start gap-2 rounded-2xl border px-3.5 py-2 text-start transition outline-none focus-visible:ring-4 focus-visible:ring-accent/30 disabled:cursor-not-allowed disabled:opacity-50',
  variants: {
    selected: {
      true: 'border-accent bg-accent-soft text-accent',
      false: 'border-line bg-surface text-ink hover:border-ink/40'
    }
  },
  defaultVariants: {
    selected: false
  }
});

export type ProjectStartersSectionProps = {
  selectedGoal: string;
  isDisabled: boolean;
  onSelectStarter: (starter: ProjectStarter) => void;
};

export const ProjectStartersSection = ({
  selectedGoal,
  isDisabled,
  onSelectStarter
}: ProjectStartersSectionProps) => {
  const queryClient = useQueryClient();
  const pollStartedAtRef = useRef<number | null>(null);
  const [timedOutSession, setTimedOutSession] = useState<string | null>(null);
  const [isManualRefreshing, setIsManualRefreshing] = useState(false);
  const [refreshError, setRefreshError] = useState<string | null>(null);

  const startersQuery = useListProjectStarters(undefined, {
    query: {
      retry: false,
      refetchInterval: (query) => {
        const res = query.state.data;
        const refreshing = res?.status === 200 && Boolean(res.data.refreshing);
        if (!refreshing) {
          pollStartedAtRef.current = null;
          return false;
        }
        if (pollStartedAtRef.current === null) {
          pollStartedAtRef.current = Date.now();
        }
        if (Date.now() - pollStartedAtRef.current >= MAX_POLL_DURATION_MS) {
          return false;
        }
        return POLL_INTERVAL_MS;
      }
    }
  });

  const payload = startersQuery.data?.status === 200 ? startersQuery.data.data : null;
  const items = payload?.items ?? [];
  const isRefreshing = Boolean(payload?.refreshing);
  const canRefresh = Boolean(payload?.canRefresh);
  const refreshSessionKey = payload?.generatedAt ?? 'initial';
  const pollTimedOut = isRefreshing && timedOutSession === refreshSessionKey;

  useEffect(() => {
    if (!isRefreshing) {
      pollStartedAtRef.current = null;
      return;
    }
    if (pollStartedAtRef.current === null) {
      pollStartedAtRef.current = Date.now();
    }
    const elapsed = Date.now() - pollStartedAtRef.current;
    const remaining = Math.max(0, MAX_POLL_DURATION_MS - elapsed);
    const timer = window.setTimeout(() => {
      setTimedOutSession(refreshSessionKey);
    }, remaining);
    return () => window.clearTimeout(timer);
  }, [isRefreshing, refreshSessionKey]);

  const handleRefresh = async () => {
    if (!canRefresh || isManualRefreshing || isDisabled) return;
    setRefreshError(null);
    setIsManualRefreshing(true);
    setTimedOutSession(null);
    pollStartedAtRef.current = Date.now();

    try {
      const res = await listProjectStarters({refresh: true});
      queryClient.setQueryData(getListProjectStartersQueryKey(), res);
    } catch (err) {
      pollStartedAtRef.current = null;
      if (err instanceof ApiError && err.status === 429) {
        setRefreshError('سقف مجاز درخواست پیشنهاد تازه برای امروز تکمیل شده است. فردا دوباره تلاش کن.');
      } else {
        setRefreshError(getGroupErrorMessage(err, 'دریافت پیشنهادهای تازه انجام نشد. دوباره تلاش کن.'));
      }
    } finally {
      setIsManualRefreshing(false);
    }
  };

  if (startersQuery.isPending) {
    return (
      <div className="flex flex-col gap-3" aria-busy="true" aria-label="در حال بارگذاری پیشنهادها">
        <div className="flex items-center justify-between gap-2">
          <p className="text-sm font-semibold text-ink-soft">یا از یکی از این نمونه‌ها شروع کن:</p>
        </div>
        <div className="flex flex-wrap gap-2">
          {SKELETON_WIDTHS.map((widthClass, index) => (
            <span
              key={index}
              className={`h-9 rounded-full border border-line/70 bg-surface/80 motion-safe:animate-pulse ${widthClass}`}
            />
          ))}
        </div>
      </div>
    );
  }

  if (startersQuery.isError && items.length === 0) {
    return null;
  }

  const personal = items.filter((item) => item.source === 'personal');
  const trending = items.filter((item) => item.source === 'trending');
  const defaults = items.filter((item) => item.source === 'default');
  const hasGroupedSections = personal.length > 0 || trending.length > 0;
  const trimmedSelected = selectedGoal.trim();

  if (items.length === 0 && !isRefreshing) {
    return null;
  }

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="text-sm font-semibold text-ink-soft">یا از یکی از این نمونه‌ها شروع کن:</p>

        <Button
          type="button"
          variant="ghost"
          size="sm"
          isDisabled={!canRefresh || isManualRefreshing || isRefreshing || isDisabled}
          onPress={() => void handleRefresh()}
          className="h-8 px-2.5 text-xs text-ink-soft hover:text-ink"
        >
          <RefreshCw
            className={
              isManualRefreshing || (isRefreshing && !pollTimedOut)
                ? 'size-3.5 motion-safe:animate-spin'
                : 'size-3.5'
            }
            aria-hidden="true"
          />
          پیشنهاد تازه
        </Button>
      </div>

      {isRefreshing && !pollTimedOut && (
        <p className="inline-flex items-center gap-1.5 text-xs font-medium text-ink-soft">
          <Sparkles className="size-3.5 text-accent motion-safe:animate-pulse" aria-hidden="true" />
          در حال ساختن پیشنهادهای مخصوص تو…
        </p>
      )}

      {refreshError && (
        <div
          role="alert"
          className="flex items-start gap-2 rounded-2xl border border-danger/20 bg-danger-soft px-3.5 py-2.5 text-xs font-medium text-danger"
        >
          <AlertCircle className="mt-0.5 size-3.5 shrink-0" aria-hidden="true" />
          <span>{refreshError}</span>
        </div>
      )}

      {personal.length > 0 && (
        <div className="flex flex-col gap-2">
          <p className="inline-flex items-center gap-1.5 text-xs font-bold text-ink">
            <Sparkles className="size-3.5 text-accent" aria-hidden="true" />
            پیشنهاد برای تو
          </p>
          <div className="flex flex-wrap gap-2">
            {personal.map((starter, index) => {
              const isSelected = trimmedSelected === starter.goal;
              return (
                <span key={`personal-${starter.goal}-${index}`} title={starter.reason ?? undefined}>
                  <AriaButton
                    type="button"
                    isDisabled={isDisabled}
                    onPress={() => onSelectStarter(starter)}
                    className={personalChipVariants({selected: isSelected})}
                  >
                    <span aria-hidden="true" className="mt-0.5 shrink-0 text-sm leading-none">
                      {starter.emoji}
                    </span>
                    <span className="flex min-w-0 flex-col gap-0.5">
                      <span className="text-sm leading-snug font-semibold">
                        <BidiText>{starter.label}</BidiText>
                      </span>
                      {starter.reason && (
                        <span
                          className={
                            isSelected
                              ? 'line-clamp-1 text-[11px] leading-snug font-medium text-accent/85'
                              : 'line-clamp-1 text-[11px] leading-snug font-normal text-ink-soft'
                          }
                        >
                          <BidiText>{starter.reason}</BidiText>
                        </span>
                      )}
                    </span>
                  </AriaButton>
                </span>
              );
            })}
          </div>
        </div>
      )}

      {trending.length > 0 && (
        <div className="flex flex-col gap-2">
          <p className="inline-flex items-center gap-1.5 text-xs font-bold text-ink">
            <TrendingUp className="size-3.5 text-accent" aria-hidden="true" />
            محبوب در گروه‌ها
          </p>
          <div className="flex flex-wrap gap-2">
            {trending.map((starter, index) => {
              const isSelected = trimmedSelected === starter.goal;
              return (
                <Chip
                  key={`trending-${starter.teamId ?? starter.goal}-${index}`}
                  variant={isSelected ? 'selected' : 'subtle'}
                  isDisabled={isDisabled}
                  onPress={() => onSelectStarter(starter)}
                >
                  <span aria-hidden="true">{starter.emoji}</span>
                  <span>
                    <BidiText>{starter.label}</BidiText>
                  </span>
                  {starter.memberCount != null && starter.memberCount > 0 && (
                    <span
                      className={
                        isSelected
                          ? 'inline-flex items-center gap-0.5 text-[11px] font-medium text-accent/85'
                          : 'inline-flex items-center gap-0.5 text-[11px] font-medium text-ink-soft'
                      }
                    >
                      <Users className="size-3" aria-hidden="true" />
                      {toFaNumber(starter.memberCount)}
                    </span>
                  )}
                </Chip>
              );
            })}
          </div>
        </div>
      )}

      {defaults.length > 0 && (
        <div className="flex flex-col gap-2">
          {hasGroupedSections && <p className="text-xs font-bold text-ink-soft">نمونه‌های آماده</p>}
          <div className="flex flex-wrap gap-2">
            {defaults.map((starter, index) => {
              const isSelected = trimmedSelected === starter.goal;
              return (
                <Chip
                  key={`default-${starter.goal}-${index}`}
                  variant={isSelected ? 'selected' : 'subtle'}
                  isDisabled={isDisabled}
                  onPress={() => onSelectStarter(starter)}
                >
                  <span aria-hidden="true">{starter.emoji}</span>
                  <span>
                    <BidiText>{starter.label}</BidiText>
                  </span>
                </Chip>
              );
            })}
          </div>
        </div>
      )}
    </div>
  );
};
