import {ApiError} from '@libs/Http';
import {toFaDigits} from '@utils/number';

const GROUP_ERROR_MESSAGES: Record<string, string> = {
  already_member: 'شما هم‌اکنون عضو این گروه هستید.',
  already_requested: 'قبلاً برای این گروه درخواست عضویت ارسال کرده‌اید.',
  request_already_pending: 'درخواست عضویت شما برای این گروه همچنان در انتظار بررسی است.',
  group_is_private: 'این گروه خصوصی است و برای پیوستن باید درخواست عضویت بفرستید.',
  group_is_public: 'این گروه عمومی است و می‌توانید مستقیم به آن بپیوندید.',
  plan_not_ready: 'اول برنامهٔ این پروژه باید آماده باشد.',
  content_not_ready: 'اول همهٔ درس‌ها و تمرین‌های پروژه باید ساخته شده باشند.',
  owner_cannot_rate: 'مالک گروه نمی‌تواند به گروه خودش امتیاز بدهد.',
  quota_exceeded: 'به سقف مجاز رسیده‌اید. کمی بعد دوباره تلاش کنید.',
  rate_limited: 'تعداد درخواست‌های شما زیاد است. لطفاً کمی بعد دوباره تلاش کنید.'
};

export const formatRatingFa = (avg: number): string => {
  const fixed = avg.toFixed(1).replace('.', '٫');
  return toFaDigits(fixed);
};

export const getGroupErrorMessage = (error: unknown, fallback: string): string => {
  if (error instanceof ApiError) {
    if (error.code in GROUP_ERROR_MESSAGES) {
      return GROUP_ERROR_MESSAGES[error.code]!;
    }
    if (error.status === 409) {
      return error.message || 'این عملیات با وضعیت فعلی گروه تداخل دارد.';
    }
    if (error.status === 429) {
      return error.message || 'تعداد درخواست‌ها یا سهمیه‌ی مجاز تکمیل شده است. کمی بعد دوباره تلاش کنید.';
    }
    if (error.status === 403) {
      return error.message || 'دسترسی لازم برای انجام این کار را ندارید.';
    }
    if (error.status === 404) {
      return error.message || 'مورد درخواستی پیدا نشد.';
    }
    return error.message || fallback;
  }
  if (error instanceof Error) return error.message;
  return fallback;
};

export const getConvertToGroupErrorMessage = (error: unknown): string => {
  if (error instanceof ApiError) {
    if (error.status === 409 && error.code === 'plan_not_ready') {
      return 'اول برنامهٔ این پروژه باید آماده باشد';
    }
    return getGroupErrorMessage(error, 'تبدیل پروژه به گروه انجام نشد.');
  }
  return getGroupErrorMessage(error, 'تبدیل پروژه به گروه انجام نشد.');
};
