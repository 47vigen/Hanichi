import {Link} from '@tanstack/react-router';
import {
  ArrowLeft,
  Calendar,
  Check,
  CheckCircle2,
  ChevronDown,
  Clock,
  Headphones,
  HelpCircle,
  MessageSquare,
  Pencil,
  Plus,
  Sparkles,
  Star
} from 'lucide-react';
import {useEffect, useMemo, useRef, useState} from 'react';
import {Button as AriaButton, Disclosure, DisclosurePanel} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import {useListStepCommentCounts} from '@API/Proxy/endpoints/comments/comments';
import type {Plan, PlanStep, PlanTask, StepCommentCount} from '@API/Proxy/types';
import {StepCommentsSection} from '@Plan/components/StepCommentsSection';
import {StepFeedbackCard} from '@Plan/components/StepFeedbackCard';
import {TaskCheckButton} from '@Plan/components/TaskCheckButton';
import {TaskKindIcon} from '@Plan/components/TaskKindIcon';
import {STEP_STATUS_META, TASK_KIND_META} from '@Plan/constants';
import {useToggleTaskDone} from '@Plan/hooks';
import {MarkdownContent} from '@Reader/components/MarkdownContent';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {ProgressBar} from '@components/ui/ProgressBar';
import {formatJalaliDateFa} from '@utils/date';
import {formatMinutesFa, toFaNumber} from '@utils/number';

import {
  AddPlanStepDialog,
  DeletePlanStepDialog,
  InlineStepEditForm,
  StepEditToolbar,
  TeamSourceEditBanner
} from './PlanStepEditor';
import {useIsTeamSourceProject, useMovePlanStep} from './usePlanStepEdit';

export type ProjectPlanViewProps = {
  projectId: string;
  plan: Plan;
  /** Step to expand, scroll into view and briefly highlight (from `?step=` notification links). */
  focusStepId?: string;
};

function PlanTaskItem({
  task,
  projectId,
  onToggle,
  disabled
}: {
  task: PlanTask;
  projectId: string;
  onToggle: (task: PlanTask) => void;
  disabled: boolean;
}) {
  const isDone = Boolean(task.doneAt);
  const kindMeta = TASK_KIND_META[task.kind];
  const kindLabel = kindMeta?.label || task.kind;

  return (
    <div className="group flex items-center gap-3 rounded-2xl px-3 py-2.5 transition hover:bg-paper/80">
      <TaskCheckButton
        done={isDone}
        disabled={disabled}
        label={isDone ? `لغو انجام ${task.title}` : `انجام شد: ${task.title}`}
        onToggle={() => onToggle(task)}
        size="sm"
      />

      <Link
        to="/tasks/$taskId"
        params={{taskId: task.id}}
        data-project-id={projectId}
        className="flex min-w-0 flex-1 items-center justify-between gap-3 outline-none focus-visible:ring-4 focus-visible:ring-accent/30"
      >
        <div className="flex min-w-0 items-center gap-2">
          <TaskKindIcon
            kind={task.kind}
            className={cn('size-4 shrink-0', isDone ? 'text-ink-soft/50' : 'text-ink-soft')}
          />
          <span
            className={cn(
              'truncate text-sm font-semibold transition group-hover:text-accent',
              isDone ? 'text-ink-soft line-through decoration-ink-soft/40' : 'text-ink'
            )}
          >
            <BidiText>{task.title}</BidiText>
          </span>
        </div>

        <div className="flex shrink-0 items-center gap-2 text-xs text-ink-soft">
          <span className="hidden sm:inline">{kindLabel}</span>
          <span>{toFaNumber(task.minutes)} دقیقه</span>
        </div>
      </Link>
    </div>
  );
}

