import {ApiError} from '@libs/Http';
import {toFaNumber} from '@utils/number';

import {INVITE_ERROR_MESSAGES, TEAM_PROJECT_ERROR_MESSAGES} from './constants';

export const isTeamManagerRole = (role?: string | null): boolean => role === 'owner' || role === 'manager';

export const formatPercentFa = (ratio?: number | null): string => {
  if (ratio == null || Number.isNaN(ratio)) return '—';
  const clamped = Math.max(0, Math.min(1, ratio));
  return `${toFaNumber(Math.round(clamped * 100))}٪`;
};

export const getInviteErrorMessage = (error: unknown): string => {
  if (error instanceof ApiError) {
    if (error.code in INVITE_ERROR_MESSAGES) {
      return INVITE_ERROR_MESSAGES[error.code]!;
    }
    if (error.status === 404) {
      return INVITE_ERROR_MESSAGES.not_found!;
    }
    return error.message;
  }
  if (error instanceof Error) return error.message;
  return 'دریافت اطلاعات دعوت انجام نشد.';
};

export const getTeamProjectErrorMessage = (error: unknown): string => {
  if (error instanceof ApiError) {
    if (error.code in TEAM_PROJECT_ERROR_MESSAGES) {
      return TEAM_PROJECT_ERROR_MESSAGES[error.code]!;
    }
    if (error.status === 403) {
      return 'فقط مدیران گروه می‌توانند پروژه اضافه کنند.';
    }
    return error.message;
  }
  if (error instanceof Error) return error.message;
  return 'افزودن پروژه انجام نشد.';
};

export const getTeamMutationErrorMessage = (error: unknown, fallback: string): string => {
  if (error instanceof ApiError) {
    if (error.status === 403) {
      return 'دسترسی لازم برای انجام این کار را ندارید.';
    }
    return error.message || fallback;
  }
  if (error instanceof Error) return error.message;
  return fallback;
};
