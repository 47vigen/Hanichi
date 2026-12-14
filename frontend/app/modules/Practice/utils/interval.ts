import {toFaNumber} from '@utils/number';

const MINUTE_MS = 60 * 1000;
const HOUR_MS = 60 * MINUTE_MS;
const DAY_MS = 24 * HOUR_MS;
const MONTH_MS = 30 * DAY_MS;
const YEAR_MS = 365 * DAY_MS;

/**
 * Formats an FSRS next-due ISO timestamp into a compact Persian interval
 * suitable for rating buttons (e.g. «۱۰ دقیقه», «۲ ساعت», «۳ روز», «۲ ماه»).
 */
export const formatIntervalFa = (dueIso: string, nowMs: number = Date.now()): string => {
  const dueMs = Date.parse(dueIso);
  if (Number.isNaN(dueMs)) return '';

  const diffMs = Math.max(0, dueMs - nowMs);
  if (diffMs < MINUTE_MS) return 'کمتر از ۱ دقیقه';

  if (diffMs < HOUR_MS) {
    const minutes = Math.max(1, Math.round(diffMs / MINUTE_MS));
    return `${toFaNumber(minutes)} دقیقه`;
  }

  if (diffMs < DAY_MS) {
    const hours = Math.max(1, Math.round(diffMs / HOUR_MS));
    return `${toFaNumber(hours)} ساعت`;
  }

  if (diffMs < MONTH_MS) {
    const days = Math.max(1, Math.round(diffMs / DAY_MS));
    return `${toFaNumber(days)} روز`;
  }

  if (diffMs < YEAR_MS) {
    const months = Math.max(1, Math.round(diffMs / MONTH_MS));
    return `${toFaNumber(months)} ماه`;
  }

  const years = Math.max(1, Math.round(diffMs / YEAR_MS));
  return `${toFaNumber(years)} سال`;
};

/**
 * Formats a card's due ISO timestamp as a friendly Persian relative label
 * for the cards management list (e.g. «آماده‌ی مرور», «۳ روز دیگه», «۲ روز پیش»).
 */
export const formatCardDueFa = (dueIso: string, nowMs: number = Date.now()): string => {
  const dueMs = Date.parse(dueIso);
  if (Number.isNaN(dueMs)) return '';

  const diffMs = dueMs - nowMs;
  if (diffMs <= MINUTE_MS) {
    if (diffMs >= -HOUR_MS) return 'آماده‌ی مرور';
    const overdue = formatIntervalFa(new Date(nowMs + Math.abs(diffMs)).toISOString(), nowMs);
    return `${overdue} عقب افتاده`;
  }

  return `${formatIntervalFa(dueIso, nowMs)} دیگه`;
};
