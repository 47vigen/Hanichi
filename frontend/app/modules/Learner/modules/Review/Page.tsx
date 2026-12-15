import {useQueryClient} from '@tanstack/react-query';
import {createFileRoute, Link, useNavigate} from '@tanstack/react-router';
import {
  AlertCircle,
  ArrowUpDown,
  Check,
  CheckCircle2,
  Clock,
  Lightbulb,
  Loader2,
  Pencil,
  Plus,
  RefreshCw,
  Sparkles,
  Trash2,
  X
} from 'lucide-react';
import {useMemo, useState} from 'react';
import {Checkbox} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import {
  getGetPlanReviewQueryKey,
  getListPendingPlanReviewsQueryKey,
  getListPlanReviewsQueryKey,
  useApplyPlanReview,
  useCreatePlanReview,
  useDismissPlanReview,
  useGetPlanReview
} from '@API/Proxy/endpoints/learner/learner';
import {getGetPlanQueryKey, useGetPlan} from '@API/Proxy/endpoints/plan/plan';
import {getGetTodayQueryKey} from '@API/Proxy/endpoints/today/today';
import type {Plan, PlanChange, PlanChangeKind} from '@API/Proxy/types';
import {TASK_KIND_META} from '@Plan/constants';
import {MarkdownContent} from '@Reader/components/MarkdownContent';
import {McpAwaitingNotice} from '@Settings/modules/Mcp/components/McpAwaitingNotice';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {HeaderBreadcrumb, usePageHeader} from '@components/widget/AppBar';
import {ApiError} from '@libs/Http';
import {formatJalaliDateFa, formatRelativeTimeFa} from '@utils/date';
import {formatMinutesFa, toFaNumber} from '@utils/number';
import {usePollingGuard} from '@utils/usePollingTimeout';

import {LearnerErrorAlert} from '../../components/LearnerErrorAlert';
import {PLAN_CHANGE_KIND_META, PLAN_CHANGE_STATUS_META, PLAN_REVIEW_STATUS_META} from '../../constants';

export const Route = createFileRoute('/_protected/_page/projects/$projectId/reviews/$reviewId')({
  component: PlanReviewPage
});

function ChangeKindIcon({kind, className}: {kind: PlanChangeKind; className?: string}) {
  switch (kind) {
    case 'add_step':
    case 'add_task':
      return <Plus className={className} aria-hidden="true" />;
    case 'remove_step':
    case 'remove_task':
      return <Trash2 className={className} aria-hidden="true" />;
    case 'move_step':
      return <ArrowUpDown className={className} aria-hidden="true" />;
    case 'edit_step':
      return <Pencil className={className} aria-hidden="true" />;
  }
}

function resolveChangeContext(
  change: PlanChange,
  plan?: Plan
): {stepTitle?: string; taskTitle?: string; afterStepTitle?: string} {
  if (!plan) return {};
  const stepById = new Map(plan.steps.map((s) => [s.id, s]));
  const targetStep = change.stepId ? stepById.get(change.stepId) : undefined;
  const afterStep = change.afterStepId ? stepById.get(change.afterStepId) : undefined;
  let taskTitle: string | undefined;
  if (change.taskId) {
    for (const step of plan.steps) {
      const found = step.tasks.find((t) => t.id === change.taskId);
      if (found) {
        taskTitle = found.title;
        break;
      }
    }
  }
  return {
    stepTitle: targetStep ? `قدم ${toFaNumber(targetStep.position)}: ${targetStep.title}` : undefined,
    taskTitle,
    afterStepTitle: afterStep ? `قدم ${toFaNumber(afterStep.position)}: ${afterStep.title}` : undefined
  };
}

