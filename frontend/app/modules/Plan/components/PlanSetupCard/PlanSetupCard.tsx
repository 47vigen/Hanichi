import {keepPreviousData, useQueryClient} from '@tanstack/react-query';
import {AlertTriangle, Calendar, CheckCircle2, Clock, Loader2, Map as MapIcon, Sparkles} from 'lucide-react';
import {useMemo, useState} from 'react';
import {cn} from 'tailwind-variants';

import {getGetPlanQueryKey, useCreatePlan, useGetPlanFeasibility} from '@API/Proxy/endpoints/plan/plan';
import {getGetProjectQueryKey, getListProjectsQueryKey} from '@API/Proxy/endpoints/projects/projects';
import {getGetTodayQueryKey} from '@API/Proxy/endpoints/today/today';
import type {FeasibilityStatus, Plan, ScopeMode} from '@API/Proxy/types';
import {PlanErrorAlert} from '@Plan/components/PlanErrorAlert';

import {Badge} from '@components/ui/Badge';
import {Button} from '@components/ui/Button';
import {Chip} from '@components/ui/Chip';
import {ApiError} from '@libs/Http';
import {formatJalaliDateFa, getUserTimeZone, toLocalIsoDate} from '@utils/date';
import {toFaNumber} from '@utils/number';

const DAILY_PRESETS = [15, 30, 45, 60, 90, 120, 180] as const;
const DAYS_PER_WEEK = [3, 4, 5, 6, 7] as const;
const WEEK_SHORTCUTS = [2, 4, 8, 12] as const;

const formatHoursFa = (minutes: number): string => {
  if (minutes < 60) return `${toFaNumber(minutes)} دقیقه`;
  const hrs = Math.round((minutes / 60) * 10) / 10;
  return `${toFaNumber(hrs)} ساعت`;
};

const computeDateDefaults = () => {
  const today = new Date();
  const addDays = (days: number): string => {
    const d = new Date(today.getFullYear(), today.getMonth(), today.getDate() + days);
    return toLocalIsoDate(d);
  };
  return {
    todayIso: toLocalIsoDate(today),
    defaultTargetIso: addDays(56),
    weekShortcuts: WEEK_SHORTCUTS.map((wks) => ({wks, iso: addDays(wks * 7)}))
  };
};

const STATUS_META: Record<
  FeasibilityStatus,
  {label: string; tone: string; badge: 'accent' | 'success' | 'danger' | 'neutral'}
> = {
  open_ended: {
    label: 'بدون محدودیت تاریخ',
    tone: 'border-line bg-paper/60',
    badge: 'neutral'
  },
  comfortable: {
    label: 'زمان کافی و آسوده',
    tone: 'border-success/25 bg-success/5',
    badge: 'success'
  },
  realistic: {
    label: 'متعادل و واقع‌بینانه',
    tone: 'border-success/25 bg-success/5',
    badge: 'success'
  },
  tight: {
    label: 'زمان فشرده است',
    tone: 'border-accent/35 bg-accent-soft/35',
    badge: 'accent'
  },
  unrealistic: {
    label: 'زمان برای کل مطالب کافی نیست',
    tone: 'border-danger/30 bg-red-50/70',
    badge: 'danger'
  }
};

const SCOPE_OPTIONS: Array<{value: ScopeMode; title: string; hint: string}> = [
  {
    value: 'full',
    title: 'پوشش کامل همهٔ سرفصل‌ها',
    hint: 'همهٔ فازها و مفاهیم با عمق کامل در برنامه می‌آیند.'
  },
  {
    value: 'core_first',
    title: 'تمرکز روی هستهٔ اصلی',
    hint: 'مهم‌ترین مباحث در زمان موجود جا می‌گیرند و بقیه شفاف در بخش «بعداً» می‌مانند.'
  },
  {
    value: 'overview',
    title: 'مرور کلی همهٔ فازها',
    hint: 'همهٔ فازها پوشش داده می‌شوند اما با درس‌ها و تمرین‌های فشرده‌تر.'
  },
  {
    value: 'deepen',
    title: 'عمیق‌تر + تمرین و پروژهٔ بیشتر',
    hint: 'از زمان اضافه برای پروژه‌های عملی و تمرین‌های عمیق‌تر استفاده می‌شود.'
  }
];

export type PlanSetupCardProps = {
  projectId: string;
  initialDailyMinutes?: number | null;
  initialStudyDaysPerWeek?: number | null;
  initialTargetDate?: string | null;
  isRebuild?: boolean;
  completedSteps?: number;
  compact?: boolean;
  onCreated?: (plan: Plan) => void;
  onCancel?: () => void;
};

