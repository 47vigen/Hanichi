import {Calendar, Clock, Flame} from 'lucide-react';
import {cn} from 'tailwind-variants';

import type {ProgressTotals, Streak} from '@API/Proxy/types';

import {Card} from '@components/ui/Card';
import {formatMinutesFa, toFaNumber} from '@utils/number';

import {PROGRESS_COPY} from '../constants';

export type StatTilesProps = {
  totals: ProgressTotals;
  streak: Streak;
  dailyGoalMinutes: number;
};

function TodayGoalRing({todayMinutes, goalMinutes}: {todayMinutes: number; goalMinutes: number}) {
  const ratio = goalMinutes > 0 ? Math.min(1, todayMinutes / goalMinutes) : 0;
  const radius = 21;
  const circumference = 2 * Math.PI * radius;
  const strokeDashoffset = circumference * (1 - ratio);
  const isComplete = goalMinutes > 0 && todayMinutes >= goalMinutes;

  return (
    <div className="relative grid size-13 shrink-0 place-items-center">
      <svg className="size-13 -rotate-90" viewBox="0 0 52 52" aria-hidden="true">
        <circle
          cx="26"
          cy="26"
          r={radius}
          fill="none"
          stroke="currentColor"
          strokeWidth="4.5"
          className="text-line"
        />
        <circle
          cx="26"
          cy="26"
          r={radius}
          fill="none"
          stroke="currentColor"
          strokeWidth="4.5"
          strokeLinecap="round"
          strokeDasharray={circumference}
          strokeDashoffset={strokeDashoffset}
          style={{['--ring-from' as string]: circumference}}
          className={cn(
            'motion-ring transition-[stroke-dashoffset] duration-500 ease-out',
            isComplete ? 'text-success' : 'text-accent'
          )}
        />
      </svg>
      <span className="absolute text-[11px] font-black text-ink">{toFaNumber(Math.round(ratio * 100))}٪</span>
    </div>
  );
}

/** Top row of four calm summary stat tiles on the Progress page. */
export const StatTiles = ({totals, streak, dailyGoalMinutes}: StatTilesProps) => {
  const todayMinutes = Math.round(totals.todaySeconds / 60);
  const weekMinutes = Math.round(totals.weekSeconds / 60);
  const monthMinutes = Math.round(totals.monthSeconds / 60);
  const isTodayGoalDone = dailyGoalMinutes > 0 && todayMinutes >= dailyGoalMinutes;

  return (
    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
      {/* Today vs daily goal */}
      <Card className="flex items-center justify-between gap-4 p-5">
        <div className="flex min-w-0 flex-col gap-1">
          <span className="text-xs font-semibold text-ink-soft">{PROGRESS_COPY.todayLabel}</span>
          <span className="text-lg font-black tracking-tight text-ink">{formatMinutesFa(todayMinutes)}</span>
          <span className={cn('text-xs font-medium', isTodayGoalDone ? 'text-success' : 'text-ink-soft')}>
            {isTodayGoalDone
              ? PROGRESS_COPY.todayGoalReached
              : `${PROGRESS_COPY.todayGoalPrefix} ${formatMinutesFa(dailyGoalMinutes)}`}
          </span>
        </div>
        <TodayGoalRing todayMinutes={todayMinutes} goalMinutes={dailyGoalMinutes} />
      </Card>

      {/* This week */}
      <Card className="flex flex-col justify-between gap-2 p-5">
        <div className="flex items-center justify-between gap-2">
          <span className="text-xs font-semibold text-ink-soft">{PROGRESS_COPY.weekLabel}</span>
          <Clock className="size-4 text-ink-soft/70" aria-hidden="true" />
        </div>
        <div className="flex flex-col gap-0.5">
          <span className="text-lg font-black tracking-tight text-ink">{formatMinutesFa(weekMinutes)}</span>
          <span className="text-xs text-ink-soft">{PROGRESS_COPY.weekSubtext}</span>
        </div>
      </Card>

      {/* This month */}
      <Card className="flex flex-col justify-between gap-2 p-5">
        <div className="flex items-center justify-between gap-2">
          <span className="text-xs font-semibold text-ink-soft">{PROGRESS_COPY.monthLabel}</span>
          <Calendar className="size-4 text-ink-soft/70" aria-hidden="true" />
        </div>
        <div className="flex flex-col gap-0.5">
          <span className="text-lg font-black tracking-tight text-ink">{formatMinutesFa(monthMinutes)}</span>
          <span className="text-xs text-ink-soft">{PROGRESS_COPY.monthSubtext}</span>
        </div>
      </Card>

      {/* Streak */}
      <Card className="flex flex-col justify-between gap-2 p-5">
        <div className="flex items-center justify-between gap-2">
          <span className="text-xs font-semibold text-ink-soft">{PROGRESS_COPY.streakLabel}</span>
          <Flame
            className={cn('size-4', streak.current > 0 ? 'text-accent' : 'text-ink-soft/60')}
            aria-hidden="true"
          />
        </div>
        <div className="flex flex-col gap-0.5">
          <span className="text-lg font-black tracking-tight text-ink">
            {streak.current > 0 ? (
              <>
                {toFaNumber(streak.current)} {PROGRESS_COPY.streakUnit} <span aria-hidden="true">🔥</span>
              </>
            ) : (
              PROGRESS_COPY.streakEmpty
            )}
          </span>
          <span className="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-xs text-ink-soft">
            <span>
              {PROGRESS_COPY.streakLongestPrefix} {toFaNumber(streak.longest)} {PROGRESS_COPY.dayUnit}
            </span>
            {!streak.todayCounts && (
              <>
                <span aria-hidden="true" className="text-ink-soft/40">
                  ·
                </span>
                <span className="text-accent">{PROGRESS_COPY.streakTodayPending}</span>
              </>
            )}
          </span>
        </div>
      </Card>
    </div>
  );
};
