import {useQueryClient} from '@tanstack/react-query';
import {Link} from '@tanstack/react-router';
import {
  AlertCircle,
  ChevronDown,
  ChevronLeft,
  ExternalLink,
  Loader2,
  RefreshCw,
  Sparkles
} from 'lucide-react';
import {Button as AriaButton, Disclosure, DisclosurePanel} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import {getGetShareReadinessQueryKey, useGenerateAllContent} from '@API/Proxy/endpoints/groups/groups';
import type {ContentProgress, MissingContent, ShareReadiness} from '@API/Proxy/types';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {ProgressBar} from '@components/ui/ProgressBar';
import {ApiError} from '@libs/Http';
import {toFaNumber} from '@utils/number';

import {hasFailedContent, hasGeneratingContent} from './utils';

const ContentProgressRow = ({
  label,
  progress,
  emptyLabel
}: {
  label: string;
  progress: ContentProgress;
  emptyLabel: string;
}) => {
  const {ready, total, generating, failed} = progress;
  const valueLabel = total === 0 ? emptyLabel : `${toFaNumber(ready)} از ${toFaNumber(total)} آماده`;

  return (
    <div className="flex flex-col gap-1.5">
      <ProgressBar
        label={label}
        valueLabel={valueLabel}
        value={total === 0 ? 1 : ready}
        maxValue={total === 0 ? 1 : total}
        size="sm"
        tone={failed > 0 && generating === 0 ? 'danger' : 'accent'}
      />
      {(generating > 0 || failed > 0) && (
        <div className="flex flex-wrap items-center gap-3 text-xs font-semibold">
          {generating > 0 && (
            <span className="inline-flex items-center gap-1 text-accent">
              <Loader2 className="size-3 animate-spin motion-reduce:animate-none" aria-hidden="true" />
              {toFaNumber(generating)} در حال ساخت
            </span>
          )}
          {failed > 0 && (
            <span className="inline-flex items-center gap-1 text-danger">
              <AlertCircle className="size-3" aria-hidden="true" />
              {toFaNumber(failed)} ناموفق
            </span>
          )}
        </div>
      )}
    </div>
  );
};

const MissingItemBadge = ({state}: {state: MissingContent['state']}) => {
  if (state === 'generating') {
    return (
      <Badge variant="accent">
        <Loader2 className="size-3 animate-spin motion-reduce:animate-none" aria-hidden="true" />
        در حال ساخت
      </Badge>
    );
  }
  if (state === 'failed') {
    return <Badge variant="danger">ناموفق</Badge>;
  }
  return <Badge variant="neutral">ساخته‌نشده</Badge>;
};

const GenerateAllErrorAlert = ({error, onNavigate}: {error: unknown; onNavigate?: () => void}) => {
  const apiErr = error instanceof ApiError ? error : null;
  const isAiNotConfigured = apiErr?.status === 409 && apiErr.code === 'ai_not_configured';
  const isAwaitingAgent = apiErr?.status === 409 && apiErr.code === 'awaiting_agent';
  const isRateLimited = apiErr?.status === 429;

  return (
    <div
      role="alert"
      className="flex items-start gap-2.5 rounded-2xl border border-danger/25 bg-danger-soft px-4 py-3 text-sm text-danger"
    >
      <AlertCircle className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
      <div className="flex flex-col gap-1.5 leading-relaxed">
        {isAiNotConfigured ? (
          <>
            <p>مدل هوش مصنوعی تنظیم نشده است. برای ساخت خودکار محتوا، یک مدل یا اتصال MCP تنظیم کنید.</p>
            <div className="flex flex-wrap items-center gap-3">
              <Link
                to="/settings/models"
                onClick={onNavigate}
                className="font-bold text-ink underline underline-offset-4"
              >
                تنظیمات مدل‌ها
              </Link>
              <Link
                to="/settings/mcp"
                onClick={onNavigate}
                className="font-bold text-ink underline underline-offset-4"
              >
                تنظیمات MCP
              </Link>
            </div>
          </>
        ) : isAwaitingAgent ? (
          <p>
            این کار منتظر مدل متصل از طریق MCP است.{' '}
            <Link
              to="/settings/mcp"
              onClick={onNavigate}
              className="font-bold text-ink underline underline-offset-4"
            >
              تنظیمات MCP
            </Link>
          </p>
        ) : isRateLimited ? (
          <p>
            سهمیه‌ی رایگان یا سقف درخواست‌ها تکمیل شده است. می‌توانی در{' '}
            <Link
              to="/settings/models"
              onClick={onNavigate}
              className="font-bold text-ink underline underline-offset-4"
            >
              تنظیمات مدل‌ها
            </Link>{' '}
            کلید شخصی اضافه کنی یا کمی بعد دوباره تلاش کنی.
          </p>
        ) : (
          <p>{apiErr?.message || 'شروع ساخت محتوا انجام نشد. دوباره تلاش کنید.'}</p>
        )}
      </div>
    </div>
  );
};

export type ShareReadinessPanelProps = {
  projectId: string;
  readiness: ShareReadiness;
  onNavigate?: () => void;
  className?: string;
};

