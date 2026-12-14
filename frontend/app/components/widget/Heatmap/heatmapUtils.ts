import {
  addDays,
  endOfMonth,
  format as formatJalali,
  getDate as getJalaliDate,
  startOfMonth,
  subDays
} from 'date-fns-jalali';
import {faIR} from 'date-fns-jalali/locale';

import type {ProgressDay} from '@API/Proxy/types';

import {toLocalIsoDate} from '@utils/date';
import {formatMinutesFa, toFaDigits, toFaNumber} from '@utils/number';

export type HeatmapLevel = 0 | 1 | 2 | 3 | 4;

export type HeatmapCell = {
  iso: string;
  date: Date;
  inRange: boolean;
  level: HeatmapLevel;
  day?: ProgressDay;
  tooltip: string;
};

export type HeatmapWeekColumn = {
  key: string;
  monthLabel: string | null;
  cells: HeatmapCell[];
};

export type MonthHeatmapGrid = {
  monthTitle: string;
  cells: Array<HeatmapCell | null>;
};

/** Persian weekday abbreviations (Saturday..Friday). */
export const PERSIAN_WEEKDAYS_FULL = ['ش', 'ی', 'د', 'س', 'چ', 'پ', 'ج'] as const;

/** Alternate weekday labels for the 7-row GitHub-style heatmap grid. */
export const PERSIAN_WEEKDAYS_ALTERNATE: ReadonlyArray<string | null> = [
  'ش',
  null,
  'د',
  null,
  'چ',
  null,
  'ج'
];

/** Converts JS getDay() (0=Sun..6=Sat) into Persian week index (0=Sat..6=Fri). */
export const persianWeekdayIndex = (date: Date): number => (date.getDay() + 1) % 7;

export const parseIsoLocalDate = (iso: string): Date => {
  const match = /^(\d{4})-(\d{2})-(\d{2})/.exec(iso);
  if (match) {
    return new Date(Number(match[1]), Number(match[2]) - 1, Number(match[3]));
  }
  const d = new Date(iso);
  d.setHours(0, 0, 0, 0);
  return d;
};

export const resolveLevel = (day: ProgressDay | undefined, dailyGoalMinutes: number): HeatmapLevel => {
  if (!day) return 0;
  if (typeof day.level === 'number') {
    const clamped = Math.max(0, Math.min(4, Math.round(day.level)));
    return clamped as HeatmapLevel;
  }
  const hasAny = day.activeSeconds > 0 || day.tasksDone > 0 || day.reviews > 0 || day.quizItems > 0;
  if (!hasAny) return 0;
  const goalSeconds = Math.max(1, dailyGoalMinutes) * 60;
  const ratio = day.activeSeconds / goalSeconds;
  if (ratio >= 1) return 4;
  if (ratio >= 0.7) return 3;
  if (ratio >= 0.35) return 2;
  return 1;
};

const LEVEL_TOOLTIP_LABELS: Record<Exclude<HeatmapLevel, 0>, string> = {
  1: 'فعالیت کم',
  2: 'فعالیت متوسط',
  3: 'فعالیت زیاد',
  4: 'فعالیت عالی'
};

export const formatHeatmapTooltip = (date: Date, day?: ProgressDay): string => {
  const dateLabel = toFaDigits(formatJalali(date, 'd MMMM yyyy', {locale: faIR}));
  if (!day) return `${dateLabel} — بدون فعالیت`;

  const parts: string[] = [];
  if (day.activeSeconds > 0) {
    const minutes = Math.round(day.activeSeconds / 60);
    parts.push(minutes < 1 ? 'کمتر از ۱ دقیقه مطالعه' : `${formatMinutesFa(minutes)} مطالعه`);
  }
  if (day.tasksDone > 0) {
    parts.push(`${toFaNumber(day.tasksDone)} کار`);
  }
  if (day.reviews > 0) {
    parts.push(`${toFaNumber(day.reviews)} مرور`);
  }
  if (day.quizItems > 0) {
    parts.push(`${toFaNumber(day.quizItems)} سؤال آزمون`);
  }

  if (parts.length === 0) {
    if (typeof day.level === 'number' && day.level > 0) {
      const clamped = Math.max(1, Math.min(4, Math.round(day.level))) as Exclude<HeatmapLevel, 0>;
      return `${dateLabel} — ${LEVEL_TOOLTIP_LABELS[clamped]}`;
    }
    return `${dateLabel} — بدون فعالیت`;
  }
  return `${dateLabel} — ${parts.join(' · ')}`;
};

