import {useQueryClient} from '@tanstack/react-query';
import {createFileRoute, Link} from '@tanstack/react-router';
import {
  AlertCircle,
  ArrowLeft,
  Bookmark,
  BookOpen,
  Check,
  CheckCircle2,
  Clock,
  Flame,
  FolderKanban,
  Loader2,
  Plus,
  RefreshCw,
  Sparkles
} from 'lucide-react';
import {useMemo, useState} from 'react';
import {cn} from 'tailwind-variants';

import {useGetMcpStatus} from '@API/Proxy/endpoints/mcp/mcp';
import {useGetProgress} from '@API/Proxy/endpoints/progress/progress';
import {useListProjects} from '@API/Proxy/endpoints/projects/projects';
import {useUpdateAnnotation} from '@API/Proxy/endpoints/reader/reader';
import {getGetTodayQueryKey, useGetToday} from '@API/Proxy/endpoints/today/today';
import type {AttentionReason, PlanTask, RereadItem, TodayAttention, TodayItem} from '@API/Proxy/types';
import {PendingPlanReviewsBanner} from '@Learner/components/PendingPlanReviewsBanner';
import {TodayReflectionCard} from '@Learner/components/TodayReflectionCard';
import {TaskCheckButton} from '@Plan/components/TaskCheckButton';
import {TaskKindIcon} from '@Plan/components/TaskKindIcon';
import {ATTENTION_META, TASK_KIND_META, TODAY_DONE_MESSAGES} from '@Plan/constants';
import {useToggleTaskDone} from '@Plan/hooks';
import {TodayPracticeSection} from '@Practice/components/TodayPracticeSection';
import {GoalIntake} from '@Projects/components/GoalIntake';
import {HIGH_IMPORTANCE_BADGE, HIGH_URGENCY_BADGE} from '@Projects/priorityMeta';
import {PROJECT_STATUS_META} from '@Projects/utils/statusMeta';
import {McpRunwayBanner} from '@Settings/modules/Mcp/components/McpRunwayBanner';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {PageTitle} from '@components/ui/PageTitle';
import {PageHeader} from '@components/widget/AppBar';
import {Heatmap} from '@components/widget/Heatmap';
import {useCurrentUser} from '@libs/Authentication';
import {daysAgoIsoDate, formatJalaliTodayFa, getUserTimeZone} from '@utils/date';
import {stagger} from '@utils/motion';
import {formatMinutesFa, toFaNumber} from '@utils/number';

export const Route = createFileRoute('/_protected/_page/')({
  component: HomePage
});

const ASSESSMENT_REASONS = new Set<AttentionReason>(['needs_assessment', 'assessment_in_progress']);

function DailyProgressRing({doneMinutes, plannedMinutes}: {doneMinutes: number; plannedMinutes: number}) {
  const ratio = plannedMinutes > 0 ? Math.min(1, doneMinutes / plannedMinutes) : 0;
  const radius = 20;
  const circumference = 2 * Math.PI * radius;
  const strokeDashoffset = circumference * (1 - ratio);
  const isComplete = plannedMinutes > 0 && doneMinutes >= plannedMinutes;

  return (
    <div className="flex items-center gap-3.5 rounded-full border border-line bg-surface px-4 py-2">
      <div className="relative grid size-11 shrink-0 place-items-center">
        <svg className="size-11 -rotate-90" viewBox="0 0 48 48" aria-hidden="true">
          <circle
            cx="24"
            cy="24"
            r={radius}
            fill="none"
            stroke="currentColor"
            strokeWidth="4"
            className="text-line"
          />
          <circle
            cx="24"
            cy="24"
            r={radius}
            fill="none"
            stroke="currentColor"
            strokeWidth="4"
            strokeLinecap="round"
            strokeDasharray={circumference}
            strokeDashoffset={strokeDashoffset}
            className={cn(
              'transition-[stroke-dashoffset] duration-500 ease-out',
              isComplete ? 'text-emerald-600' : 'text-accent'
            )}
          />
        </svg>
        <span className="absolute text-[11px] font-black text-ink">
          {toFaNumber(Math.round(ratio * 100))}٪
        </span>
      </div>

      <div className="flex flex-col">
        <span className="text-xs font-semibold text-ink-soft">پیشرفت امروز</span>
        <span className="text-sm font-bold text-ink">
          {toFaNumber(doneMinutes)} از {toFaNumber(plannedMinutes)} دقیقه
        </span>
      </div>
    </div>
  );
}

