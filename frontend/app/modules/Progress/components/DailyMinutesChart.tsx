import {format as formatJalali} from 'date-fns-jalali';
import {faIR} from 'date-fns-jalali/locale';
import {useMemo, useState} from 'react';
import {cn} from 'tailwind-variants';

import type {ProgressDay} from '@API/Proxy/types';

import {Card} from '@components/ui/Card';
import {parseIsoLocalDate} from '@components/widget/Heatmap';
import {stagger} from '@utils/motion';
import {formatMinutesFa, toFaDigits, toFaNumber} from '@utils/number';

import {CHART_WINDOW_OPTIONS, type ChartWindowDays, PROGRESS_COPY} from '../constants';

export type DailyMinutesChartProps = {
  days: ProgressDay[];
  dailyGoalMinutes: number;
};

type BarItem = {
  iso: string;
  minutes: number;
  shortLabel: string;
  tooltip: string;
  reachedGoal: boolean;
  isToday: boolean;
};

const VIEWBOX_WIDTH = 720;
const VIEWBOX_HEIGHT = 188;
const PAD_TOP = 18;
const PAD_BOTTOM = 28;
const PAD_X = 8;
const PLOT_HEIGHT = VIEWBOX_HEIGHT - PAD_TOP - PAD_BOTTOM;

