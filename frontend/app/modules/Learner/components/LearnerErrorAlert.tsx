import {Link} from '@tanstack/react-router';
import {AlertCircle} from 'lucide-react';
import {cn} from 'tailwind-variants';

import {ApiError} from '@libs/Http';

import {getLearnerErrorMessage} from '../constants';

export type LearnerErrorAlertProps = {
  error: unknown;
  className?: string;
};

/** Displays API errors for learner endpoints (memory, reflections, plan reviews, examples) with 409/429 handling. */
export const LearnerErrorAlert = ({error, className}: LearnerErrorAlertProps) => {
  if (!error) return null;

  const apiErr = error instanceof ApiError ? error : null;
  const isQuota = apiErr?.status === 429;
  const isAiNotConfigured = apiErr?.code === 'ai_not_configured';
  const isAwaitingAgent = apiErr?.code === 'awaiting_agent';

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
        {isQuota ? (
          <p>
            سهمیه‌ی رایگان امروزت تمام شده است. می‌توانی در{' '}
            <Link to="/settings/models" className="font-bold text-ink underline underline-offset-4">
              تنظیمات مدل‌ها
            </Link>{' '}
            کلید شخصی اضافه کنی یا فردا دوباره امتحان کنی.
          </p>
        ) : isAwaitingAgent ? (
          <p>
            این کار منتظر مدل متصل از طریق MCP است.{' '}
            <Link to="/settings/mcp" className="font-bold text-ink underline underline-offset-4">
              رفتن به اتصال MCP
            </Link>
          </p>
        ) : isAiNotConfigured ? (
          <p>
            مدل هوش مصنوعی تنظیم نشده است. می‌توانی در{' '}
            <Link to="/settings/models" className="font-bold text-ink underline underline-offset-4">
              تنظیمات مدل‌ها
            </Link>{' '}
            کلید اضافه کنی یا از طریق{' '}
            <Link to="/settings/mcp" className="font-bold text-ink underline underline-offset-4">
              تنظیمات MCP
            </Link>{' '}
            مدل خودت را وصل کنی.
          </p>
        ) : (
          <p>{getLearnerErrorMessage(error)}</p>
        )}
      </div>
    </div>
  );
};
