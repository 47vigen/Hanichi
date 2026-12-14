import {Link} from '@tanstack/react-router';
import {ArrowLeft, BarChart3, CalendarClock, Clock} from 'lucide-react';
import {useMemo} from 'react';

import {useGetProgress} from '@API/Proxy/endpoints/progress/progress';

import {ProgressBar} from '@components/ui/ProgressBar';
import {Heatmap} from '@components/widget/Heatmap';
import {daysAgoIsoDate, formatJalaliDateFa, getUserTimeZone} from '@utils/date';
import {formatMinutesFa, toFaNumber} from '@utils/number';

export type ProjectProgressPanelProps = {
  projectId: string;
};

/** Compact project progress side panel: step counter, progress bar, finish estimate, and mini month heatmap. */
export const ProjectProgressPanel = ({projectId}: ProjectProgressPanelProps) => {
  const tz = useMemo(() => getUserTimeZone(), []);
  const params = useMemo(
    () => ({
      tz,
      from: daysAgoIsoDate(59),
      to: daysAgoIsoDate(0),
      projectId
    }),
    [tz, projectId]
  );

  const progressQuery = useGetProgress(params, {query: {staleTime: 60_000}});
  const progress = progressQuery.data?.status === 200 ? progressQuery.data.data : undefined;
  const projectProgress = progress?.projects.find((item) => item.projectId === projectId);

  if (progressQuery.isPending) {
    return <div className="h-56 animate-pulse rounded-card border border-line bg-surface/70" />;
  }

  if (!progress) return null;

  const totalSteps = projectProgress?.totalSteps ?? 0;
  const completedSteps = projectProgress?.completedSteps ?? 0;
  const remainingSteps = projectProgress?.remainingSteps ?? 0;
  const estimatedFinishFa = projectProgress?.estimatedFinish
    ? formatJalaliDateFa(projectProgress.estimatedFinish)
    : null;
  const activeSeconds = projectProgress?.activeSeconds ?? progress.totals.rangeSeconds;
  const activeMinutes = Math.round(activeSeconds / 60);

  return (
    <section
      aria-label="پیشرفت پروژه"
      className="flex flex-col gap-4 rounded-card border border-line bg-surface/80 p-5"
    >
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <BarChart3 className="size-4 text-ink-soft" aria-hidden="true" />
          <h2 className="text-sm font-bold text-ink">پیشرفت پروژه</h2>
        </div>

        <Link
          to="/progress"
          className="inline-flex items-center gap-1 text-xs font-bold text-accent transition outline-none hover:text-accent/80 focus-visible:ring-2 focus-visible:ring-accent/40"
        >
          <span>همه</span>
          <ArrowLeft className="size-3.5" />
        </Link>
      </div>

      {totalSteps > 0 && (
        <div className="flex flex-col gap-2">
          <p className="text-xs font-semibold text-ink">
            {remainingSteps <= 0
              ? `قدم ${toFaNumber(completedSteps)} از ${toFaNumber(totalSteps)} — کامل شد`
              : `قدم ${toFaNumber(completedSteps)} از ${toFaNumber(totalSteps)} — ${toFaNumber(remainingSteps)} قدم مانده`}
          </p>
          <ProgressBar
            aria-label="پیشرفت قدم‌های پروژه"
            value={completedSteps}
            maxValue={totalSteps}
            size="sm"
            tone="accent"
          />
        </div>
      )}

      {(estimatedFinishFa || activeSeconds > 0) && (
        <div className="flex flex-col gap-1 text-xs text-ink-soft">
          {estimatedFinishFa && (
            <span className="inline-flex items-center gap-1.5">
              <CalendarClock className="size-3.5 shrink-0" aria-hidden="true" />
              <span>تخمین پایان: {estimatedFinishFa}</span>
            </span>
          )}
          {activeSeconds > 0 && (
            <span className="inline-flex items-center gap-1.5">
              <Clock className="size-3.5 shrink-0" aria-hidden="true" />
              <span>
                مطالعه‌ی اخیر: {activeMinutes < 1 ? 'کمتر از ۱ دقیقه' : formatMinutesFa(activeMinutes)}
              </span>
            </span>
          )}
        </div>
      )}

      <div className="border-t border-line/70 pt-3.5">
        <Heatmap
          variant="month"
          days={progress.days}
          to={progress.to}
          dailyGoalMinutes={progress.dailyGoalMinutes}
          ariaLabel="تقویم ماهانه‌ی پروژه"
        />
      </div>
    </section>
  );
};
