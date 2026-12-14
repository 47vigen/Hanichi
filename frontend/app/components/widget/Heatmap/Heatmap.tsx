import {useCallback, useLayoutEffect, useMemo, useRef, useState} from 'react';
import {cn, tv} from 'tailwind-variants';

import type {ProgressDay} from '@API/Proxy/types';

import {stagger} from '@utils/motion';

import {
  buildHeatmapWeeks,
  buildMonthHeatmap,
  type HeatmapCell,
  type HeatmapLevel,
  PERSIAN_WEEKDAYS_ALTERNATE,
  PERSIAN_WEEKDAYS_FULL
} from './heatmapUtils';

export type HeatmapProps = {
  days: ProgressDay[];
  from?: string;
  to?: string;
  dailyGoalMinutes?: number;
  /** `grid` = GitHub-style multi-week RTL grid (default). `month` = compact single-month calendar grid. */
  variant?: 'grid' | 'month';
  /** Cell size preset for the `grid` variant. */
  size?: 'sm' | 'md';
  /**
   * Grow cells to fill the available width (between the `size` preset and 28px), so short ranges
   * like 3 or 6 months get large readable squares instead of a cramped strip.
   */
  fit?: boolean;
  /** Hide the «کمتر … بیشتر» legend (e.g. on very compact previews). */
  hideLegend?: boolean;
  ariaLabel?: string;
  className?: string;
};

const LEVEL_BG_VAR: Record<HeatmapLevel, string> = {
  0: 'var(--heatmap-0)',
  1: 'var(--heatmap-1)',
  2: 'var(--heatmap-2)',
  3: 'var(--heatmap-3)',
  4: 'var(--heatmap-4)'
};

const cellVariants = tv({
  base: 'block shrink-0 cursor-pointer rounded-[3px] transition-transform duration-100 outline-none focus-visible:z-10 focus-visible:ring-2 focus-visible:ring-ink',
  variants: {
    size: {
      sm: 'size-[11px]',
      md: 'size-[13px]'
    },
    level: {
      0: 'ring-1 ring-inset ring-line/50',
      1: '',
      2: '',
      3: '',
      4: ''
    }
  },
  defaultVariants: {
    size: 'md',
    level: 0
  }
});

type ActiveTooltip = {
  text: string;
  x: number;
  y: number;
};

function HeatmapLegend({compact = false}: {compact?: boolean}) {
  return (
    <div
      className={cn(
        'flex items-center justify-end gap-1.5 text-[11px] font-medium text-ink-soft',
        compact && 'text-[10px]'
      )}
      aria-hidden="true"
    >
      <span>کمتر</span>
      <span className="flex items-center gap-[3px]">
        {([0, 1, 2, 3, 4] as const).map((level) => (
          <span
            key={level}
            className={cn(
              'block rounded-[2.5px]',
              compact ? 'size-2.5' : 'size-3',
              level === 0 && 'ring-1 ring-inset ring-line/50'
            )}
            style={{backgroundColor: LEVEL_BG_VAR[level]}}
          />
        ))}
      </span>
      <span>بیشتر</span>
    </div>
  );
}

/**
 * GitHub-style Persian RTL study heatmap (`grid` variant: weeks Sat..Fri, newest on start/right)
 * and a compact single-month Jalali calendar (`month` variant) for project sidebars.
 */