/** Accessible, minimal SVG bar chart of daily study minutes with a horizontal daily-goal reference line. */
export const DailyMinutesChart = ({days, dailyGoalMinutes}: DailyMinutesChartProps) => {
  const [windowDays, setWindowDays] = useState<ChartWindowDays>(14);
  const [hoveredIndex, setHoveredIndex] = useState<number | null>(null);

  const items = useMemo<BarItem[]>(() => {
    const slice = days.slice(-windowDays);
    // Newest on the right (higher X in SVG) -> chronological left-to-right so time flows naturally,
    // with the newest bar clearly labeled «امروز» on the right edge.
    return slice.map((day, idx) => {
      const date = parseIsoLocalDate(day.date);
      const isToday = idx === slice.length - 1;
      const minutes = Math.round(day.activeSeconds / 60);
      const shortLabel = isToday
        ? PROGRESS_COPY.chartTodayLabel
        : toFaDigits(formatJalali(date, 'd MMM', {locale: faIR}));
      const fullDate = toFaDigits(formatJalali(date, 'd MMMM yyyy', {locale: faIR}));
      const tooltip =
        day.activeSeconds === 0
          ? `${fullDate} — بدون فعالیت`
          : minutes < 1
            ? `${fullDate} — کمتر از ۱ دقیقه مطالعه`
            : `${fullDate} — ${formatMinutesFa(minutes)} مطالعه`;

      return {
        iso: day.date,
        minutes,
        shortLabel,
        tooltip,
        reachedGoal: dailyGoalMinutes > 0 && minutes >= dailyGoalMinutes,
        isToday
      };
    });
  }, [days, windowDays, dailyGoalMinutes]);

  const maxMinutes = useMemo(() => {
    const peak = items.reduce((acc, item) => Math.max(acc, item.minutes), 0);
    return Math.max(dailyGoalMinutes * 1.2, peak * 1.15, 30);
  }, [items, dailyGoalMinutes]);

  const goalY = PAD_TOP + PLOT_HEIGHT * (1 - dailyGoalMinutes / maxMinutes);
  const plotWidth = VIEWBOX_WIDTH - PAD_X * 2;
  const count = Math.max(1, items.length);
  const step = plotWidth / count;
  const barWidth = Math.max(6, Math.min(28, step * 0.58));

  const activeItem = hoveredIndex !== null ? items[hoveredIndex] : null;
  const tickInterval = windowDays === 14 ? 2 : 5;

  return (
    <Card className="flex flex-col gap-5 p-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-col gap-0.5">
          <h2 className="text-base font-black text-ink">{PROGRESS_COPY.chartTitle}</h2>
          <p className="text-xs text-ink-soft">
            {activeItem ? (
              <span className="font-semibold text-ink">{activeItem.tooltip}</span>
            ) : (
              <span>
                {PROGRESS_COPY.chartGoalLinePrefix} {formatMinutesFa(dailyGoalMinutes)}
              </span>
            )}
          </p>
        </div>

        <div
          role="group"
          aria-label="بازه‌ی نمودار"
          className="inline-flex rounded-full border border-line bg-paper p-0.5"
        >
          {CHART_WINDOW_OPTIONS.map((opt) => {
            const selected = windowDays === opt.days;
            return (
              <button
                key={opt.days}
                type="button"
                aria-pressed={selected}
                onClick={() => {
                  setWindowDays(opt.days);
                  setHoveredIndex(null);
                }}
                className={cn(
                  'h-7 cursor-pointer rounded-full px-3 text-xs font-bold transition outline-none focus-visible:ring-2 focus-visible:ring-accent/40',
                  selected ? 'bg-surface text-ink shadow-xs' : 'text-ink-soft hover:text-ink'
                )}
              >
                {opt.label}
              </button>
            );
          })}
        </div>
      </div>

      {items.length === 0 ? (
        <p className="py-10 text-center text-sm text-ink-soft">{PROGRESS_COPY.chartEmpty}</p>
      ) : (
        <div className="w-full overflow-x-auto">
          <svg
            viewBox={`0 0 ${VIEWBOX_WIDTH} ${VIEWBOX_HEIGHT}`}
            role="img"
            aria-label={`${PROGRESS_COPY.chartTitle} (${toFaNumber(windowDays)} روز اخیر)`}
            className="h-48 w-full min-w-[420px] select-none"
          >
            {/* Baseline */}
            <line
              x1={PAD_X}
              x2={VIEWBOX_WIDTH - PAD_X}
              y1={PAD_TOP + PLOT_HEIGHT}
              y2={PAD_TOP + PLOT_HEIGHT}
              stroke="var(--color-line)"
              strokeWidth="1"
            />

            {/* Daily goal reference line */}
            {dailyGoalMinutes > 0 && (
              <g aria-hidden="true">
                <line
                  x1={PAD_X}
                  x2={VIEWBOX_WIDTH - PAD_X}
                  y1={goalY}
                  y2={goalY}
                  stroke="var(--color-accent)"
                  strokeWidth="1.25"
                  strokeDasharray="4 4"
                  opacity="0.6"
                />
                <text
                  x={VIEWBOX_WIDTH - PAD_X}
                  y={Math.max(12, goalY - 5)}
                  textAnchor="end"
                  fill="var(--color-ink-soft)"
                  fontSize="10"
                  fontWeight="600"
                >
                  {formatMinutesFa(dailyGoalMinutes)}
                </text>
              </g>
            )}

            {/* Bars */}
            {items.map((item, idx) => {
              const cx = PAD_X + idx * step + step / 2;
              const x = cx - barWidth / 2;
              const rawHeight = item.minutes > 0 ? (item.minutes / maxMinutes) * PLOT_HEIGHT : 0;
              const height = item.minutes > 0 ? Math.max(4, rawHeight) : 2;
              const y = PAD_TOP + PLOT_HEIGHT - height;
              const isFocused = hoveredIndex === idx;
              const showTick = item.isToday || idx === 0 || (items.length - 1 - idx) % tickInterval === 0;

              const fill =
                item.minutes === 0
                  ? 'var(--heatmap-0)'
                  : item.reachedGoal
                    ? 'var(--heatmap-4)'
                    : 'var(--heatmap-2)';

              return (
                <g
                  key={item.iso}
                  tabIndex={0}
                  role="button"
                  aria-label={item.tooltip}
                  onMouseEnter={() => setHoveredIndex(idx)}
                  onMouseLeave={() => setHoveredIndex((prev) => (prev === idx ? null : prev))}
                  onFocus={() => setHoveredIndex(idx)}
                  onBlur={() => setHoveredIndex((prev) => (prev === idx ? null : prev))}
                  className="cursor-pointer outline-none"
                >
                  {/* Invisible wider hit area for comfortable hover/focus */}
                  <rect
                    x={PAD_X + idx * step}
                    y={PAD_TOP}
                    width={step}
                    height={PLOT_HEIGHT}
                    fill="transparent"
                  />
                  <rect
                    className="motion-bar"
                    style={stagger(idx)}
                    x={x}
                    y={y}
                    width={barWidth}
                    height={height}
                    rx={Math.min(5, barWidth / 2)}
                    fill={fill}
                    stroke={isFocused ? 'var(--color-ink)' : 'none'}
                    strokeWidth={isFocused ? 1.5 : 0}
                  />
                  {showTick && (
                    <text
                      x={cx}
                      y={VIEWBOX_HEIGHT - 8}
                      textAnchor="middle"
                      fill={item.isToday || isFocused ? 'var(--color-ink)' : 'var(--color-ink-soft)'}
                      fontSize="10"
                      fontWeight={item.isToday || isFocused ? '700' : '500'}
                    >
                      {item.shortLabel}
                    </text>
                  )}
                </g>
              );
            })}
          </svg>
        </div>
      )}
    </Card>
  );
};
