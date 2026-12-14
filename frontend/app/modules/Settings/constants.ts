import type {AiSettingSource, AiTier} from '@API/Proxy/types';

import type {BadgeProps} from '@components/ui/Badge';

export const TIER_ORDER: AiTier[] = ['strong', 'medium', 'weak'];

export const TIER_META: Record<AiTier, {title: string; description: string}> = {
  strong: {
    title: 'قوی',
    description: 'مصاحبه‌ی آشنایی، تعیین سطح، طراحی نقشه و برنامه، و تصحیح تشریحی'
  },
  medium: {
    title: 'متوسط',
    description: 'توضیح مفاهیم، ساخت سؤال آزمون، و پرسش‌وپاسخ در حین مطالعه'
  },
  weak: {
    title: 'سبک',
    description: 'ساخت فلش‌کارت، ترجمه‌های کوتاه، و خلاصه‌سازی'
  }
};

export const SOURCE_META: Record<AiSettingSource, {label: string; variant: BadgeProps['variant']}> = {
  user: {label: 'کلید شخصی', variant: 'ink'},
  default: {label: 'کلید پیش‌فرض سرور', variant: 'accent'},
  none: {label: 'تنظیم نشده', variant: 'neutral'}
};
