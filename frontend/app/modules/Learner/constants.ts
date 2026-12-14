import type {MemoryItemKind, PlanChangeKind, PlanChangeStatus, PlanReviewStatus} from '@API/Proxy/types';

import {ApiError} from '@libs/Http';

export const MEMORY_ITEM_KIND_ORDER: readonly MemoryItemKind[] = [
  'strength',
  'weakness',
  'preference',
  'habit',
  'goal',
  'note'
] as const;

export const MEMORY_ITEM_KIND_META: Record<
  MemoryItemKind,
  {label: string; pluralLabel: string; description: string}
> = {
  strength: {
    label: 'نقطه‌ی قوت',
    pluralLabel: 'نقطه‌های قوت',
    description: 'مفاهیم و مهارت‌هایی که در آن‌ها عملکرد خوبی داری'
  },
  weakness: {
    label: 'نقطه‌ی ضعف',
    pluralLabel: 'نقطه‌های ضعف',
    description: 'بخش‌هایی که هنوز نیاز به تمرین و مرور بیشتر دارند'
  },
  preference: {
    label: 'ترجیح',
    pluralLabel: 'ترجیح‌ها',
    description: 'سبک آموزش، مثال‌ها و توضیحاتی که برایت بهتر کار می‌کند'
  },
  habit: {
    label: 'عادت',
    pluralLabel: 'عادت‌ها',
    description: 'الگوی مطالعه و ریتم یادگیری تو'
  },
  goal: {
    label: 'هدف',
    pluralLabel: 'هدف‌ها',
    description: 'چیزهایی که می‌خواهی در یادگیری به آن‌ها برسی'
  },
  note: {
    label: 'یادداشت',
    pluralLabel: 'یادداشت‌ها',
    description: 'نکته‌های متفرقه که می‌خواهی هنی در خاطر داشته باشد'
  }
};

export const PLAN_CHANGE_KIND_META: Record<
  PlanChangeKind,
  {label: string; tone: 'accent' | 'danger' | 'neutral' | 'success'}
> = {
  add_step: {label: 'افزودن قدم', tone: 'success'},
  remove_step: {label: 'حذف قدم', tone: 'danger'},
  move_step: {label: 'جابه‌جایی قدم', tone: 'accent'},
  edit_step: {label: 'ویرایش قدم', tone: 'accent'},
  add_task: {label: 'افزودن کار', tone: 'success'},
  remove_task: {label: 'حذف کار', tone: 'danger'}
};

export const PLAN_CHANGE_STATUS_META: Record<
  PlanChangeStatus,
  {label: string; variant: 'neutral' | 'success' | 'danger'}
> = {
  proposed: {label: 'پیشنهادشده', variant: 'neutral'},
  applied: {label: 'اعمال شد', variant: 'success'},
  rejected: {label: 'رد شد', variant: 'neutral'}
};

export const PLAN_REVIEW_STATUS_META: Record<
  PlanReviewStatus,
  {label: string; variant: 'neutral' | 'accent' | 'success' | 'danger'}
> = {
  generating: {label: 'در حال آماده‌سازی', variant: 'accent'},
  ready: {label: 'آماده‌ی بررسی', variant: 'accent'},
  applied: {label: 'اعمال شد', variant: 'success'},
  dismissed: {label: 'رد شد', variant: 'neutral'},
  failed: {label: 'ناموفق', variant: 'danger'}
};

export const LEARNER_CONFLICT_MESSAGES: Record<string, string> = {
  memory_updating: 'حافظه در حال به‌روزرسانی است. لطفاً کمی صبر کن.',
  ai_not_configured: 'مدل هوش مصنوعی تنظیم نشده است.',
  awaiting_agent: 'این کار منتظر مدل متصل از طریق MCP است',
  plan_not_ready: 'برنامه‌ی این پروژه هنوز آماده نیست.',
  review_generating: 'بازبینی برنامه در حال آماده شدن است.',
  review_not_ready: 'این بازبینی آماده‌ی تصمیم‌گیری نیست یا قبلاً بررسی شده است.',
  plan_changed: 'برنامه‌ی پروژه پس از این بازبینی تغییر کرده است؛ برای پیشنهادهای تازه یک بازبینی جدید بساز.',
  examples_generating: 'پیدا کردن مثال‌ها در حال انجام است. کمی صبر کن.'
};

export function getLearnerErrorMessage(error: unknown, fallback = 'خطایی پیش آمد. دوباره تلاش کن.'): string {
  if (error instanceof ApiError) {
    if (error.status === 429) {
      return 'سهمیه‌ی رایگان امروزت تمام شده است. می‌توانی در تنظیمات مدل‌ها کلید شخصی اضافه کنی یا فردا دوباره امتحان کنی.';
    }
    const mapped = LEARNER_CONFLICT_MESSAGES[error.code];
    if (mapped) return mapped;
    return error.message || fallback;
  }
  if (error instanceof Error && error.message) return error.message;
  return fallback;
}
