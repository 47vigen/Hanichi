import {Link} from '@tanstack/react-router';
import {AlertCircle} from 'lucide-react';
import {cn} from 'tailwind-variants';

import {AI_ERROR_COPY} from '@Practice/constants';

import {BidiText} from '@components/ui/BidiText';
import type {ApiError} from '@libs/Http';

export type AiErrorBannerProps = {
  error?: ApiError | null;
  message?: string | null;
  className?: string;
};

/**
 * Calm inline alert for AI endpoints; renders a direct link to `/settings/models`
 * on 409 (`ai_not_configured`) and 429 (quota exceeded).
 */
export const AiErrorBanner = ({error, message, className}: AiErrorBannerProps) => {
  const isQuota = error?.status === 429;
  const isNotConfigured = error?.status === 409 && error?.code === 'ai_not_configured';
  const isAwaitingAgent = error?.status === 409 && error?.code === 'awaiting_agent';

  const text = isQuota
    ? AI_ERROR_COPY.quotaExceeded
    : isAwaitingAgent
      ? AI_ERROR_COPY.awaitingAgent
      : isNotConfigured
        ? AI_ERROR_COPY.notConfigured
        : message?.trim() || error?.message || AI_ERROR_COPY.fallback;

  return (
    <div
      role="alert"
      className={cn(
        'flex items-start gap-2.5 rounded-2xl border border-danger/30 bg-danger-soft/60 p-4 text-sm text-danger',
        className
      )}
    >
      <AlertCircle className="mt-0.5 size-4 shrink-0" />
      <div className="flex flex-col items-start gap-1.5">
        <p className="leading-relaxed">{isQuota || isNotConfigured ? text : <BidiText>{text}</BidiText>}</p>
        {isAwaitingAgent ? (
          <Link to="/settings/mcp" className="font-bold text-ink underline underline-offset-4">
            {AI_ERROR_COPY.mcpSettingsLink}
          </Link>
        ) : (
          (isQuota || isNotConfigured) && (
            <Link to="/settings/models" className="font-bold text-ink underline underline-offset-4">
              {AI_ERROR_COPY.settingsLink}
            </Link>
          )
        )}
      </div>
    </div>
  );
};
