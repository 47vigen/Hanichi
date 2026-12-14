import {format as formatJalali} from 'date-fns-jalali';
import {faIR} from 'date-fns-jalali/locale';

import {toFaDigits} from './number';

const rtf = new Intl.RelativeTimeFormat('fa', {numeric: 'auto'});

const UNITS: Array<[Intl.RelativeTimeFormatUnit, number]> = [
  ['year', 365 * 24 * 60 * 60],
  ['month', 30 * 24 * 60 * 60],
  ['week', 7 * 24 * 60 * 60],
  ['day', 24 * 60 * 60],
  ['hour', 60 * 60],
  ['minute', 60]
];

/** Formats an ISO timestamp as a short Persian relative date (e.g. «۲ ساعت پیش», «دیروز»). */
export const formatRelativeTimeFa = (iso: string): string => {
  const time = Date.parse(iso);
  if (Number.isNaN(time)) return '';

  const diffSeconds = Math.round((time - Date.now()) / 1000);
  if (Math.abs(diffSeconds) < 45) return 'همین الان';

  for (const [unit, secondsInUnit] of UNITS) {
    if (Math.abs(diffSeconds) >= secondsInUnit) {
      return rtf.format(Math.round(diffSeconds / secondsInUnit), unit);
    }
  }
  return rtf.format(diffSeconds, 'second');
};

/** Parses a YYYY-MM-DD date string into a local Date without UTC midnight drift. */
const parseLocalDate = (dateStr: string): Date | null => {
  const match = /^(\d{4})-(\d{2})-(\d{2})/.exec(dateStr);
  if (match) {
    const [, year, month, day] = match;
    return new Date(Number(year), Number(month) - 1, Number(day));
  }
  const parsed = new Date(dateStr);
  return Number.isNaN(parsed.getTime()) ? null : parsed;
};

/** Formats an ISO date (YYYY-MM-DD or ISO timestamp) as a Jalali date, e.g. «۲۴ آذر ۱۴۰۵». */
export const formatJalaliDateFa = (isoDate: string, pattern = 'd MMMM yyyy'): string => {
  const date = parseLocalDate(isoDate);
  if (!date) return '';
  return toFaDigits(formatJalali(date, pattern, {locale: faIR}));
};

/** Formats a Jalali date with weekday for the Today header, e.g. «دوشنبه ۲۴ آذر». */
export const formatJalaliTodayFa = (isoDate: string): string => formatJalaliDateFa(isoDate, 'EEEE d MMMM');

/** Returns the browser's IANA time zone (falls back to Asia/Tehran). */
export const getUserTimeZone = (): string => {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || 'Asia/Tehran';
  } catch {
    return 'Asia/Tehran';
  }
};

/** Formats a local Date as YYYY-MM-DD without UTC timezone shift. */
export const toLocalIsoDate = (date: Date): string => {
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, '0');
  const day = String(date.getDate()).padStart(2, '0');
  return `${year}-${month}-${day}`;
};

/** Returns the local YYYY-MM-DD date `days` days ago (0 = today). */
export const daysAgoIsoDate = (days: number): string => {
  const d = new Date();
  d.setHours(0, 0, 0, 0);
  d.setDate(d.getDate() - days);
  return toLocalIsoDate(d);
};