function TodayStepCard({
  item,
  onToggleTask,
  pendingTaskId
}: {
  item: TodayItem;
  onToggleTask: (task: PlanTask, projectId: string) => void;
  pendingTaskId?: string;
}) {
  const orderedTasks = useMemo(
    () => [...item.step.tasks].sort((a, b) => a.position - b.position),
    [item.step.tasks]
  );

  const firstUnfinishedTask = useMemo(() => orderedTasks.find((task) => !task.doneAt), [orderedTasks]);
  const doneCount = orderedTasks.filter((t) => Boolean(t.doneAt)).length;
  const isStepDone = orderedTasks.length > 0 && doneCount === orderedTasks.length;

  return (
    <Card
      className={cn('flex flex-col gap-5 p-6 sm:p-7', isStepDone && 'border-emerald-200/80 bg-surface/80')}
    >
      <div className="flex flex-col gap-2">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex flex-wrap items-center gap-2 text-xs font-semibold text-ink-soft">
            <Link
              to="/projects/$projectId"
              params={{projectId: item.projectId}}
              className="font-bold text-ink transition hover:text-accent"
            >
              <BidiText>{item.projectTitle}</BidiText>
            </Link>
            <span aria-hidden="true" className="text-ink-soft/40">
              ·
            </span>
            <span>
              قدم {toFaNumber(item.step.position)} از {toFaNumber(item.totalSteps)}
            </span>
            {item.urgency === 'high' && (
              <Badge variant={HIGH_URGENCY_BADGE.variant}>{HIGH_URGENCY_BADGE.label}</Badge>
            )}
            {item.importance === 'high' && (
              <Badge variant={HIGH_IMPORTANCE_BADGE.variant}>{HIGH_IMPORTANCE_BADGE.label}</Badge>
            )}
          </div>

          <div className="flex items-center gap-2">
            {isStepDone ? (
              <Badge variant="success">
                <CheckCircle2 className="size-3" />
                تمام شد
              </Badge>
            ) : (
              <span className="inline-flex items-center gap-1 text-xs font-semibold text-ink-soft">
                <Clock className="size-3.5" />
                {toFaNumber(item.step.minutes)} دقیقه
              </span>
            )}
          </div>
        </div>

        <h2 className="text-xl font-black tracking-tight text-ink sm:text-2xl">
          <BidiText>{item.step.title}</BidiText>
        </h2>
        <p className="max-w-prose text-sm leading-relaxed text-ink-soft">
          <BidiText>{item.step.summary}</BidiText>
        </p>
      </div>

      {orderedTasks.length > 0 && (
        <ul className="flex flex-col divide-y divide-line/60 border-t border-line/70 pt-2">
          {orderedTasks.map((task) => {
            const isDone = Boolean(task.doneAt);
            const kindMeta = TASK_KIND_META[task.kind];
            const kindLabel = kindMeta?.label || task.kind;

            return (
              <li key={task.id} className="flex items-center gap-3 py-3 first:pt-2 last:pb-0">
                <TaskCheckButton
                  done={isDone}
                  disabled={pendingTaskId === task.id}
                  label={isDone ? `لغو انجام ${task.title}` : `انجام شد: ${task.title}`}
                  onToggle={() => onToggleTask(task, item.projectId)}
                />

                <Link
                  to="/tasks/$taskId"
                  params={{taskId: task.id}}
                  className="group flex min-w-0 flex-1 items-center justify-between gap-3 rounded-xl py-0.5 outline-none focus-visible:ring-4 focus-visible:ring-accent/30"
                >
                  <div className="flex min-w-0 flex-1 flex-col gap-0.5">
                    <span
                      className={cn(
                        'text-sm font-bold transition group-hover:text-accent sm:text-base',
                        isDone ? 'text-ink-soft line-through decoration-ink-soft/40' : 'text-ink'
                      )}
                    >
                      <BidiText>{task.title}</BidiText>
                    </span>
                    <span className="inline-flex items-center gap-1.5 text-xs text-ink-soft">
                      <TaskKindIcon kind={task.kind} className="size-3.5" />
                      <span>{kindLabel}</span>
                      <span aria-hidden="true">·</span>
                      <span>{toFaNumber(task.minutes)} دقیقه</span>
                    </span>
                  </div>
                </Link>
              </li>
            );
          })}
        </ul>
      )}

      {firstUnfinishedTask && (
        <div className="flex flex-wrap items-center justify-start gap-3 border-t border-line/70 pt-4">
          <Link
            to="/tasks/$taskId"
            params={{taskId: firstUnfinishedTask.id}}
            className="inline-flex h-11 shrink-0 items-center justify-center gap-2 rounded-full bg-ink px-6 text-sm font-bold text-paper transition outline-none hover:bg-ink/90 focus-visible:ring-4 focus-visible:ring-accent/30"
          >
            {doneCount > 0 ? 'ادامه' : 'شروع'}
            <ArrowLeft className="size-4" />
          </Link>
          <span className="text-sm text-ink-soft">
            <BidiText>{firstUnfinishedTask.title}</BidiText>
          </span>
        </div>
      )}
    </Card>
  );
}