export const Heatmap = ({
  days,
  from,
  to,
  dailyGoalMinutes = 30,
  variant = 'grid',
  size = 'md',
  fit = false,
  hideLegend = false,
  ariaLabel = 'نقشه‌ی حرارتی مطالعه',
  className
}: HeatmapProps) => {
  const wrapperRef = useRef<HTMLDivElement>(null);
  const [tooltip, setTooltip] = useState<ActiveTooltip | null>(null);

  const showTooltip = useCallback((el: HTMLElement, text: string) => {
    const wrapper = wrapperRef.current;
    if (!wrapper || !text) return;
    const wrapperRect = wrapper.getBoundingClientRect();
    const cellRect = el.getBoundingClientRect();
    const rawX = cellRect.left - wrapperRect.left + cellRect.width / 2;
    // Keep tooltip comfortably inside the container bounds.
    const half = Math.min(88, wrapperRect.width / 2);
    const clampedX = Math.max(half, Math.min(wrapperRect.width - half, rawX));
    const y = cellRect.top - wrapperRect.top;
    setTooltip({text, x: clampedX, y});
  }, []);

  const hideTooltip = useCallback(() => {
    setTooltip(null);
  }, []);

  const weeks = useMemo(
    () => (variant === 'grid' ? buildHeatmapWeeks({days, from, to, dailyGoalMinutes}) : []),
    [variant, days, from, to, dailyGoalMinutes]
  );

  const scrollRef = useRef<HTMLDivElement>(null);
  const baseCell = size === 'sm' ? 11 : 13;
  const [fitCell, setFitCell] = useState<number | null>(null);

  useLayoutEffect(() => {
    const el = scrollRef.current;
    if (!fit || variant !== 'grid' || !el || weeks.length === 0) {
      setFitCell(null);
      return;
    }
    const measure = () => {
      const width = el.clientWidth;
      // cell*n + gap*(n-1) = width, with gap ≈ cell/4
      const cell = Math.floor((width * 4) / (5 * weeks.length - 1));
      setFitCell(Math.max(baseCell, Math.min(28, cell)));
    };
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(el);
    return () => observer.disconnect();
  }, [fit, variant, weeks.length, baseCell]);

  const cellPx = fitCell ?? baseCell;
  const gapPx = fitCell ? Math.max(3, Math.round(cellPx / 4)) : 3;
  const radiusPx = fitCell ? Math.max(3, Math.round(cellPx / 5)) : 3;
  const cellBox = {width: cellPx, height: cellPx};

  const monthGrid = useMemo(
    () => (variant === 'month' ? buildMonthHeatmap({days, referenceDate: to, dailyGoalMinutes}) : null),
    [variant, days, to, dailyGoalMinutes]
  );

  const renderCellButton = (cell: HeatmapCell, isMonth: boolean) => (
    <button
      key={cell.iso}
      type="button"
      aria-label={cell.tooltip}
      onMouseEnter={(e) => showTooltip(e.currentTarget, cell.tooltip)}
      onMouseLeave={hideTooltip}
      onFocus={(e) => showTooltip(e.currentTarget, cell.tooltip)}
      onBlur={hideTooltip}
      style={
        isMonth
          ? {backgroundColor: LEVEL_BG_VAR[cell.level]}
          : {backgroundColor: LEVEL_BG_VAR[cell.level], ...cellBox, borderRadius: radiusPx}
      }
      className={
        isMonth
          ? cn(
              'aspect-square w-full cursor-pointer rounded-[4px] transition-transform duration-100 outline-none hover:scale-105 focus-visible:z-10 focus-visible:ring-2 focus-visible:ring-ink',
              cell.level === 0 && 'ring-1 ring-inset ring-line/50'
            )
          : cn(cellVariants({size, level: cell.level}), 'hover:scale-110')
      }
    />
  );

  if (variant === 'month' && monthGrid) {
    return (
      <div ref={wrapperRef} className={cn('relative flex flex-col gap-2.5', className)}>
        <div className="flex items-center justify-between gap-2">
          <span className="text-xs font-bold text-ink">{monthGrid.monthTitle}</span>
          {!hideLegend && <HeatmapLegend compact />}
        </div>

        <div
          role="region"
          aria-label={`${ariaLabel} — ${monthGrid.monthTitle}`}
          className="flex flex-col gap-1.5"
        >
          <div className="grid grid-cols-7 gap-1.5 text-center text-[10px] font-semibold text-ink-soft">
            {PERSIAN_WEEKDAYS_FULL.map((label) => (
              <span key={label}>{label}</span>
            ))}
          </div>

          <div className="grid grid-cols-7 gap-1.5">
            {monthGrid.cells.map((cell, index) =>
              cell ? (
                renderCellButton(cell, true)
              ) : (
                <span key={`empty-${index}`} aria-hidden="true" className="aspect-square w-full" />
              )
            )}
          </div>
        </div>

        {tooltip && (
          <div
            role="tooltip"
            style={{left: tooltip.x, top: tooltip.y}}
            className="pointer-events-none absolute z-30 -translate-x-1/2 -translate-y-[calc(100%+8px)] rounded-xl border border-line bg-ink px-2.5 py-1.5 text-[11px] font-semibold whitespace-nowrap text-paper shadow-md"
          >
            {tooltip.text}
          </div>
        )}
      </div>
    );
  }

  return (
    <div ref={wrapperRef} className={cn('relative flex flex-col gap-3', className)}>
      <div role="region" aria-label={ariaLabel} className="flex items-start gap-2">
        {/* Weekday labels stay pinned at the start (right) side in RTL */}
        <div
          aria-hidden="true"
          className={cn(
            'flex shrink-0 flex-col pt-5 font-semibold text-ink-soft select-none',
            cellPx >= 18 ? 'text-xs' : 'text-[10px]'
          )}
          style={{gap: gapPx}}
        >
          {PERSIAN_WEEKDAYS_ALTERNATE.map((label, idx) => (
            <span key={idx} className="flex items-center justify-end" style={{height: cellPx}}>
              {label ?? ''}
            </span>
          ))}
        </div>

        {/* Scrollable week columns: in RTL, scroll position 0 starts at the right (newest week) */}
        <div ref={scrollRef} className="min-w-0 flex-1 overflow-x-auto pb-1">
          <div className="inline-flex flex-col gap-1.5">
            {/* Jalali month labels */}
            <div className="flex h-3.5 items-end" style={{gap: gapPx}} aria-hidden="true">
              {weeks.map((week) => (
                <div
                  key={week.key}
                  className={cn(
                    'relative shrink-0 font-semibold whitespace-nowrap text-ink-soft',
                    cellPx >= 18 ? 'text-xs' : 'text-[10px]'
                  )}
                  style={{width: cellPx}}
                >
                  {week.monthLabel && <span className="absolute start-0 bottom-0">{week.monthLabel}</span>}
                </div>
              ))}
            </div>

            {/* 7-row week columns */}
            <div className="flex" style={{gap: gapPx}}>
              {weeks.map((week, weekIndex) => (
                <div
                  key={week.key}
                  className="motion-sweep flex shrink-0 flex-col"
                  style={{gap: gapPx, ...stagger(weekIndex)}}
                >
                  {week.cells.map((cell) =>
                    cell.inRange ? (
                      renderCellButton(cell, false)
                    ) : (
                      <span
                        key={cell.iso}
                        aria-hidden="true"
                        className="pointer-events-none block shrink-0 opacity-0"
                        style={cellBox}
                      />
                    )
                  )}
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>

      {!hideLegend && <HeatmapLegend />}

      {tooltip && (
        <div
          role="tooltip"
          style={{left: tooltip.x, top: tooltip.y}}
          className="pointer-events-none absolute z-30 -translate-x-1/2 -translate-y-[calc(100%+8px)] rounded-xl border border-line bg-ink px-3 py-1.5 text-xs font-semibold whitespace-nowrap text-paper shadow-md"
        >
          {tooltip.text}
        </div>
      )}
    </div>
  );
};