function StepTimelineRow({
  step,
  projectId,
  isCurrent,
  isLast,
  onToggleTask,
  pendingTaskId,
  isEditMode,
  isEditingInline,
  canMoveUp,
  canMoveDown,
  isMoveBusy,
  onStartInlineEdit,
  onCancelInlineEdit,
  onMoveUp,
  onMoveDown,
  onRequestDelete,
  commentCount,
  isFocusTarget
}: {
  isFocusTarget: boolean;
  step: PlanStep;
  projectId: string;
  isCurrent: boolean;
  isLast: boolean;
  onToggleTask: (task: PlanTask) => void;
  pendingTaskId?: string;
  isEditMode: boolean;
  isEditingInline: boolean;
  canMoveUp: boolean;
  canMoveDown: boolean;
  isMoveBusy: boolean;
  onStartInlineEdit: () => void;
  onCancelInlineEdit: () => void;
  onMoveUp: () => void;
  onMoveDown: () => void;
  onRequestDelete: () => void;
  commentCount?: StepCommentCount;
}) {
  const statusMeta = STEP_STATUS_META[step.status];
  const orderedTasks = useMemo(() => [...step.tasks].sort((a, b) => a.position - b.position), [step.tasks]);
  const podcastTargetTask = orderedTasks.find((t) => !t.doneAt) ?? orderedTasks[0];
  const doneCount = orderedTasks.filter((t) => Boolean(t.doneAt)).length;
  const isDone = step.status === 'done';
  const [showFeedbackForm, setShowFeedbackForm] = useState(false);
  const shouldShowFeedbackCard =
    isDone || step.status === 'in_progress' || Boolean(step.feedback) || showFeedbackForm;
  const rowRef = useRef<HTMLLIElement>(null);
  const [isHighlighted, setIsHighlighted] = useState(false);

  // Notification deep link: wait a frame so the expanded panel has its height, then scroll + flash.
  useEffect(() => {
    if (!isFocusTarget) return;
    const frame = requestAnimationFrame(() => {
      const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
      rowRef.current?.scrollIntoView({behavior: reduce ? 'auto' : 'smooth', block: 'center'});
      setIsHighlighted(true);
    });
    const timer = window.setTimeout(() => setIsHighlighted(false), 2200);
    return () => {
      cancelAnimationFrame(frame);
      window.clearTimeout(timer);
    };
  }, [isFocusTarget]);

  return (
    <li
      ref={rowRef}
      id={`step-${step.id}`}
      className={cn(
        'relative flex scroll-mt-24 gap-4 rounded-2xl pb-5 last:pb-0',
        isHighlighted && 'motion-highlight'
      )}
    >
      {/* Vertical connector line */}
      {!isLast && (
        <span
          aria-hidden="true"
          className={cn('absolute start-[15px] top-9 bottom-0 w-px', isDone ? 'bg-emerald-300' : 'bg-line')}
        />
      )}

      {/* Node dot */}
      <span
        aria-hidden="true"
        className={cn(
          'relative z-10 mt-1 grid size-8 shrink-0 place-items-center rounded-full text-xs font-bold transition',
          isDone && 'bg-emerald-600 text-white',
          !isDone && isCurrent && 'bg-accent text-white ring-4 ring-accent-soft',
          !isDone && !isCurrent && 'border border-line bg-surface text-ink-soft'
        )}
      >
        {isDone ? <Check className="size-4 stroke-[2.5]" /> : toFaNumber(step.position)}
      </span>

      {/* Expandable step content */}
      {isEditMode && isEditingInline ? (
        <div className="min-w-0 flex-1">
          <InlineStepEditForm projectId={projectId} step={step} onDone={onCancelInlineEdit} />
        </div>
      ) : (
        <Disclosure defaultExpanded={isCurrent || isFocusTarget} className="min-w-0 flex-1">
          {({isExpanded}) => (
            <div
              className={cn(
                'rounded-2xl transition',
                isCurrent ? 'bg-surface px-4 py-3.5 ring-1 ring-line' : 'px-2 py-1 hover:bg-surface/60'
              )}
            >
              <div className="flex items-start gap-2">
                <AriaButton
                  slot="trigger"
                  className="flex min-w-0 flex-1 cursor-pointer items-start justify-between gap-3 text-start outline-none focus-visible:ring-4 focus-visible:ring-accent/30"
                >
                  <div className="flex min-w-0 flex-1 flex-col gap-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <h3
                        className={cn(
                          'text-base font-bold leading-snug',
                          isDone ? 'text-ink-soft' : 'text-ink'
                        )}
                      >
                        <BidiText>{step.title}</BidiText>
                      </h3>
                      {isCurrent && !isDone && (
                        <Badge variant={statusMeta?.tone ?? 'accent'}>
                          {statusMeta?.label || 'در حال انجام'}
                        </Badge>
                      )}
                      {step.feedback && (
                        <Badge
                          variant="neutral"
                          className="border-amber-200/80 bg-amber-50/70 text-amber-700"
                          aria-label={`امتیاز ${toFaNumber(step.feedback.rating)} از ۵`}
                        >
                          <Star className="size-3 fill-amber-400 text-amber-500" aria-hidden="true" />
                          {toFaNumber(step.feedback.rating)}
                        </Badge>
                      )}
                      {commentCount && commentCount.count > 0 && (
                        <Badge
                          variant={commentCount.openQuestions > 0 ? 'accent' : 'neutral'}
                          aria-label={
                            commentCount.openQuestions > 0
                              ? `${toFaNumber(commentCount.count)} دیدگاه، ${toFaNumber(commentCount.openQuestions)} پرسش باز`
                              : `${toFaNumber(commentCount.count)} دیدگاه`
                          }
                        >
                          {commentCount.openQuestions > 0 ? (
                            <HelpCircle className="size-3" aria-hidden="true" />
                          ) : (
                            <MessageSquare className="size-3" aria-hidden="true" />
                          )}
                          <span>{toFaNumber(commentCount.count)}</span>
                          {commentCount.openQuestions > 0 && (
                            <span>· {toFaNumber(commentCount.openQuestions)} پرسش باز</span>
                          )}
                        </Badge>
                      )}
                    </div>
                    <p className="text-sm leading-relaxed text-ink-soft">
                      <BidiText>{step.summary}</BidiText>
                    </p>
                  </div>

                  <div className="flex shrink-0 items-center gap-2.5 pt-0.5 text-xs text-ink-soft">
                    <span>{toFaNumber(step.minutes)} دقیقه</span>
                    {orderedTasks.length > 0 && (
                      <span className="hidden sm:inline">
                        ({toFaNumber(doneCount)}/{toFaNumber(orderedTasks.length)})
                      </span>
                    )}
                    <ChevronDown
                      className={cn(
                        'size-4 text-ink-soft transition-transform duration-200',
                        isExpanded && 'rotate-180'
                      )}
                    />
                  </div>
                </AriaButton>

                {isEditMode ? (
                  <StepEditToolbar
                    step={step}
                    canMoveUp={canMoveUp}
                    canMoveDown={canMoveDown}
                    isBusy={isMoveBusy}
                    onStartEdit={onStartInlineEdit}
                    onMoveUp={onMoveUp}
                    onMoveDown={onMoveDown}
                    onRequestDelete={onRequestDelete}
                  />
                ) : (
                  podcastTargetTask && (
                    <Link
                      to="/tasks/$taskId"
                      params={{taskId: podcastTargetTask.id}}
                      search={{podcast: true}}
                      title="پادکست این قدم"
                      aria-label={`پادکست قدم ${step.title}`}
                      className="grid size-8 shrink-0 place-items-center rounded-full border border-line bg-paper/70 text-ink-soft transition outline-none hover:border-accent/50 hover:bg-accent-soft hover:text-accent focus-visible:ring-2 focus-visible:ring-accent/40"
                    >
                      <Headphones className="size-3.5" aria-hidden="true" />
                    </Link>
                  )
                )}
              </div>

              <DisclosurePanel className="motion-disclosure-panel">
                <div className="mt-3 border-t border-line/70 pt-2" />
                <div className="flex flex-col gap-0.5">
                  {orderedTasks.map((task) => (
                    <PlanTaskItem
                      key={task.id}
                      task={task}
                      projectId={projectId}
                      disabled={pendingTaskId === task.id}
                      onToggle={onToggleTask}
                    />
                  ))}
                </div>

                <div className="mt-3 border-t border-line/60 pt-3">
                  {shouldShowFeedbackCard ? (
                    <StepFeedbackCard
                      stepId={step.id}
                      projectId={projectId}
                      initialFeedback={step.feedback}
                      compact
                    />
                  ) : (
                    <button
                      type="button"
                      onClick={() => setShowFeedbackForm(true)}
                      className="inline-flex cursor-pointer items-center gap-1.5 rounded-full px-3 py-1.5 text-xs font-bold text-ink-soft transition outline-none hover:bg-paper hover:text-ink focus-visible:ring-2 focus-visible:ring-accent/40"
                    >
                      <Star className="size-3.5 text-amber-500" />
                      ثبت بازخورد
                    </button>
                  )}
                </div>

                {isExpanded && (
                  <div className="mt-3 border-t border-line/60 pt-3">
                    <StepCommentsSection stepId={step.id} projectId={projectId} compact />
                  </div>
                )}
              </DisclosurePanel>
            </div>
          )}
        </Disclosure>
      )}
    </li>
  );
}