/**
 * Builds RTL-ordered week columns (newest week first = start/right in RTL, oldest last = end/left).
 * Each column has 7 rows starting on Saturday (شنبه).
 */
export const buildHeatmapWeeks = ({
  days,
  from,
  to,
  dailyGoalMinutes = 30
}: {
  days: ProgressDay[];
  from?: string;
  to?: string;
  dailyGoalMinutes?: number;
}): HeatmapWeekColumn[] => {
  const byDate = new Map<string, ProgressDay>();
  for (const d of days) {
    byDate.set(d.date, d);
  }

  const today = new Date();
  today.setHours(0, 0, 0, 0);

  const endDate = to
    ? parseIsoLocalDate(to)
    : days.length > 0
      ? parseIsoLocalDate(days[days.length - 1].date)
      : today;

  const startDate = from
    ? parseIsoLocalDate(from)
    : days.length > 0
      ? parseIsoLocalDate(days[0].date)
      : subDays(endDate, 364);

  const startIso = toLocalIsoDate(startDate);
  const endIso = toLocalIsoDate(endDate);

  // Align start backward to Saturday, end forward to Friday.
  const gridStart = subDays(startDate, persianWeekdayIndex(startDate));
  const gridEnd = addDays(endDate, 6 - persianWeekdayIndex(endDate));

  const chronologicalWeeks: HeatmapWeekColumn[] = [];
  let cursor = gridStart;

  while (cursor <= gridEnd) {
    const cells: HeatmapCell[] = [];
    let monthStartLabel: string | null = null;

    for (let row = 0; row < 7; row += 1) {
      const cellDate = addDays(cursor, row);
      const iso = toLocalIsoDate(cellDate);
      const inRange = iso >= startIso && iso <= endIso;
      const day = inRange ? byDate.get(iso) : undefined;

      if (inRange && getJalaliDate(cellDate) === 1 && monthStartLabel === null) {
        monthStartLabel = formatJalali(cellDate, 'MMMM', {locale: faIR});
      }

      cells.push({
        iso,
        date: cellDate,
        inRange,
        level: inRange ? resolveLevel(day, dailyGoalMinutes) : 0,
        day,
        tooltip: inRange ? formatHeatmapTooltip(cellDate, day) : ''
      });
    }

    chronologicalWeeks.push({
      key: toLocalIsoDate(cursor),
      monthLabel: monthStartLabel,
      cells
    });

    cursor = addDays(cursor, 7);
  }

  // Reverse so index 0 is the newest week (start/right in RTL) and last index is oldest (end/left).
  const rtlWeeks = chronologicalWeeks.reverse();

  // Ensure the oldest column has a month label if no label appears within the last 3 columns,
  // and prevent adjacent labels from colliding visually.
  let lastLabeledIndex = -10;
  for (let i = 0; i < rtlWeeks.length; i += 1) {
    const col = rtlWeeks[i];
    if (col.monthLabel) {
      if (i - lastLabeledIndex < 3) {
        col.monthLabel = null;
      } else {
        lastLabeledIndex = i;
      }
    }
  }

  return rtlWeeks;
};

/**
 * Builds a single Jalali month calendar grid (7 columns, Sat..Fri) for the `month` variant.
 */
export const buildMonthHeatmap = ({
  days,
  referenceDate,
  dailyGoalMinutes = 30
}: {
  days: ProgressDay[];
  referenceDate?: string;
  dailyGoalMinutes?: number;
}): MonthHeatmapGrid => {
  const byDate = new Map<string, ProgressDay>();
  for (const d of days) {
    byDate.set(d.date, d);
  }

  const ref = referenceDate
    ? parseIsoLocalDate(referenceDate)
    : days.length > 0
      ? parseIsoLocalDate(days[days.length - 1].date)
      : new Date();

  const monthStart = startOfMonth(ref);
  const monthEnd = endOfMonth(ref);
  const leadingEmpty = persianWeekdayIndex(monthStart);

  const cells: Array<HeatmapCell | null> = [];
  for (let i = 0; i < leadingEmpty; i += 1) {
    cells.push(null);
  }

  let cursor = monthStart;
  while (cursor <= monthEnd) {
    const iso = toLocalIsoDate(cursor);
    const day = byDate.get(iso);
    cells.push({
      iso,
      date: cursor,
      inRange: true,
      level: resolveLevel(day, dailyGoalMinutes),
      day,
      tooltip: formatHeatmapTooltip(cursor, day)
    });
    cursor = addDays(cursor, 1);
  }

  const monthTitle = toFaDigits(formatJalali(monthStart, 'MMMM yyyy', {locale: faIR}));
  return {monthTitle, cells};
};