function AttentionCard({attention}: {attention: TodayAttention}) {
  const meta = ATTENTION_META[attention.reason];
  const isAssessment = ASSESSMENT_REASONS.has(attention.reason);

  return (
    <Card className="flex flex-col gap-3 p-5">
      <div className="flex items-start justify-between gap-2">
        <span className="truncate text-xs font-bold text-ink-soft">
          <BidiText>{attention.projectTitle}</BidiText>
        </span>
        <Badge variant={meta?.tone ?? 'neutral'}>{meta?.cta || 'بررسی'}</Badge>
      </div>

      <div className="flex flex-col gap-1">
        <h3 className="text-sm font-black text-ink">
          {meta?.title || <BidiText>{attention.projectTitle}</BidiText>}
        </h3>
        {meta?.description && <p className="text-xs leading-relaxed text-ink-soft">{meta.description}</p>}
      </div>

      {isAssessment ? (
        <Link
          to="/projects/$projectId/assessment"
          params={{projectId: attention.projectId}}
          className="inline-flex h-9 w-fit items-center gap-1.5 rounded-full bg-ink px-4 text-xs font-bold text-paper transition outline-none hover:bg-ink/90 focus-visible:ring-4 focus-visible:ring-accent/30"
        >
          {meta?.cta || 'ادامه'}
          <ArrowLeft className="size-3.5" />
        </Link>
      ) : (
        <Link
          to="/projects/$projectId"
          params={{projectId: attention.projectId}}
          className="inline-flex h-9 w-fit items-center gap-1.5 rounded-full border border-line bg-paper/70 px-4 text-xs font-bold text-ink transition outline-none hover:border-ink/40 focus-visible:ring-4 focus-visible:ring-accent/30"
        >
          {meta?.cta || 'مشاهده‌ی پروژه'}
          <ArrowLeft className="size-3.5" />
        </Link>
      )}
    </Card>
  );
}

