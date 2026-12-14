import type {ProjectStatus, SourceStatus} from '@API/Proxy/types';

import type {BadgeProps} from '@components/ui/Badge';

type StatusMeta = {
  label: string;
  variant: NonNullable<BadgeProps['variant']>;
};

export const PROJECT_STATUS_META: Record<ProjectStatus, StatusMeta> = {
  draft: {label: 'در حال آماده‌سازی', variant: 'neutral'},
  assessing: {label: 'تعیین سطح', variant: 'accent'},
  planned: {label: 'برنامه‌ریزی‌شده', variant: 'ink'},
  active: {label: 'فعال', variant: 'success'},
  archived: {label: 'بایگانی', variant: 'neutral'}
};

export const SOURCE_STATUS_META: Record<SourceStatus, StatusMeta> = {
  queued: {label: 'در صف', variant: 'neutral'},
  processing: {label: 'در حال خواندن', variant: 'accent'},
  ready: {label: 'آماده', variant: 'success'},
  failed: {label: 'ناموفق', variant: 'danger'}
};