export const ShareReadinessPanel = ({
  projectId,
  readiness,
  onNavigate,
  className
}: ShareReadinessPanelProps) => {
  const queryClient = useQueryClient();

  const generateAll = useGenerateAllContent({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 202) {
          queryClient.setQueryData(getGetShareReadinessQueryKey(projectId), {
            status: 200 as const,
            data: res.data,
            headers: res.headers
          });
        } else {
          void queryClient.invalidateQueries({queryKey: getGetShareReadinessQueryKey(projectId)});
        }
      }
    }
  });

  const isGenerating = generateAll.isPending || hasGeneratingContent(readiness);
  const hasFailed = hasFailedContent(readiness);

  return (
    <div
      className={cn(
        'motion-fade flex flex-col gap-4 rounded-2xl border border-line bg-paper/70 p-4 sm:p-5',
        className
      )}
    >
      <div className="flex flex-col gap-1.5">
        <div className="flex items-center gap-2 text-ink">
          <Sparkles className="size-4 shrink-0 text-accent" aria-hidden="true" />
          <h3 className="text-sm font-black">اول همهٔ محتوای پروژه باید ساخته شود</h3>
        </div>
        <p className="text-xs leading-relaxed text-ink-soft">
          گروه‌ها محتوای مشترک دارند؛ فلش‌کارت‌ها و آزمون‌ها برای هر نفر جدا ساخته می‌شوند، اما درس‌ها و تمرین‌ها
          باید پیش از ساختن گروه کامل باشند.
        </p>
      </div>

      {!readiness.planReady && (
        <div className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-line bg-surface px-3.5 py-2.5 text-xs text-ink-soft">
          <span>برنامه‌ی این پروژه هنوز آماده نشده است.</span>
          <Link
            to="/projects/$projectId"
            params={{projectId}}
            onClick={onNavigate}
            className="inline-flex items-center gap-1 font-bold text-ink underline underline-offset-4"
          >
            رفتن به پروژه
            <ExternalLink className="size-3" aria-hidden="true" />
          </Link>
        </div>
      )}

      <div className="flex flex-col gap-3 rounded-xl border border-line bg-surface p-3.5">
        <ContentProgressRow label="درس‌ها" progress={readiness.lessons} emptyLabel="بدون درس" />
        <ContentProgressRow label="تمرین‌ها" progress={readiness.exercises} emptyLabel="بدون تمرین" />
      </div>

      {readiness.missing.length > 0 && (
        <Disclosure className="overflow-hidden rounded-xl border border-line bg-surface">
          {({isExpanded}) => (
            <>
              <AriaButton
                slot="trigger"
                className="flex w-full cursor-pointer items-center justify-between gap-2 px-3.5 py-2.5 text-start text-xs font-bold text-ink transition outline-none hover:bg-paper/70 focus-visible:ring-4 focus-visible:ring-inset focus-visible:ring-accent/30"
              >
                <span>موارد باقی‌مانده ({toFaNumber(readiness.missing.length)})</span>
                <ChevronDown
                  className={cn(
                    'size-4 text-ink-soft transition-transform duration-200 motion-reduce:transition-none',
                    isExpanded && 'rotate-180'
                  )}
                  aria-hidden="true"
                />
              </AriaButton>
              <DisclosurePanel className="motion-disclosure-panel border-t border-line">
                <ul className="max-h-52 divide-y divide-line overflow-y-auto">
                  {readiness.missing.map((item) => (
                    <li key={item.taskId}>
                      <Link
                        to="/tasks/$taskId"
                        params={{taskId: item.taskId}}
                        onClick={onNavigate}
                        className="flex items-center justify-between gap-2 px-3.5 py-2.5 text-xs transition hover:bg-paper/70 focus-visible:bg-paper focus-visible:outline-none"
                      >
                        <span className="flex min-w-0 flex-wrap items-center gap-1 text-ink">
                          <span className="truncate font-semibold text-ink-soft">
                            <BidiText>{item.stepTitle}</BidiText>
                          </span>
                          <ChevronLeft className="size-3.5 shrink-0 text-ink-soft/60" aria-hidden="true" />
                          <span className="truncate font-bold text-ink">
                            <BidiText>{item.taskTitle}</BidiText>
                          </span>
                        </span>
                        <span className="flex shrink-0 items-center gap-1.5">
                          <MissingItemBadge state={item.state} />
                          <ExternalLink className="size-3.5 text-ink-soft/70" aria-hidden="true" />
                        </span>
                      </Link>
                    </li>
                  ))}
                </ul>
              </DisclosurePanel>
            </>
          )}
        </Disclosure>
      )}

      {!isGenerating && hasFailed && !generateAll.error && (
        <div
          role="status"
          className="flex items-center gap-2 rounded-xl border border-danger/25 bg-danger-soft px-3.5 py-2.5 text-xs font-medium text-danger"
        >
          <AlertCircle className="size-4 shrink-0" aria-hidden="true" />
          <span>ساخت بخشی از محتوا ناموفق بود. می‌توانی دوباره تلاش کنی.</span>
        </div>
      )}

      {generateAll.error && <GenerateAllErrorAlert error={generateAll.error} onNavigate={onNavigate} />}

      <div className="flex flex-wrap items-center justify-between gap-2">
        <Button
          type="button"
          variant="primary"
          size="sm"
          isDisabled={!readiness.planReady || isGenerating}
          onPress={() => {
            generateAll.reset();
            generateAll.mutate({projectId});
          }}
        >
          {isGenerating ? (
            <Loader2 className="size-4 animate-spin motion-reduce:animate-none" aria-hidden="true" />
          ) : hasFailed ? (
            <RefreshCw className="size-4" aria-hidden="true" />
          ) : (
            <Sparkles className="size-4" aria-hidden="true" />
          )}
          {isGenerating
            ? 'در حال ساخت موارد باقی‌مانده…'
            : hasFailed
              ? 'تلاش دوباره برای ساخت موارد باقی‌مانده'
              : 'ساختن همهٔ موارد باقی‌مانده با AI'}
        </Button>

        {isGenerating && (
          <span aria-live="polite" className="text-xs font-medium text-ink-soft">
            وضعیت هر ۴ ثانیه به‌روزرسانی می‌شود…
          </span>
        )}
      </div>
    </div>
  );
};
