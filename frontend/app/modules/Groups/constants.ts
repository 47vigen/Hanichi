import type {GroupAccess, GroupCategory, GroupSort, JoinRequestStatus} from '@API/Proxy/types';

import type {BadgeProps} from '@components/ui/Badge';
import type {SelectOption} from '@components/ui/Select';

export const GROUP_CATEGORY_ORDER: ReadonlyArray<GroupCategory> = [
  'language',
  'programming',
  'science',
  'math',
  'art',
  'business',
  'personal_growth',
  'exam',
  'other'
];

export const GROUP_CATEGORY_LABELS: Record<GroupCategory, string> = {
  language: 'زبان',
  programming: 'برنامه‌نویسی',
  science: 'علوم',
  math: 'ریاضی',
  art: 'هنر',
  business: 'کسب‌وکار',
  personal_growth: 'رشد فردی',
  exam: 'کنکور و آزمون',
  other: 'سایر'
};

export const GROUP_CATEGORY_OPTIONS: SelectOption[] = GROUP_CATEGORY_ORDER.map((category) => ({
  id: category,
  label: GROUP_CATEGORY_LABELS[category]
}));

export const GROUP_ACCESS_ORDER: ReadonlyArray<GroupAccess> = ['public', 'private'];

export const GROUP_ACCESS_META: Record<GroupAccess, {label: string; description: string}> = {
  public: {
    label: 'عمومی',
    description: 'همه می‌توانند جزئیات و پروژه‌های گروه را ببینند و مستقیم بپیوندند.'
  },
  private: {
    label: 'خصوصی',
    description: 'جزئیات و پروژه‌ها پنهان است و پیوستن فقط با تأیید مدیر یا لینک دعوت ممکن است.'
  }
};

export const GROUP_SORT_OPTIONS: ReadonlyArray<{value: GroupSort; label: string}> = [
  {value: 'popular', label: 'محبوب‌ترین'},
  {value: 'rating', label: 'بیشترین امتیاز'},
  {value: 'new', label: 'جدیدترین'}
];

export const GROUP_ACCESS_FILTER_OPTIONS: ReadonlyArray<{value: 'all' | GroupAccess; label: string}> = [
  {value: 'all', label: 'همه'},
  {value: 'public', label: 'عمومی'},
  {value: 'private', label: 'خصوصی'}
];

export const JOIN_REQUEST_STATUS_META: Record<
  JoinRequestStatus,
  {label: string; variant: BadgeProps['variant']}
> = {
  pending: {label: 'در انتظار بررسی', variant: 'accent'},
  approved: {label: 'تأیید شده', variant: 'success'},
  rejected: {label: 'رد شده', variant: 'danger'},
  cancelled: {label: 'لغو شده', variant: 'neutral'}
};

export const MAX_GROUP_DESCRIPTION_LENGTH = 600;
export const MAX_JOIN_REQUEST_MESSAGE_LENGTH = 300;
export const MAX_RATING_COMMENT_LENGTH = 300;
