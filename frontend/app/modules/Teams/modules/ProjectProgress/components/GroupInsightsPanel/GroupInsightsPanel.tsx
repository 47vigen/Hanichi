import {useQueryClient} from '@tanstack/react-query';
import {Link} from '@tanstack/react-router';
import {AlertCircle, Info, Loader2, Sparkles, Users} from 'lucide-react';
import {type ReactNode} from 'react';

import {
  getGetTeamProjectInsightsQueryKey,
  useGetTeamProjectInsights,
  useRefreshTeamProjectInsights
} from '@API/Proxy/endpoints/teams/teams';
import {MarkdownContent} from '@Reader/components/MarkdownContent';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {ProgressBar} from '@components/ui/ProgressBar';
import {formatRelativeTimeFa} from '@utils/date';
import {toFaNumber} from '@utils/number';

const POLL_INTERVAL_MS = 4000;

export type GroupInsightsPanelProps = {
  teamId: string;
  teamProjectId: string;
};

const ListSection = ({
  title,
  isEmpty,
  emptyText,
  children
}: {
  title: string;
  isEmpty: boolean;
  emptyText: string;
  children: ReactNode;
}) => (
  <section className="flex flex-col gap-3">
    <h3 className="text-sm font-black text-ink">{title}</h3>
    {isEmpty ? (
      <p className="rounded-2xl bg-paper/50 px-4 py-3 text-xs text-ink-soft">{emptyText}</p>
    ) : (
      children
    )}
  </section>
);

