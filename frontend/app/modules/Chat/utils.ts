import {ApiError} from '@libs/Http';
import {daysAgoIsoDate, formatJalaliDateFa, toLocalIsoDate} from '@utils/date';
import {toFaDigits} from '@utils/number';

const CHAT_ERROR_MESSAGES: Record<string, string> = {
  no_shared_group: 'فقط با هم‌گروهی‌هایت می‌توانی پیام بدهی.',
  rate_limited: 'تعداد پیام‌های ارسالی زیاد است. کمی بعد دوباره تلاش کن.',
  quota_exceeded: 'به سقف مجاز رسیده‌اید. کمی بعد دوباره تلاش کن.'
};

export const getChatErrorMessage = (error: unknown, fallback: string): string => {
  if (error instanceof ApiError) {
    if (error.code in CHAT_ERROR_MESSAGES) {
      return CHAT_ERROR_MESSAGES[error.code]!;
    }
    if (error.status === 403) {
      return error.message || 'فقط با هم‌گروهی‌هایت می‌توانی پیام بدهی.';
    }
    if (error.status === 429) {
      return error.message || 'تعداد پیام‌های ارسالی زیاد است. کمی بعد دوباره تلاش کن.';
    }
    if (error.status === 404) {
      return error.message || 'این گفتگو پیدا نشد.';
    }
    return error.message || fallback;
  }
  if (error instanceof Error) return error.message;
  return fallback;
};

export const formatMessageTimeFa = (iso: string): string => {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return '';
  const hours = String(date.getHours()).padStart(2, '0');
  const minutes = String(date.getMinutes()).padStart(2, '0');
  return toFaDigits(`${hours}:${minutes}`);
};

export const getDayKey = (iso: string): string => {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return '';
  return toLocalIsoDate(date);
};

export const formatDaySeparatorFa = (iso: string): string => {
  const key = getDayKey(iso);
  if (!key) return '';
  if (key === daysAgoIsoDate(0)) return 'امروز';
  if (key === daysAgoIsoDate(1)) return 'دیروز';
  return formatJalaliDateFa(key, 'EEEE d MMMM yyyy');
};

export const generateClientId = (): string => {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID();
  }
  return `c-${Date.now()}-${Math.random().toString(36).slice(2, 10)}`;
};