export const PlanSetupCard = ({
  projectId,
  initialDailyMinutes,
  initialStudyDaysPerWeek,
  initialTargetDate,
  isRebuild = false,
  completedSteps = 0,
  compact = false,
  onCreated,
  onCancel
}: PlanSetupCardProps) => {
  const queryClient = useQueryClient();
  const tz = useMemo(() => getUserTimeZone(), []);
  const [dateDefaults] = useState(computeDateDefaults);

  const [dailyMinutesOverride, setDailyMinutesOverride] = useState<number | null>(null);
  const [studyDaysOverride, setStudyDaysOverride] = useState<number | null>(null);
  const [hasTargetDateOverride, setHasTargetDateOverride] = useState<boolean | null>(null);
  const [targetDateOverride, setTargetDateOverride] = useState<string | null>(null);
  const [scopeModeOverride, setScopeModeOverride] = useState<ScopeMode | null>(null);
  const [error, setError] = useState<unknown>(null);

  const feasibilityParams = useMemo(
    () => ({
      dailyMinutes: dailyMinutesOverride ?? initialDailyMinutes ?? undefined,
      studyDaysPerWeek: studyDaysOverride ?? initialStudyDaysPerWeek ?? undefined,
      targetDate:
        hasTargetDateOverride === false ? undefined : (targetDateOverride ?? initialTargetDate ?? undefined),
      clearTargetDate: hasTargetDateOverride === false ? true : undefined,
      tz
    }),
    [
      dailyMinutesOverride,
      hasTargetDateOverride,
      initialDailyMinutes,
      initialStudyDaysPerWeek,
      initialTargetDate,
      studyDaysOverride,
      targetDateOverride,
      tz
    ]
  );

  const feasibilityQuery = useGetPlanFeasibility(projectId, feasibilityParams, {
    query: {
      placeholderData: keepPreviousData,
      staleTime: 10_000
    }
  });

  const feasibility = feasibilityQuery.data?.status === 200 ? feasibilityQuery.data.data : undefined;

  const dailyMinutes =
    dailyMinutesOverride ?? initialDailyMinutes ?? feasibility?.effectiveDailyMinutes ?? 60;
  const studyDaysPerWeek =
    studyDaysOverride ?? initialStudyDaysPerWeek ?? feasibility?.effectiveStudyDaysPerWeek ?? 5;
  const hasTargetDate =
    hasTargetDateOverride ?? (initialTargetDate != null ? true : feasibility?.effectiveTargetDate != null);
  const targetDate =
    targetDateOverride ??
    initialTargetDate ??
    feasibility?.effectiveTargetDate ??
    dateDefaults.defaultTargetIso;
  const scopeMode: ScopeMode = scopeModeOverride ?? feasibility?.suggestedScopeMode ?? 'full';

  const createPlan = useCreatePlan();

  const handleSubmit = async () => {
    setError(null);
    try {
      const res = await createPlan.mutateAsync({
        projectId,
        data: {
          dailyMinutes,
          studyDaysPerWeek,
          targetDate: hasTargetDate && targetDate ? targetDate : null,
          clearTargetDate: !hasTargetDate,
          scopeMode
        }
      });
      if (res.status === 202) {
        queryClient.setQueryData(getGetPlanQueryKey(projectId), {
          status: 200,
          data: res.data,
          headers: res.headers
        });
        await Promise.all([
          queryClient.invalidateQueries({queryKey: getGetProjectQueryKey(projectId)}),
          queryClient.invalidateQueries({queryKey: getListProjectsQueryKey()}),
          queryClient.invalidateQueries({queryKey: getGetTodayQueryKey()})
        ]);
        onCreated?.(res.data);
      }
    } catch (err) {
      setError(err instanceof ApiError ? err : err);
    }
  };

  const statusMeta = feasibility ? STATUS_META[feasibility.status] : null;
  const isOverloaded = feasibility?.status === 'tight' || feasibility?.status === 'unrealistic';
  const isComfortable = feasibility?.status === 'comfortable';

  const visibleScopes = SCOPE_OPTIONS.filter((opt) => {
    if (opt.value === 'deepen') return isComfortable || scopeMode === 'deepen';
    if (opt.value === 'core_first' || opt.value === 'overview') {
      return isOverloaded || scopeMode === opt.value;
    }
    return true;
  });

  return (
    <div className={cn('flex flex-col gap-4', !compact && 'gap-5')}>
      {error != null && <PlanErrorAlert error={error} />}

      {isRebuild && completedSteps > 0 && (
        <div className="flex items-start gap-2.5 rounded-2xl border border-warning/35 bg-warning/10 px-4 py-3 text-xs leading-relaxed text-ink">
          <AlertTriangle className="mt-0.5 size-4 shrink-0 text-warning" />
          <span>
            تا الان {toFaNumber(completedSteps)} گام را تمام کرده‌ای. پس از موفقیت در ساخت برنامهٔ جدید، گام‌های
            قبلی جایگزین می‌شوند؛ اما اگر ساخت برنامه به خطا بخورد، برنامهٔ فعلی‌ات محفوظ می‌ماند و قابل بازگشت
            است.
          </span>
        </div>
      )}

      {/* Daily study minutes */}
      <div className="flex flex-col gap-2">
        <span className="flex items-center gap-1.5 text-xs font-bold text-ink">
          <Clock className="size-3.5 text-accent" />
          زمان مطالعهٔ روزانه برای این پروژه
        </span>
        <div className="flex flex-wrap gap-1.5">
          {DAILY_PRESETS.map((mins) => (
            <Chip
              key={mins}
              variant={dailyMinutes === mins ? 'selected' : 'subtle'}
              isDisabled={createPlan.isPending}
              onPress={() => {
                setDailyMinutesOverride(mins);
              }}
            >
              {mins >= 60 && mins % 60 === 0 ? `${toFaNumber(mins / 60)} ساعت` : `${toFaNumber(mins)} دقیقه`}
            </Chip>
          ))}
        </div>
      </div>

      {/* Study days per week */}
      <div className="flex flex-col gap-2">
        <span className="text-xs font-bold text-ink">چند روز در هفته مطالعه می‌کنی؟</span>
        <div className="flex flex-wrap gap-1.5">
          {DAYS_PER_WEEK.map((d) => (
            <Chip
              key={d}
              variant={studyDaysPerWeek === d ? 'selected' : 'subtle'}
              isDisabled={createPlan.isPending}
              onPress={() => {
                setStudyDaysOverride(d);
              }}
            >
              {toFaNumber(d)} روز
            </Chip>
          ))}
        </div>
      </div>

      {/* Target date */}
      <div className="flex flex-col gap-2">
        <span className="flex items-center gap-1.5 text-xs font-bold text-ink">
          <Calendar className="size-3.5 text-accent" />
          بازهٔ زمانی یا تاریخ پایان
        </span>
        <div className="flex flex-wrap items-center gap-1.5">
          <Chip
            variant={!hasTargetDate ? 'selected' : 'subtle'}
            isDisabled={createPlan.isPending}
            onPress={() => {
              setHasTargetDateOverride(false);
              setScopeModeOverride(null);
            }}
          >
            بدون تاریخ مشخص
          </Chip>
          {dateDefaults.weekShortcuts.map(({wks, iso}) => {
            const isSelected = hasTargetDate && targetDate === iso;
            return (
              <Chip
                key={wks}
                variant={isSelected ? 'selected' : 'subtle'}
                isDisabled={createPlan.isPending}
                onPress={() => {
                  setHasTargetDateOverride(true);
                  setTargetDateOverride(iso);
                  setScopeModeOverride(null);
                }}
              >
                {toFaNumber(wks)} هفته
              </Chip>
            );
          })}
        </div>

        {hasTargetDate && (
          <div className="mt-1 flex flex-wrap items-center gap-3">
            <input
              type="date"
              dir="ltr"
              min={dateDefaults.todayIso}
              value={targetDate}
              disabled={createPlan.isPending}
              onChange={(event) => {
                setHasTargetDateOverride(true);
                setTargetDateOverride(event.target.value);
                setScopeModeOverride(null);
              }}
              className="rounded-xl border border-line bg-surface px-3 py-1.5 text-sm font-medium text-ink outline-none focus:border-ink"
            />
            {targetDate && (
              <span className="text-xs font-semibold text-ink-soft">
                تاریخ شمسی: {formatJalaliDateFa(targetDate)}
              </span>
            )}
          </div>
        )}
      </div>

      {/* Live Feasibility Assessment */}
      {feasibility && statusMeta && (
        <div className={cn('flex flex-col gap-3 rounded-2xl border p-4 transition', statusMeta.tone)}>
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex flex-wrap items-center gap-2">
              <Badge variant={statusMeta.badge}>
                {isOverloaded ? <AlertTriangle className="size-3" /> : <CheckCircle2 className="size-3" />}
                {statusMeta.label}
              </Badge>
              {feasibility.roadmapDetected && (
                <Badge variant="accent">
                  <MapIcon className="size-3" />
                  نقشهٔ راه {toFaNumber(feasibility.roadmapPhasesCount)} فازی
                </Badge>
              )}
            </div>
            <span className="text-xs font-semibold text-ink-soft">
              حدود {toFaNumber(feasibility.estimatedSessions)} جلسه
            </span>
          </div>

          <div className="flex flex-col gap-1 text-xs leading-relaxed text-ink">
            <p>
              زمان موردنیاز واقعی برای این مسیر:{' '}
              <strong>
                {formatHoursFa(feasibility.requiredMinutesMin)} تا{' '}
                {formatHoursFa(feasibility.requiredMinutesMax)}
              </strong>{' '}
              (حدود {toFaNumber(feasibility.estimatedWeeksMin)} تا {toFaNumber(feasibility.estimatedWeeksMax)}{' '}
              هفته با ریتم انتخابی).
            </p>
            {feasibility.availableMinutes != null && (
              <p>
                فرصت موجود تا تاریخ انتخابی: <strong>{formatHoursFa(feasibility.availableMinutes)}</strong>{' '}
                (پوشش تقریبی <strong>{toFaNumber(feasibility.coveragePercent)}٪</strong>).
              </p>
            )}
            {feasibility.roadmapDurationHint && (
              <p className="text-ink-soft">پیشنهاد ثبت‌شده در نقشهٔ راه: {feasibility.roadmapDurationHint}</p>
            )}
            {feasibility.solidConceptsCount > 0 && (
              <p className="text-ink-soft">
                {toFaNumber(feasibility.solidConceptsCount)} مفهوم از{' '}
                {toFaNumber(feasibility.totalConceptsCount)} مفهوم با اطمینان بالا بلدی و زمانشان کم شده است.
              </p>
            )}
          </div>

          {isOverloaded && (
            <div className="flex flex-wrap gap-2 pt-1">
              {feasibility.recommendedTargetDate && (
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  isDisabled={createPlan.isPending}
                  onPress={() => {
                    setHasTargetDateOverride(true);
                    setTargetDateOverride(feasibility.recommendedTargetDate!);
                    setScopeModeOverride(null);
                  }}
                >
                  تمدید تاریخ به {formatJalaliDateFa(feasibility.recommendedTargetDate)}
                </Button>
              )}
              {feasibility.recommendedDailyMinutes != null && feasibility.recommendedDailyMinutes <= 180 && (
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  isDisabled={createPlan.isPending}
                  onPress={() => {
                    setDailyMinutesOverride(feasibility.recommendedDailyMinutes!);
                    setScopeModeOverride(null);
                  }}
                >
                  افزایش به روزی {toFaNumber(feasibility.recommendedDailyMinutes)} دقیقه
                </Button>
              )}
              <Button
                type="button"
                size="sm"
                variant="ghost"
                isDisabled={createPlan.isPending}
                onPress={() => {
                  setHasTargetDateOverride(false);
                  setScopeModeOverride(null);
                }}
              >
                حذف تاریخ پایان
              </Button>
            </div>
          )}
        </div>
      )}

      {/* Scope mode picker when overload or spare capacity exists */}
      {visibleScopes.length > 1 && (
        <div className="flex flex-col gap-2">
          <span className="text-xs font-bold text-ink">نحوهٔ پوشش سرفصل‌ها</span>
          <div className="grid gap-2 sm:grid-cols-2">
            {visibleScopes.map((opt) => {
              const selected = scopeMode === opt.value;
              return (
                <button
                  key={opt.value}
                  type="button"
                  disabled={createPlan.isPending}
                  onClick={() => {
                    setScopeModeOverride(opt.value);
                  }}
                  className={cn(
                    'flex cursor-pointer flex-col gap-1 rounded-2xl border p-3 text-start transition',
                    selected
                      ? 'border-accent bg-accent-soft/45 ring-2 ring-accent/25'
                      : 'border-line bg-surface hover:border-ink/30'
                  )}
                >
                  <span className="text-xs font-bold text-ink">{opt.title}</span>
                  <span className="text-[11px] leading-relaxed text-ink-soft">{opt.hint}</span>
                </button>
              );
            })}
          </div>
        </div>
      )}

      {/* Actions */}
      <div className="flex flex-wrap items-center justify-end gap-2 pt-1">
        {onCancel && (
          <Button
            type="button"
            variant="ghost"
            size="md"
            isDisabled={createPlan.isPending}
            onPress={onCancel}
          >
            انصراف
          </Button>
        )}
        <Button
          type="button"
          variant="primary"
          size="md"
          isDisabled={createPlan.isPending}
          onPress={handleSubmit}
        >
          {createPlan.isPending ? (
            <Loader2 className="size-4 animate-spin" />
          ) : (
            <Sparkles className="size-4" />
          )}
          {isRebuild ? 'ساخت برنامهٔ جدید' : 'ساختن برنامهٔ یادگیری'}
        </Button>
      </div>
    </div>
  );
};