function RereadsSection({
  rereads,
  onResolve,
  resolvingId
}: {
  rereads: RereadItem[];
  onResolve: (annotationId: string) => void;
  resolvingId: string | null;
}) {
  if (rereads.length === 0) return null;

  return (
    <section aria-label="برای دوباره خواندن" className="flex flex-col gap-3 pt-2">
      <div className="flex items-center gap-2">
        <Bookmark className="size-4 text-sky-600" />
        <h2 className="text-sm font-black text-ink">برای دوباره خواندن</h2>
        <span className="text-xs font-semibold text-ink-soft">({toFaNumber(rereads.length)})</span>
      </div>

      <Card className="divide-y divide-line/60 p-0">
        {rereads.map((item) => {
          const isResolving = resolvingId === item.annotationId;
          const sourceTitle = item.taskTitle ?? item.documentTitle ?? '';
          return (
            <div key={item.annotationId} className="flex flex-col gap-3 p-5 sm:p-6">
              <p className="line-clamp-3 border-s-2 border-sky-500/60 ps-3 text-sm leading-relaxed text-ink">
                <BidiText>{item.quote}</BidiText>
              </p>

              <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="flex min-w-0 flex-wrap items-center gap-1.5 text-xs text-ink-soft">
                  {sourceTitle && (
                    <>
                      <span className="truncate font-semibold text-ink">
                        <BidiText>{sourceTitle}</BidiText>
                      </span>
                      <span aria-hidden="true" className="text-ink-soft/40">
                        ·
                      </span>
                    </>
                  )}
                  <span className="truncate">
                    <BidiText>{item.projectTitle}</BidiText>
                  </span>
                </div>

                <div className="flex shrink-0 items-center gap-2">
                  {item.taskId ? (
                    <Link
                      to="/tasks/$taskId"
                      params={{taskId: item.taskId}}
                      search={{annotationId: item.annotationId}}
                      className="inline-flex h-8.5 items-center gap-1.5 rounded-full border border-line bg-paper/70 px-3.5 text-xs font-bold text-ink transition outline-none hover:border-ink/40 focus-visible:ring-4 focus-visible:ring-accent/30"
                    >
                      <BookOpen className="size-3.5" />
                      باز کردن در درس
                    </Link>
                  ) : item.documentId ? (
                    <Link
                      to="/projects/$projectId/documents/$documentId"
                      params={{projectId: item.projectId, documentId: item.documentId}}
                      search={{annotationId: item.annotationId}}
                      className="inline-flex h-8.5 items-center gap-1.5 rounded-full border border-line bg-paper/70 px-3.5 text-xs font-bold text-ink transition outline-none hover:border-ink/40 focus-visible:ring-4 focus-visible:ring-accent/30"
                    >
                      <BookOpen className="size-3.5" />
                      باز کردن در متن
                    </Link>
                  ) : null}

                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    isDisabled={isResolving}
                    onPress={() => onResolve(item.annotationId)}
                    className="h-8.5 px-3 text-xs"
                  >
                    {isResolving ? (
                      <Loader2 className="size-3.5 animate-spin" />
                    ) : (
                      <Check className="size-3.5" />
                    )}
                    خوندم
                  </Button>
                </div>
              </div>
            </div>
          );
        })}
      </Card>
    </section>
  );
}