function PlanReviewPage() {
  const {projectId, reviewId} = Route.useParams();
  const queryClient = useQueryClient();
  const navigate = useNavigate();

  const reviewPoll = usePollingGuard();

  const reviewQuery = useGetPlanReview(reviewId, {
    query: {
      refetchInterval: (query) => {
        const res = query.state.data;
        if (res?.status !== 200) return false;
        return reviewPoll.poll(res.data.status === 'generating' ? 'generating' : false, 2500);
      }
    }
  });

  const planQuery = useGetPlan(projectId, {
    query: {
      retry: (count, err) => err.status !== 404 && count < 2
    }
  });

  const review = reviewQuery.data?.status === 200 ? reviewQuery.data.data : undefined;
  const plan = planQuery.data?.status === 200 ? planQuery.data.data : undefined;

  // Track explicitly unchecked IDs so all proposed changes default to checked cleanly without setState-in-effect.
  const [uncheckedIds, setUncheckedIds] = useState<Set<string>>(() => new Set());

  const toggleChange = (changeId: string, isSelected: boolean) => {
    setUncheckedIds((prev) => {
      const next = new Set(prev);
      if (isSelected) {
        next.delete(changeId);
      } else {
        next.add(changeId);
      }
      return next;
    });
  };

  const invalidateAfterDecision = async () => {
    await Promise.all([
      queryClient.invalidateQueries({queryKey: getGetPlanReviewQueryKey(reviewId)}),
      queryClient.invalidateQueries({queryKey: getListPlanReviewsQueryKey(projectId)}),
      queryClient.invalidateQueries({queryKey: getListPendingPlanReviewsQueryKey()}),
      queryClient.invalidateQueries({queryKey: getGetPlanQueryKey(projectId)}),
      queryClient.invalidateQueries({queryKey: getGetTodayQueryKey()})
    ]);
  };

  const applyMutation = useApplyPlanReview({
    mutation: {
      onSuccess: async () => {
        await invalidateAfterDecision();
      }
    }
  });

  const dismissMutation = useDismissPlanReview({
    mutation: {
      onSuccess: async () => {
        await invalidateAfterDecision();
      }
    }
  });

  const createReviewMutation = useCreatePlanReview({
    mutation: {
      onSuccess: async (res) => {
        await Promise.all([
          queryClient.invalidateQueries({queryKey: getListPlanReviewsQueryKey(projectId)}),
          queryClient.invalidateQueries({queryKey: getListPendingPlanReviewsQueryKey()})
        ]);
        if (res.status === 202) {
          await navigate({
            to: '/projects/$projectId/reviews/$reviewId',
            params: {projectId, reviewId: res.data.id}
          });
        }
      }
    }
  });

  usePageHeader({
    back: {to: '/projects/$projectId', params: {projectId}, label: 'بازگشت به پروژه'},
    title: (
      <HeaderBreadcrumb
        parent={review?.projectTitle}
        parentLink={review ? {to: '/projects/$projectId', params: {projectId}} : undefined}
        current="بازبینی هفتگی"
      />
    )
  });

  const selectedChangeIds = useMemo(() => {
    if (!review) return [];
    return review.changes.filter((c) => !uncheckedIds.has(c.id)).map((c) => c.id);
  }, [review, uncheckedIds]);

  const isDeciding = applyMutation.isPending || dismissMutation.isPending;
  const isPlanChangedError =
    applyMutation.error instanceof ApiError && applyMutation.error.code === 'plan_changed';

  if (reviewQuery.isPending) {
    return (
      <section className="flex flex-col gap-6">
        <Card className="h-36 animate-pulse bg-surface/70" />
        <Card className="h-64 animate-pulse bg-surface/70" />
      </section>
    );
  }

  if (reviewQuery.error || !review) {
    const isNotFound = reviewQuery.error?.status === 404;
    return (
      <Card className="mx-auto flex max-w-xl flex-col items-start gap-4 p-6">
        <div className="flex items-center gap-2 text-danger">
          <AlertCircle className="size-5 shrink-0" />
          <h1 className="font-bold">{isNotFound ? 'این بازبینی پیدا نشد' : 'دریافت بازبینی انجام نشد'}</h1>
        </div>
        {reviewQuery.error && <p className="text-sm text-ink-soft">{reviewQuery.error.message}</p>}
        <div className="flex flex-wrap gap-2">
          {!isNotFound && (
            <Button type="button" variant="outline" size="sm" onPress={() => void reviewQuery.refetch()}>
              <RefreshCw className="size-3.5" />
              تلاش دوباره
            </Button>
          )}
          <Link
            to="/projects/$projectId"
            params={{projectId}}
            className="inline-flex h-9 items-center justify-center rounded-full bg-ink px-4 text-sm font-bold text-paper"
          >
            بازگشت به پروژه
          </Link>
        </div>
      </Card>
    );
  }

  const statusMeta = PLAN_REVIEW_STATUS_META[review.status];
  const isInteractive = review.status === 'ready';
  const isReadOnly = review.status === 'applied' || review.status === 'dismissed';

  return (
    <section className="flex flex-col gap-6 lg:gap-7">
      {/* Status & metadata bar */}
      <Card className="flex flex-wrap items-center justify-between gap-4 p-5 sm:p-6">
        <div className="flex flex-col gap-1.5">
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant={statusMeta.variant}>{statusMeta.label}</Badge>
            <span className="text-xs font-semibold text-ink-soft">
              هفته‌ی {formatJalaliDateFa(review.weekStart)}
            </span>
            {review.decidedAt && (
              <>
                <span aria-hidden="true" className="text-ink-soft/40">
                  ·
                </span>
                <span className="text-xs text-ink-soft">
                  تصمیم‌گیری: {formatRelativeTimeFa(review.decidedAt)}
                </span>
              </>
            )}
          </div>

          {review.paceMinutesPerDay != null && (
            <p className="inline-flex items-center gap-1.5 text-sm font-semibold text-ink">
              <Clock className="size-4 text-accent" aria-hidden="true" />
              <span>میانگین مطالعه‌ی واقعی این هفته: {formatMinutesFa(review.paceMinutesPerDay)} در روز</span>
            </p>
          )}
        </div>

        <Link
          to="/projects/$projectId"
          params={{projectId}}
          className="inline-flex h-9 items-center gap-1.5 rounded-full border border-line bg-paper/70 px-4 text-xs font-bold text-ink transition hover:border-ink/40"
        >
          مشاهده‌ی برنامه‌ی پروژه
        </Link>
      </Card>

      {/* Generating state */}
      {review.status === 'generating' && (
        <Card className="flex flex-col items-start gap-3 border-accent/30 bg-accent-soft/20 p-6 sm:p-8">
          <div className="flex items-center gap-2.5 text-accent">
            <Loader2 className="size-5 animate-spin" />
            <h2 className="text-base font-black text-ink">هنی در حال بازبینی برنامه‌ی توست…</h2>
          </div>
          <p className="max-w-prose text-sm leading-relaxed text-ink-soft">
            پیشرفت هفته، زمان مطالعه، بازخوردها و نقاط ضعف و قوتت را بررسی می‌کند تا پیشنهادهای دقیق بدهد.
            به‌محض آماده شدن، همین صفحه خودکار به‌روز می‌شود.
          </p>
          <McpAwaitingNotice compact taskLabel="بازبینی برنامه" />
        </Card>
      )}

      {/* Failed state */}
      {review.status === 'failed' && (
        <Card className="flex flex-col items-start gap-4 border-danger/30 p-6">
          <div className="flex items-center gap-2 text-danger">
            <AlertCircle className="size-5 shrink-0" />
            <h2 className="font-bold">بازبینی برنامه انجام نشد</h2>
          </div>
          <p className="text-sm text-ink-soft">
            {review.error?.trim() ? (
              <BidiText>{review.error.trim()}</BidiText>
            ) : (
              'هنگام بازبینی برنامه خطایی پیش آمد. می‌توانی دوباره امتحان کنی.'
            )}
          </p>
          <Button
            type="button"
            variant="outline"
            size="sm"
            isDisabled={createReviewMutation.isPending}
            onPress={() => createReviewMutation.mutate({projectId})}
          >
            {createReviewMutation.isPending ? (
              <Loader2 className="size-3.5 animate-spin" />
            ) : (
              <RefreshCw className="size-3.5" />
            )}
            تلاش دوباره
          </Button>
        </Card>
      )}

      {/* Summary & Insights */}
      {review.status !== 'generating' && review.status !== 'failed' && (
        <>
          {review.summary?.trim() && (
            <Card className="flex flex-col gap-3 p-6 sm:p-7">
              <div className="flex items-center gap-2">
                <Sparkles className="size-4 text-accent" aria-hidden="true" />
                <h2 className="text-base font-black text-ink">جمع‌بندی هفته</h2>
              </div>
              <div className="text-sm leading-relaxed text-ink [&>*:first-child]:mt-0 [&>*:last-child]:mb-0">
                <MarkdownContent content={review.summary} />
              </div>
            </Card>
          )}

          {review.insights && review.insights.length > 0 && (
            <Card className="flex flex-col gap-3 p-6">
              <div className="flex items-center gap-2">
                <Lightbulb className="size-4 text-accent" aria-hidden="true" />
                <h2 className="text-base font-black text-ink">نکته‌های کلیدی</h2>
              </div>
              <ul className="flex flex-col gap-2">
                {review.insights.map((insight, idx) => (
                  <li key={idx} className="flex items-start gap-2.5 text-sm leading-relaxed text-ink">
                    <span aria-hidden="true" className="mt-2 size-1.5 shrink-0 rounded-full bg-accent" />
                    <span>
                      <BidiText>{insight}</BidiText>
                    </span>
                  </li>
                ))}
              </ul>
            </Card>
          )}

          {/* Proposed changes checklist */}
          <section aria-label="تغییرات پیشنهادی" className="flex flex-col gap-4">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="flex items-center gap-2">
                <h2 className="text-base font-black text-ink">تغییرات پیشنهادی برنامه</h2>
                <span className="text-xs font-semibold text-ink-soft">
                  ({toFaNumber(review.changes.length)})
                </span>
              </div>
              {isInteractive && review.changes.length > 0 && (
                <span className="text-xs font-semibold text-ink-soft">
                  {toFaNumber(selectedChangeIds.length)} از {toFaNumber(review.changes.length)} انتخاب‌شده
                </span>
              )}
            </div>

            {review.changes.length === 0 ? (
              <Card className="flex flex-col gap-2 p-6 text-sm text-ink-soft">
                <p className="font-bold text-ink">برنامه‌ی فعلی مناسب است</p>
                <p>هنی تغییری در قدم‌ها یا کارهای باقی‌مانده پیشنهاد نکرده است.</p>
              </Card>
            ) : (
              <Card className="divide-y divide-line/60 p-0">
                {review.changes.map((change) => {
                  const kindMeta = PLAN_CHANGE_KIND_META[change.kind];
                  const changeStatusMeta = PLAN_CHANGE_STATUS_META[change.status];
                  const context = resolveChangeContext(change, plan);
                  const isChecked = !uncheckedIds.has(change.id);

                  return (
                    <div
                      key={change.id}
                      className={cn(
                        'flex items-start gap-3.5 p-5 transition',
                        isInteractive && isChecked && 'bg-accent-soft/10',
                        isReadOnly && change.status === 'rejected' && 'opacity-70'
                      )}
                    >
                      {isInteractive && (
                        <Checkbox
                          isSelected={isChecked}
                          onChange={(selected) => toggleChange(change.id, selected)}
                          isDisabled={isDeciding}
                          aria-label={change.title}
                          className="group mt-0.5 flex shrink-0 cursor-pointer items-center outline-none"
                        >
                          {({isSelected, isFocusVisible}) => (
                            <span
                              className={cn(
                                'grid size-5 place-items-center rounded-md border-2 transition',
                                isSelected
                                  ? 'border-ink bg-ink text-paper'
                                  : 'border-line bg-paper text-transparent group-hover:border-ink/50',
                                isFocusVisible && 'ring-4 ring-accent/30'
                              )}
                            >
                              <Check className="size-3.5 stroke-[3]" />
                            </span>
                          )}
                        </Checkbox>
                      )}

                      <div className="flex min-w-0 flex-1 flex-col gap-2">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                          <div className="flex flex-wrap items-center gap-2">
                            <Badge variant={kindMeta.tone}>
                              <ChangeKindIcon kind={change.kind} className="size-3" />
                              {kindMeta.label}
                            </Badge>

                            {context.stepTitle && (
                              <span className="rounded-full border border-line bg-paper px-2.5 py-0.5 text-[11px] font-semibold text-ink-soft">
                                <BidiText>{context.stepTitle}</BidiText>
                              </span>
                            )}

                            {context.afterStepTitle && (
                              <span className="rounded-full border border-line bg-paper px-2.5 py-0.5 text-[11px] font-semibold text-ink-soft">
                                بعد از <BidiText>{context.afterStepTitle}</BidiText>
                              </span>
                            )}

                            {context.taskTitle && (
                              <span className="rounded-full border border-line bg-paper px-2.5 py-0.5 text-[11px] font-semibold text-ink-soft">
                                کار: <BidiText>{context.taskTitle}</BidiText>
                              </span>
                            )}
                          </div>

                          {isReadOnly && (
                            <Badge variant={changeStatusMeta.variant}>
                              {change.status === 'applied' && <CheckCircle2 className="size-3" />}
                              {changeStatusMeta.label}
                            </Badge>
                          )}
                        </div>

                        <h3 className="text-sm font-black leading-snug text-ink sm:text-base">
                          <BidiText>{change.title}</BidiText>
                        </h3>

                        <p className="text-xs leading-relaxed text-ink-soft sm:text-sm">
                          <BidiText>{change.reason}</BidiText>
                        </p>

                        {(change.newTitle ||
                          change.newSummary ||
                          (change.tasks && change.tasks.length > 0)) && (
                          <div className="mt-1 flex flex-col gap-1.5 rounded-xl border border-line/70 bg-paper/60 px-3.5 py-2.5 text-xs">
                            {change.newTitle && (
                              <p className="font-bold text-ink">
                                عنوان جدید: <BidiText>{change.newTitle}</BidiText>
                              </p>
                            )}
                            {change.newSummary && (
                              <p className="text-ink-soft">
                                <BidiText>{change.newSummary}</BidiText>
                              </p>
                            )}
                            {change.tasks && change.tasks.length > 0 && (
                              <ul className="mt-1 flex flex-col gap-1">
                                {change.tasks.map((task, idx) => (
                                  <li key={idx} className="flex items-center gap-1.5 text-ink-soft">
                                    <span className="font-semibold text-ink">
                                      <BidiText>{task.title}</BidiText>
                                    </span>
                                    <span>·</span>
                                    <span>{TASK_KIND_META[task.kind]?.label ?? task.kind}</span>
                                    <span>·</span>
                                    <span>{toFaNumber(task.minutes)} دقیقه</span>
                                  </li>
                                ))}
                              </ul>
                            )}
                          </div>
                        )}
                      </div>
                    </div>
                  );
                })}
              </Card>
            )}

            {applyMutation.error && <LearnerErrorAlert error={applyMutation.error} />}
            {dismissMutation.error && <LearnerErrorAlert error={dismissMutation.error} />}
            {createReviewMutation.error && <LearnerErrorAlert error={createReviewMutation.error} />}

            {isPlanChangedError && (
              <div className="flex items-center justify-start">
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  isDisabled={createReviewMutation.isPending}
                  onPress={() => createReviewMutation.mutate({projectId})}
                >
                  {createReviewMutation.isPending ? (
                    <Loader2 className="size-4 animate-spin" />
                  ) : (
                    <Sparkles className="size-4" />
                  )}
                  ساخت بازبینی جدید
                </Button>
              </div>
            )}

            {isInteractive && (
              <div className="flex flex-wrap items-center justify-between gap-3 pt-2">
                <Button
                  type="button"
                  variant="outline"
                  size="md"
                  isDisabled={isDeciding}
                  onPress={() => {
                    applyMutation.reset();
                    dismissMutation.reset();
                    dismissMutation.mutate({reviewId: review.id});
                  }}
                >
                  {dismissMutation.isPending ? (
                    <Loader2 className="size-4 animate-spin" />
                  ) : (
                    <X className="size-4" />
                  )}
                  برنامه همین بماند
                </Button>

                {review.changes.length > 0 && (
                  <Button
                    type="button"
                    variant="primary"
                    size="md"
                    isDisabled={isDeciding || selectedChangeIds.length === 0}
                    onPress={() => {
                      applyMutation.reset();
                      dismissMutation.reset();
                      applyMutation.mutate({
                        reviewId: review.id,
                        data: {changeIds: selectedChangeIds}
                      });
                    }}
                  >
                    {applyMutation.isPending ? (
                      <Loader2 className="size-4 animate-spin" />
                    ) : (
                      <Check className="size-4" />
                    )}
                    اعمال تغییرات انتخاب‌شده ({toFaNumber(selectedChangeIds.length)})
                  </Button>
                )}
              </div>
            )}
          </section>
        </>
      )}
    </section>
  );
}
