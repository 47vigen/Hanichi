import type {PriorityLevel} from '@API/Proxy/types';

export type PriorityOption = {
  value: PriorityLevel;
  label: string;
};

export const URGENCY_OPTIONS: PriorityOption[] = [
  {value: 'low', label: 'عجله‌ای ندارم'},
  {value: 'normal', label: 'معمولی'},
  {value: 'high', label: 'فوری'}
];

export const IMPORTANCE_OPTIONS: PriorityOption[] = [
  {value: 'low', label: 'کنجکاوی'},
  {value: 'normal', label: 'معمولی'},
  {value: 'high', label: 'خیلی مهم'}
];

export const URGENCY_LABELS: Record<PriorityLevel, string> = {
  low: 'عجله‌ای ندارم',
  normal: 'معمولی',
  high: 'فوری'
};

export const IMPORTANCE_LABELS: Record<PriorityLevel, string> = {
  low: 'کنجکاوی',
  normal: 'معمولی',
  high: 'خیلی مهم'
};

export const PRIORITY_HINT = 'پروژه‌های فوری‌تر و مهم‌تر در برنامه‌ی روزانه‌ات اولویت می‌گیرند.';

export const HIGH_URGENCY_BADGE = {
  label: 'فوری',
  variant: 'danger' as const
};

export const HIGH_IMPORTANCE_BADGE = {
  label: 'مهم',
  variant: 'accent' as const
};