/** Plan-first main view for a project whose learning plan is ready. */
export const ProjectPlanView = ({projectId, plan, focusStepId}: ProjectPlanViewProps) => {
  const {toggle, pendingTaskId} = useToggleTaskDone();
  const [isEditMode, setIsEditMode] = useState(false);
  const [editingStepId, setEditingStepId] = useState<string | null>(null);
  const [deletingStep, setDeletingStep] = useState<PlanStep | null>(null);
  const [isAddStepOpen, setIsAddStepOpen] = useState(false);

  const isTeamSource = useIsTeamSourceProject(projectId, isEditMode);
  const {move, movingStepId, moveError, clearMoveError} = useMovePlanStep(projectId);
  const commentCountsQuery = useListStepCommentCounts(projectId);
  const commentCountByStepId = useMemo(() => {
    const map = new Map<string, StepCommentCount>();
    if (commentCountsQuery.data?.status === 200) {
      for (const item of commentCountsQuery.data.data) {
        map.set(item.stepId, item);
      }
    }
    return map;
  }, [commentCountsQuery.data]);

  const orderedSteps = useMemo(() => [...plan.steps].sort((a, b) => a.position - b.position), [plan.steps]);

  const nextStep = useMemo(() => orderedSteps.find((step) => step.status !== 'done'), [orderedSteps]);

  const nextStepTasks = useMemo(
    () => (nextStep ? [...nextStep.tasks].sort((a, b) => a.position - b.position) : []),
    [nextStep]
  );

  const firstUnfinishedTask = useMemo(
    () => nextStepTasks.find((task) => !task.doneAt) ?? nextStepTasks[0],
    [nextStepTasks]
  );

  const handleToggleTask = (task: PlanTask) => {
    toggle({taskId: task.id, done: !task.doneAt, projectId});
  };

  const remainingSteps = Math.max(0, plan.totalSteps - plan.completedSteps);
  const progressPercent = plan.totalSteps > 0 ? Math.round((plan.completedSteps / plan.totalSteps) * 100) : 0;
  const finishDateLabel = plan.estimatedFinish ? formatJalaliDateFa(plan.estimatedFinish) : null;
  const isAllDone = plan.totalSteps > 0 && remainingSteps === 0;

  return (
    <div className="flex flex-col gap-8">
      {/* Hero: next step or completion celebration */}
      {nextStep ? (
        <Card className="flex flex-col gap-6 border-ink/15 p-6 sm:p-8">
          <div className="flex flex-col gap-2">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <span className="inline-flex items-center gap-1.5 text-xs font-bold text-accent">
                <Sparkles className="size-3.5" />
                قدم بعدی · قدم {toFaNumber(nextStep.position)} از {toFaNumber(plan.totalSteps)}
              </span>
              <span className="inline-flex items-center gap-1 text-xs font-semibold text-ink-soft">
                <Clock className="size-3.5" />
                {toFaNumber(nextStep.minutes)} دقیقه
              </span>
            </div>

            <h2 className="text-2xl font-black tracking-tight text-ink sm:text-3xl">
              <BidiText>{nextStep.title}</BidiText>
            </h2>
            <p className="max-w-prose text-base leading-relaxed text-ink-soft">
              <BidiText>{nextStep.summary}</BidiText>
            </p>
          </div>

          {nextStepTasks.length > 0 && (
            <div className="flex flex-col gap-0.5 border-y border-line/70 py-2">
              {nextStepTasks.map((task) => (
                <PlanTaskItem
                  key={task.id}
                  task={task}
                  projectId={projectId}
                  disabled={pendingTaskId === task.id}
                  onToggle={handleToggleTask}
                />
              ))}
            </div>
          )}

          {firstUnfinishedTask && (
            <div className="flex flex-wrap items-center justify-start gap-3">
              <Link
                to="/tasks/$taskId"
                params={{taskId: firstUnfinishedTask.id}}
                className="inline-flex h-13 shrink-0 items-center justify-center gap-2 rounded-full bg-ink px-8 text-base font-bold text-paper transition outline-none hover:bg-ink/90 focus-visible:ring-4 focus-visible:ring-accent/30"
              >
                {nextStep.status === 'in_progress' ? 'ادامه' : 'شروع'}
                <ArrowLeft className="size-4" />
              </Link>
              <span className="text-sm text-ink-soft">
                <BidiText>{firstUnfinishedTask.title}</BidiText>
              </span>
            </div>
          )}
        </Card>
      ) : isAllDone ? (
        <Card className="flex flex-col items-start gap-4 border-emerald-200/90 bg-emerald-50/40 p-6 sm:p-8">
          <span className="inline-flex items-center gap-2 text-sm font-bold text-emerald-800">
            <CheckCircle2 className="size-5" />
            برنامه کامل شد
          </span>
          <h2 className="text-2xl font-black tracking-tight text-ink">
            آفرین! همه‌ی {toFaNumber(plan.totalSteps)} قدم این برنامه را تمام کردی 🎉
          </h2>
          <p className="max-w-prose text-sm leading-relaxed text-ink-soft">
            هر وقت خواستی می‌توانی هر قدم را دوباره مرور کنی یا از منوی بالا برنامه‌ی تازه‌ای بسازی.
          </p>
        </Card>
      ) : null}

      {/* Progress summary strip */}
      <section aria-label="پیشرفت برنامه" className="flex flex-col gap-3">
        <div className="flex flex-wrap items-baseline justify-between gap-2">
          <p className="text-base font-bold text-ink">
            قدم {toFaNumber(Math.min(plan.completedSteps + (isAllDone ? 0 : 1), plan.totalSteps))} از{' '}
            {toFaNumber(plan.totalSteps)}
            {!isAllDone && (
              <span className="font-medium text-ink-soft"> — {toFaNumber(remainingSteps)} قدم مانده</span>
            )}
          </p>

          <div className="flex flex-wrap items-center gap-4 text-xs font-semibold text-ink-soft">
            {plan.remainingMinutes > 0 && (
              <span className="inline-flex items-center gap-1">
                <Clock className="size-3.5" />
                {formatMinutesFa(plan.remainingMinutes)} باقی‌مانده
              </span>
            )}
            {finishDateLabel && !isAllDone && (
              <span className="inline-flex items-center gap-1">
                <Calendar className="size-3.5" />
                پایان تقریبی: {finishDateLabel}
              </span>
            )}
          </div>
        </div>

        <ProgressBar aria-label="درصد پیشرفت برنامه" value={progressPercent} size="sm" tone="accent" />
      </section>

      {/* Collapsible plan overview */}
      {plan.overview && (
        <Disclosure className="rounded-card border border-line bg-surface">
          {({isExpanded}) => (
            <>
              <AriaButton
                slot="trigger"
                className="flex w-full cursor-pointer items-center justify-between gap-3 px-6 py-4 text-start transition outline-none hover:bg-paper/50 focus-visible:ring-4 focus-visible:ring-inset focus-visible:ring-accent/30"
              >
                <span className="text-base font-bold text-ink">رویکرد این برنامه</span>
                <ChevronDown
                  className={cn(
                    'size-4 text-ink-soft transition-transform duration-200',
                    isExpanded && 'rotate-180'
                  )}
                />
              </AriaButton>
              <DisclosurePanel className="motion-disclosure-panel">
                <div className="border-t border-line px-6 py-5">
                  <div className="max-w-[70ch] [&>*:first-child]:mt-0 [&>*:last-child]:mb-0">
                    <MarkdownContent content={plan.overview ?? ''} />
                  </div>
                </div>
              </DisclosurePanel>
            </>
          )}
        </Disclosure>
      )}

      {/* Vertical timeline of all steps */}
      {orderedSteps.length > 0 && (
        <section className="flex flex-col gap-5">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="flex items-baseline gap-3">
              <h2 className="text-xl font-black tracking-tight text-ink">مسیر قدم‌به‌قدم</h2>
              <span className="text-xs font-semibold text-ink-soft">
                {toFaNumber(plan.completedSteps)} از {toFaNumber(plan.totalSteps)} انجام‌شده
              </span>
            </div>

            <div className="flex items-center gap-2">
              {isEditMode && (
                <Button type="button" size="sm" onPress={() => setIsAddStepOpen(true)}>
                  <Plus className="size-3.5" aria-hidden="true" />
                  افزودن قدم
                </Button>
              )}
              <Button
                type="button"
                variant={isEditMode ? 'outline' : 'ghost'}
                size="sm"
                onPress={() => {
                  setIsEditMode((prev) => {
                    if (prev) {
                      setEditingStepId(null);
                      clearMoveError();
                    }
                    return !prev;
                  });
                }}
              >
                <Pencil className="size-3.5" aria-hidden="true" />
                {isEditMode ? 'پایان ویرایش' : 'ویرایش برنامه'}
              </Button>
            </div>
          </div>

          {isEditMode && isTeamSource && <TeamSourceEditBanner />}

          {moveError && (
            <p role="alert" className="rounded-xl bg-danger-soft px-4 py-2.5 text-sm font-medium text-danger">
              {moveError}
            </p>
          )}

          <ol className="flex flex-col">
            {orderedSteps.map((step, index) => {
              const prevStep = index > 0 ? orderedSteps[index - 1] : undefined;
              const prevPrevStep = index > 1 ? orderedSteps[index - 2] : undefined;
              const nextAdjacentStep = index < orderedSteps.length - 1 ? orderedSteps[index + 1] : undefined;
              const canMoveUp = step.status !== 'done' && Boolean(prevStep && prevStep.status !== 'done');
              const canMoveDown =
                step.status !== 'done' && Boolean(nextAdjacentStep && nextAdjacentStep.status !== 'done');

              const showPhaseHeader = Boolean(step.phaseTitle) && step.phaseTitle !== prevStep?.phaseTitle;
              const phaseStats = showPhaseHeader
                ? orderedSteps.filter((s) => s.phaseTitle === step.phaseTitle)
                : null;
              const phaseDone = phaseStats ? phaseStats.filter((s) => s.status === 'done').length : 0;

              return (
                <div key={step.id} className="contents">
                  {showPhaseHeader && step.phaseTitle && (
                    <li
                      aria-label={step.phaseTitle}
                      className={cn(
                        'mb-3 flex flex-wrap items-center justify-between gap-2 rounded-2xl border border-accent/25 bg-accent-soft/35 px-4 py-2.5',
                        index > 0 && 'mt-5'
                      )}
                    >
                      <span className="flex items-center gap-2 text-sm font-black text-ink">
                        <span className="h-4 w-1.5 rounded-full bg-accent" />
                        <BidiText>{step.phaseTitle}</BidiText>
                      </span>
                      {phaseStats && (
                        <span className="text-xs font-semibold text-ink-soft">
                          {toFaNumber(phaseDone)} از {toFaNumber(phaseStats.length)} قدم
                        </span>
                      )}
                    </li>
                  )}
                  <StepTimelineRow
                    step={step}
                    projectId={projectId}
                    isCurrent={nextStep?.id === step.id}
                    isLast={index === orderedSteps.length - 1}
                    onToggleTask={handleToggleTask}
                    pendingTaskId={pendingTaskId}
                    isEditMode={isEditMode}
                    isEditingInline={editingStepId === step.id}
                    canMoveUp={canMoveUp}
                    canMoveDown={canMoveDown}
                    isMoveBusy={Boolean(movingStepId)}
                    onStartInlineEdit={() => setEditingStepId(step.id)}
                    onCancelInlineEdit={() => setEditingStepId(null)}
                    onMoveUp={() => {
                      const afterId = prevPrevStep && prevPrevStep.status !== 'done' ? prevPrevStep.id : null;
                      move(step.id, afterId);
                    }}
                    onMoveDown={() => {
                      if (!nextAdjacentStep) return;
                      move(step.id, nextAdjacentStep.id);
                    }}
                    onRequestDelete={() => setDeletingStep(step)}
                    commentCount={commentCountByStepId.get(step.id)}
                    isFocusTarget={focusStepId === step.id}
                  />
                </div>
              );
            })}
          </ol>

          {plan.deferredTopics.length > 0 && (
            <Card className="flex flex-col gap-3 border-accent/30 bg-accent-soft/20 p-5">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <h3 className="text-sm font-black text-ink">سرفصل‌های موکول‌شده به بعد</h3>
                <Badge variant="accent">{toFaNumber(plan.deferredTopics.length)} مورد</Badge>
              </div>
              <p className="text-xs leading-relaxed text-ink-soft">
                برای اینکه برنامه در زمان انتخابی تو واقع‌بینانه و قابل انجام باشد، این بخش‌ها به مرحلهٔ بعدی
                موکول شده‌اند:
              </p>
              <ul className="flex flex-col gap-2">
                {plan.deferredTopics.map((item, idx) => (
                  <li
                    key={`${item.title}-${idx}`}
                    className="flex flex-col gap-0.5 rounded-xl border border-line/70 bg-surface px-3.5 py-2.5 text-xs"
                  >
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="font-bold text-ink">
                        <BidiText>{item.title}</BidiText>
                      </span>
                      {item.phaseTitle && (
                        <Badge variant="neutral" className="text-[10px]">
                          <BidiText>{item.phaseTitle}</BidiText>
                        </Badge>
                      )}
                    </div>
                    {item.reason && (
                      <span className="text-ink-soft">
                        <BidiText>{item.reason}</BidiText>
                      </span>
                    )}
                  </li>
                ))}
              </ul>
            </Card>
          )}

          {plan.recommendedResources.length > 0 && (
            <Card className="flex flex-col gap-3 border-line bg-paper/50 p-5">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <h3 className="text-sm font-black text-ink">منابع پیشنهادی نقشهٔ راه</h3>
                <Badge variant="neutral">{toFaNumber(plan.recommendedResources.length)} منبع</Badge>
              </div>
              <ul className="flex flex-col gap-2">
                {plan.recommendedResources.map((res, idx) => (
                  <li
                    key={`${res.title}-${idx}`}
                    className="flex flex-col gap-0.5 rounded-xl border border-line/70 bg-surface px-3.5 py-2.5 text-xs"
                  >
                    <span className="font-bold text-ink">
                      {res.url ? (
                        <a
                          href={res.url}
                          target="_blank"
                          rel="noreferrer"
                          className="underline decoration-accent/50 underline-offset-4 hover:text-accent"
                        >
                          <BidiText>{res.title}</BidiText>
                        </a>
                      ) : (
                        <BidiText>{res.title}</BidiText>
                      )}
                    </span>
                    {res.note && (
                      <span className="text-ink-soft">
                        <BidiText>{res.note}</BidiText>
                      </span>
                    )}
                  </li>
                ))}
              </ul>
            </Card>
          )}
        </section>
      )}

      <AddPlanStepDialog
        projectId={projectId}
        steps={orderedSteps}
        isOpen={isAddStepOpen}
        onOpenChange={setIsAddStepOpen}
      />

      <DeletePlanStepDialog projectId={projectId} step={deletingStep} onClose={() => setDeletingStep(null)} />
    </div>
  );
};