/** Aggregate-only AI insights for managers of a team project. Renders nothing on 403. */
export const GroupInsightsPanel = ({teamId, teamProjectId}: GroupInsightsPanelProps) => {
  const queryClient = useQueryClient();

  const insightsQuery = useGetTeamProjectInsights(teamId, teamProjectId, {
    query: {
      retry: false,
      refetchInterval: (query) => {
        const res = query.state.data;
        return res?.status === 200 && res.data.status === 'updating' ? POLL_INTERVAL_MS : false;
      }
    }
  });

  const refreshMutation = useRefreshTeamProjectInsights({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 202) {
          queryClient.setQueryData(getGetTeamProjectInsightsQueryKey(teamId, teamProjectId), {
            status: 200 as const,
            data: res.data,
            headers: res.headers
          });
        }
      }
    }
  });

  if (insightsQuery.error?.status === 403) return null;

  const insights = insightsQuery.data?.status === 200 ? insightsQuery.data.data : undefined;
  const isUpdating = insights?.status === 'updating' || refreshMutation.isPending;

  if (insightsQuery.isPending) {
    return <Card className="h-56 animate-pulse bg-surface/70 motion-reduce:animate-none" />;
  }

  if (!insights) {
    return (
      <Card className="flex items-center gap-2 p-5 text-sm text-danger">
        <AlertCircle className="size-4 shrink-0" aria-hidden="true" />
        <span>دریافت بینش‌های گروه انجام نشد.</span>
        <Button type="button" variant="outline" size="sm" onPress={() => void insightsQuery.refetch()}>
          تلاش دوباره
        </Button>
      </Card>
    );
  }

  const refreshError = refreshMutation.error;
  const refreshErrorText =
    refreshError?.status === 429 ? (
      'سهمیه‌ی امروز تمام شده است؛ بعداً دوباره امتحان کن.'
    ) : refreshError?.status === 409 ? (
      <>
        مدل هوش مصنوعی تنظیم نشده است؛{' '}
        <Link to="/settings/models" className="font-bold text-ink underline underline-offset-4">
          تنظیمات مدل‌ها
        </Link>{' '}
        یا{' '}
        <Link to="/settings/mcp" className="font-bold text-ink underline underline-offset-4">
          MCP
        </Link>
        .
      </>
    ) : refreshError ? (
      refreshError.message
    ) : null;

  return (
    <Card className="motion-fade flex flex-col gap-6 p-5 sm:p-6">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="flex flex-col gap-1">
          <div className="flex items-center gap-2">
            <Users className="size-4 text-accent" aria-hidden="true" />
            <h2 className="text-base font-black text-ink">بینش‌های گروه</h2>
          </div>
          <p className="flex items-center gap-1.5 text-xs text-ink-soft">
            <Info className="size-3.5 shrink-0" aria-hidden="true" />
            فقط آمار کلی نشان داده می‌شود؛ اطلاعات فردی اعضا نمایش داده نمی‌شود.
          </p>
        </div>
        <Button
          type="button"
          variant="outline"
          size="sm"
          isDisabled={isUpdating}
          onPress={() => {
            refreshMutation.reset();
            refreshMutation.mutate({teamId, teamProjectId});
          }}
        >
          {isUpdating ? (
            <Loader2 className="size-3.5 animate-spin motion-reduce:animate-none" aria-hidden="true" />
          ) : (
            <Sparkles className="size-3.5" aria-hidden="true" />
          )}
          {isUpdating ? 'در حال تحلیل…' : 'به‌روزرسانی تحلیل'}
        </Button>
      </div>

      {refreshErrorText && (
        <div
          role="alert"
          className="rounded-2xl border border-danger/25 bg-danger-soft px-4 py-3 text-sm text-danger"
        >
          {refreshErrorText}
        </div>
      )}

      <div className="grid grid-cols-2 gap-3">
        <div className="rounded-2xl bg-paper/50 p-4">
          <p className="text-xs font-bold text-ink-soft">اعضا</p>
          <p className="text-2xl font-black text-ink">{toFaNumber(insights.memberCount)}</p>
        </div>
        <div className="rounded-2xl bg-paper/50 p-4">
          <p className="text-xs font-bold text-ink-soft">فعال در ۷ روز اخیر</p>
          <p className="text-2xl font-black text-ink">{toFaNumber(insights.activeMembers)}</p>
        </div>
      </div>

      <ListSection
        title="جاهایی که گیر می‌کنند"
        isEmpty={insights.stuckSteps.length === 0}
        emptyText="هنوز جای مشخصی که چند نفر در آن گیر کرده باشند پیدا نشده است."
      >
        <ul className="flex flex-col gap-3">
          {insights.stuckSteps.map((step) => {
            const max = Math.max(insights.memberCount, 1);
            return (
              <li key={step.stepId} className="flex flex-col gap-1.5">
                <p className="text-sm font-semibold text-ink">
                  <BidiText>{step.title}</BidiText>
                </p>
                <ProgressBar
                  aria-label={`گیرکرده در ${step.title}`}
                  size="xs"
                  tone="danger"
                  value={(step.membersStuck / max) * 100}
                  label="گیرکرده"
                  valueLabel={toFaNumber(step.membersStuck)}
                />
                <ProgressBar
                  aria-label={`تمام‌شده در ${step.title}`}
                  size="xs"
                  tone="accent"
                  value={(step.membersDone / max) * 100}
                  label="تمام‌شده"
                  valueLabel={toFaNumber(step.membersDone)}
                />
              </li>
            );
          })}
        </ul>
      </ListSection>

      <ListSection
        title="سخت‌ترین سؤال‌ها"
        isEmpty={insights.hardQuestions.length === 0}
        emptyText="هنوز سؤالی با نرخ خطای قابل‌توجه ثبت نشده است."
      >
        <ul className="flex flex-col gap-3">
          {insights.hardQuestions.map((q, idx) => (
            <li key={`${q.text}-${idx}`} className="flex flex-col gap-1.5">
              <p className="text-sm font-semibold leading-relaxed text-ink">
                <BidiText>{q.text}</BidiText>
              </p>
              <ProgressBar
                aria-label="نرخ پاسخ اشتباه"
                size="xs"
                tone="danger"
                value={q.wrongRate * 100}
                label={`${toFaNumber(Math.round(q.wrongRate * 100))}٪ اشتباه · ${toFaNumber(q.attempts)} تلاش`}
              />
              {q.stepTitle && (
                <span className="text-[11px] text-ink-soft">
                  <BidiText>{q.stepTitle}</BidiText>
                </span>
              )}
            </li>
          ))}
        </ul>
      </ListSection>

      <ListSection
        title="مفاهیم ضعیف"
        isEmpty={insights.weakConcepts.length === 0}
        emptyText="هنوز مفهوم ضعیف مشترکی میان اعضا دیده نشده است."
      >
        <ul className="flex flex-wrap gap-2">
          {insights.weakConcepts.map((c) => (
            <li
              key={c.concept}
              className="inline-flex items-center gap-2 rounded-full border border-line bg-paper px-3 py-1 text-xs font-semibold text-ink"
            >
              <BidiText>{c.concept}</BidiText>
              <span className="text-ink-soft">{toFaNumber(c.members)} نفر</span>
            </li>
          ))}
        </ul>
      </ListSection>

      <section className="flex flex-col gap-2 border-t border-line/60 pt-4">
        <div className="flex items-center justify-between gap-2">
          <h3 className="text-sm font-black text-ink">جمع‌بندی AI</h3>
          {insights.generatedAt && (
            <span className="text-[11px] text-ink-soft">{formatRelativeTimeFa(insights.generatedAt)}</span>
          )}
        </div>
        {insights.status === 'updating' ? (
          <div className="flex items-center gap-2 text-xs text-accent">
            <Loader2 className="size-3.5 animate-spin motion-reduce:animate-none" aria-hidden="true" />
            در حال تحلیل داده‌های گروه…
          </div>
        ) : insights.summary?.trim() ? (
          <div className="text-sm leading-relaxed text-ink [&>*:first-child]:mt-0 [&>*:last-child]:mb-0">
            <MarkdownContent content={insights.summary} />
          </div>
        ) : (
          <p className="text-xs text-ink-soft">
            {insights.status === 'failed'
              ? 'آخرین تحلیل با خطا روبه‌رو شد؛ دوباره امتحان کن.'
              : 'هنوز جمع‌بندی‌ای ساخته نشده است. «به‌روزرسانی تحلیل» را بزن.'}
          </p>
        )}
      </section>
    </Card>
  );
};