/** «امروز» — the learner's daily plan across all active projects. */
function HomePage() {
  const user = useCurrentUser();
  const queryClient = useQueryClient();
  const tz = useMemo(() => getUserTimeZone(), []);

  const todayQuery = useGetToday({tz});
  const projectsQuery = useListProjects();
  const mcpStatusQuery = useGetMcpStatus({tz}, {query: {staleTime: 60_000}});
  const mcpStatus = mcpStatusQuery.data?.status === 200 ? mcpStatusQuery.data.data : undefined;
  const progressParams = useMemo(() => ({tz, from: daysAgoIsoDate(89), to: daysAgoIsoDate(0)}), [tz]);
  const progressQuery = useGetProgress(progressParams, {query: {staleTime: 60_000}});

  const {toggle, pendingTaskId} = useToggleTaskDone();
  const updateAnnotation = useUpdateAnnotation();
  const [resolvingRereadId, setResolvingRereadId] = useState<string | null>(null);

  const handleResolveReread = async (annotationId: string) => {
    setResolvingRereadId(annotationId);
    try {
      await updateAnnotation.mutateAsync({annotationId, data: {resolved: true}});
      await queryClient.invalidateQueries({queryKey: getGetTodayQueryKey()});
    } finally {
      setResolvingRereadId(null);
    }
  };

  const today = todayQuery.data?.status === 200 ? todayQuery.data.data : undefined;
  const projects = projectsQuery.data?.status === 200 ? projectsQuery.data.data : [];
  const progress = progressQuery.data?.status === 200 ? progressQuery.data.data : undefined;
  const todayActiveMinutes = progress ? Math.round(progress.totals.todaySeconds / 60) : 0;

  const isLoading = todayQuery.isPending || projectsQuery.isPending;
  const fetchError = todayQuery.error || projectsQuery.error;

  const isEmptyAccount =
    !isLoading &&
    !fetchError &&
    projects.length === 0 &&
    (today?.items.length ?? 0) === 0 &&
    (today?.attention.length ?? 0) === 0 &&
    (today?.rereads.length ?? 0) === 0;

  const allDoneToday = useMemo(() => {
    if (!today || today.items.length === 0) return false;
    return today.items.every(
      (item) => item.step.tasks.length > 0 && item.step.tasks.every((task) => Boolean(task.doneAt))
    );
  }, [today]);

  const todayDate = today?.date;
  const celebrationMessage = useMemo(() => {
    const messages = TODAY_DONE_MESSAGES.filter((msg) => msg.trim().length > 0);
    if (messages.length === 0) return 'آفرین! همه‌ی کارهای امروزت را انجام دادی.';
    // Deterministic per day so the copy doesn't flicker on re-renders.
    const seed = todayDate ? todayDate.split('').reduce((acc, ch) => acc + ch.charCodeAt(0), 0) : 0;
    return messages[seed % messages.length];
  }, [todayDate]);

  const handleToggleTask = (task: PlanTask, projectId: string) => {
    toggle({taskId: task.id, done: !task.doneAt, projectId});
  };

  const todayDateLabel = today?.date ? formatJalaliTodayFa(today.date) : null;
  const firstProjectForNext = today?.items[0]?.projectId ?? projects[0]?.id;

  return (
    <section className="flex flex-col gap-7 lg:gap-8">
      <PageHeader title="امروز" />

      <PageTitle
        title="امروز"
        subtitle={
          <span className="inline-flex flex-wrap items-center gap-x-2 gap-y-1">
            <span>
              سلام <BidiText>{user.name}</BidiText> 👋{todayDateLabel && <span> · {todayDateLabel}</span>}
            </span>
            {progress && (progress.streak.current > 0 || progress.totals.todaySeconds > 0) && (
              <>
                <span aria-hidden="true" className="text-ink-soft/40">
                  ·
                </span>
                <Link
                  to="/progress"
                  className="inline-flex flex-wrap items-center gap-x-1.5 gap-y-1 font-semibold whitespace-nowrap text-ink transition outline-none hover:text-accent focus-visible:ring-2 focus-visible:ring-accent/40"
                >
                  {progress.streak.current > 0 && (
                    <span className="inline-flex items-center gap-1">
                      <Flame className="size-3.5 text-accent" aria-hidden="true" />
                      <span>{toFaNumber(progress.streak.current)} روز پشت سر هم</span>
                    </span>
                  )}
                  {progress.streak.current > 0 && progress.totals.todaySeconds > 0 && (
                    <span aria-hidden="true" className="text-ink-soft/40">
                      ·
                    </span>
                  )}
                  {progress.totals.todaySeconds > 0 && (
                    <span>
                      امروز {todayActiveMinutes < 1 ? 'کمتر از ۱ دقیقه' : formatMinutesFa(todayActiveMinutes)}{' '}
                      مطالعه
                    </span>
                  )}
                </Link>
              </>
            )}
          </span>
        }
        actions={
          <>
            {today && today.plannedMinutes > 0 && (
              <DailyProgressRing doneMinutes={today.doneMinutes} plannedMinutes={today.plannedMinutes} />
            )}

            {!isLoading && projects.length > 0 && (
              <Link
                to="/projects/new"
                className="inline-flex h-12 items-center justify-center gap-2 rounded-full bg-ink px-6 text-sm font-bold text-paper transition outline-none hover:bg-ink/90 focus-visible:ring-4 focus-visible:ring-accent/30 lg:hidden"
              >
                <Plus className="size-4" />
                یادگیری تازه
              </Link>
            )}
          </>
        }
      />

      {/* Loading skeletons */}
      {isLoading && (
        <div className="grid items-start gap-8 lg:grid-cols-[minmax(0,1fr)_20rem]">
          <div className="flex flex-col gap-5">
            <Card className="h-56 animate-pulse bg-surface/70" />
            <Card className="h-44 animate-pulse bg-surface/70" />
          </div>
          <div className="hidden flex-col gap-4 lg:flex">
            <Card className="h-36 animate-pulse bg-surface/70" />
            <Card className="h-40 animate-pulse bg-surface/70" />
          </div>
        </div>
      )}

      {/* Error state */}
      {!isLoading && fetchError && (
        <Card className="flex flex-col items-start gap-4 p-6">
          <div className="flex items-center gap-2 text-danger">
            <AlertCircle className="size-5 shrink-0" />
            <h2 className="font-bold">دریافت برنامه‌ی امروز انجام نشد</h2>
          </div>
          <p className="text-sm text-ink-soft">{fetchError.message}</p>
          <Button
            type="button"
            variant="outline"
            size="sm"
            onPress={() => {
              void todayQuery.refetch();
              void projectsQuery.refetch();
            }}
          >
            <RefreshCw className="size-3.5" />
            تلاش دوباره
          </Button>
        </Card>
      )}

      {/* Empty state: no projects yet */}
      {!isLoading &&
        !fetchError &&
        !(isEmptyAccount && mcpStatus && (!mcpStatus.serverModel || mcpStatus.mode === 'agent')) && (
          <McpRunwayBanner tz={tz} />
        )}

      {isEmptyAccount && <GoalIntake className="max-w-4xl" />}

      {/* Main Today layout */}
      {!isLoading && !fetchError && !isEmptyAccount && today && (
        <div className="motion-reveal grid items-start gap-8 lg:grid-cols-[minmax(0,1fr)_19rem] xl:grid-cols-[minmax(0,1fr)_21rem]">
          {/* Main column: today's steps */}
          <div className="flex min-w-0 flex-col gap-5">
            <PendingPlanReviewsBanner />

            {allDoneToday && (
              <Card className="flex flex-col items-start gap-4 border-emerald-200/90 bg-emerald-50/50 p-6">
                <div className="flex items-start gap-3">
                  <span className="grid size-10 shrink-0 place-items-center rounded-full bg-emerald-100 text-emerald-700">
                    <Sparkles className="size-5" />
                  </span>
                  <div className="flex flex-col gap-1">
                    <h2 className="text-lg font-black text-ink">{celebrationMessage}</h2>
                    <p className="text-sm text-ink-soft">
                      اگر هنوز انرژی داری، می‌توانی قدم بعدی را از صفحه‌ی پروژه شروع کنی.
                    </p>
                  </div>
                </div>

                {firstProjectForNext && (
                  <Link
                    to="/projects/$projectId"
                    params={{projectId: firstProjectForNext}}
                    className="inline-flex h-10 shrink-0 items-center gap-1.5 rounded-full bg-ink px-5 text-sm font-bold text-paper transition hover:bg-ink/90"
                  >
                    دیدن قدم بعدی
                    <ArrowLeft className="size-4" />
                  </Link>
                )}
              </Card>
            )}

            {today.items.length > 0 ? (
              today.items.map((item) => (
                <TodayStepCard
                  key={`${item.projectId}:${item.step.id}`}
                  item={item}
                  onToggleTask={handleToggleTask}
                  pendingTaskId={pendingTaskId}
                />
              ))
            ) : (
              <Card className="flex flex-col items-start gap-4 p-6 sm:p-8">
                <h2 className="text-xl font-black tracking-tight text-ink">امروز کاری در صف یادگیری نیست</h2>
                <p className="max-w-prose text-sm leading-relaxed text-ink-soft">
                  پروژه‌هایت هنوز برنامه‌ی آماده ندارند یا تمام شده‌اند. از کارت‌های کنار صفحه مرحله‌ی بعدی هر
                  پروژه را ادامه بده یا یادگیری تازه‌ای شروع کن.
                </p>
                <Link
                  to="/projects/new"
                  className="inline-flex h-11 items-center gap-2 rounded-full bg-ink px-6 text-sm font-bold text-paper transition hover:bg-ink/90"
                >
                  <Plus className="size-4" />
                  یادگیری تازه
                </Link>
              </Card>
            )}

            <TodayPracticeSection practice={today.practice} />

            <RereadsSection
              rereads={today.rereads}
              onResolve={(id) => void handleResolveReread(id)}
              resolvingId={resolvingRereadId}
            />
          </div>

          {/* Side column: attention cards + reflection + 3-month heatmap + compact projects list */}
          <aside className="flex min-w-0 flex-col gap-6">
            <TodayReflectionCard todayDate={today.date} projects={projects} />

            {today.attention.length > 0 && (
              <div className="flex flex-col gap-3">
                <h2 className="text-xs font-bold text-ink-soft">نیازمند توجه</h2>
                {today.attention.map((att) => (
                  <AttentionCard key={`${att.projectId}:${att.reason}`} attention={att} />
                ))}
              </div>
            )}

            {progress && (
              <div className="flex flex-col gap-3 rounded-card border border-line bg-surface/80 p-5">
                <div className="flex items-center justify-between gap-2">
                  <h2 className="text-sm font-bold text-ink">۳ ماه اخیر</h2>
                  <Link
                    to="/progress"
                    className="inline-flex items-center gap-1 text-xs font-bold text-accent transition outline-none hover:text-accent/80 focus-visible:ring-2 focus-visible:ring-accent/40"
                  >
                    <span>پیشرفت کامل</span>
                    <ArrowLeft className="size-3.5" />
                  </Link>
                </div>

                <Heatmap
                  days={progress.days}
                  from={progress.from}
                  to={progress.to}
                  dailyGoalMinutes={progress.dailyGoalMinutes}
                  size="sm"
                  hideLegend
                  ariaLabel="تقویم مطالعه‌ی ۳ ماه اخیر"
                />
              </div>
            )}

            {projects.length > 0 && (
              <div className="flex flex-col gap-3 rounded-card border border-line bg-surface/80 p-5">
                <div className="flex items-center justify-between gap-2">
                  <h2 className="inline-flex items-center gap-1.5 text-sm font-bold text-ink">
                    <FolderKanban className="size-4 text-ink-soft" />
                    پروژه‌ها
                  </h2>
                  <Link
                    to="/projects/new"
                    className="inline-flex items-center gap-1 text-xs font-bold text-accent transition hover:text-accent/80"
                  >
                    <Plus className="size-3.5" />
                    یادگیری تازه
                  </Link>
                </div>

                <ul className="flex flex-col divide-y divide-line/60">
                  {projects.map((project, index) => {
                    const statusMeta = PROJECT_STATUS_META[project.status];
                    return (
                      <li
                        key={project.id}
                        className="motion-stagger py-2.5 first:pt-1 last:pb-0"
                        style={stagger(index)}
                      >
                        <Link
                          to="/projects/$projectId"
                          params={{projectId: project.id}}
                          className="group flex items-center justify-between gap-2 outline-none"
                        >
                          <span className="truncate text-sm font-semibold text-ink transition group-hover:text-accent">
                            <BidiText>{project.title}</BidiText>
                          </span>
                          <Badge variant={statusMeta.variant}>{statusMeta.label}</Badge>
                        </Link>
                      </li>
                    );
                  })}
                </ul>
              </div>
            )}
          </aside>
        </div>
      )}
    </section>
  );
}
