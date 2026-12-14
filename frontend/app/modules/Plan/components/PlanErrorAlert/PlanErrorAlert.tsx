import {Link} from '@tanstack/react-router';
import {AlertCircle} from 'lucide-react';
import {cn} from 'tailwind-variants';

import {ApiError} from '@libs/Http';

export type PlanErrorAlertProps = {
  error: unknown;
  projectId?: string;
  className?: string;
};

/** Displays API errors for plan & lesson actions with helpful links for known 409/429 cases. */
export const PlanErrorAlert = ({error, projectId, className}: PlanErrorAlertProps) => {
  if (!error) return null;

  const apiErr = error instanceof ApiError ? error : null;

  return (
    <div
      role="alert"
      className={cn(
        'flex items-start gap-2.5 rounded-2xl border border-danger/25 bg-danger-soft px-4 py-3 text-sm text-danger',
        className
      )}
    >
      <AlertCircle className="mt-0.5 size-4 shrink-0" />
      <div className="flex flex-col gap-1 leading-relaxed">
        {apiErr?.status === 429 ? (
          <p>
            سهمیه‌ی رایگان امروزت تمام شده است. می‌توانی در{' '}
            <Link to="/settings/models" className="font-bold text-ink underline underline-offset-4">
              تنظیمات مدل‌ها
            </Link>{' '}
            کلید شخصی اضافه کنی یا فردا دوباره امتحان کنی.
          </p>
        ) : apiErr?.code === 'awaiting_agent' ? (
          <p>
            این کار منتظر مدل متصل از طریق MCP است.{' '}
            <Link to="/settings/mcp" className="font-bold text-ink underline underline-offset-4">
              رفتن به اتصال MCP
            </Link>
          </p>
        ) : apiErr?.code === 'ai_not_configured' ? (
          <p>
            مدل هوش مصنوعی تنظیم نشده است.{' '}
            <Link to="/settings/models" className="font-bold text-ink underline underline-offset-4">
              رفتن به تنظیمات مدل‌ها
            </Link>
          </p>
        ) : apiErr?.code === 'assessment_incomplete' ? (
          <p>
            ابتدا باید تعیین سطح را کامل کنی.{' '}
            {projectId && (
              <Link
                to="/projects/$projectId/assessment"
                params={{projectId}}
                className="font-bold text-ink underline underline-offset-4"
              >
                ادامه‌ی تعیین سطح
              </Link>
            )}
          </p>
        ) : (
          <p>{apiErr?.message || 'خطایی پیش آمد. دوباره تلاش کن.'}</p>
        )}
      </div>
    </div>
  );
};
