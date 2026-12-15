import {useQueryClient} from '@tanstack/react-query';
import {createFileRoute, Link} from '@tanstack/react-router';
import {
  AlertCircle,
  Check,
  CheckCircle2,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  Clock,
  Eye,
  Lightbulb,
  ListChecks,
  Loader2,
  RefreshCw,
  Undo2
} from 'lucide-react';
import {useEffect, useMemo, useRef, useState} from 'react';
import {Button as AriaButton, Disclosure, DisclosurePanel} from 'react-aria-components';
import {cn} from 'tailwind-variants';
import {z} from 'zod';

import {
  getGetTaskQueryKey,
  useGenerateLesson,
  useGetPlan,
  useGetTask,
  usePutTaskNote
} from '@API/Proxy/endpoints/plan/plan';
import {
  getGetTaskExerciseQueryKey,
  useGenerateTaskExercise,
  useGetTaskExercise
} from '@API/Proxy/endpoints/practice/practice';
import type {ActivityKind, CodeExercise, TaskDetail} from '@API/Proxy/types';
import {TaskExamplesPanel} from '@Learner/components/TaskExamplesPanel';
import {TaskReflectionPrompt} from '@Learner/components/TaskReflectionPrompt';
import {PlanErrorAlert} from '@Plan/components/PlanErrorAlert';
import {StepCommentsSection} from '@Plan/components/StepCommentsSection';
import {StepFeedbackCard} from '@Plan/components/StepFeedbackCard';
import {StepPodcastCard} from '@Plan/components/StepPodcastCard';
import {StepTasksList} from '@Plan/components/StepTasksList';
import {TaskKindIcon} from '@Plan/components/TaskKindIcon';
import {WaitingPanel} from '@Plan/components/WaitingPanel';
import {LESSON_WAITING_MESSAGES, TASK_KIND_META} from '@Plan/constants';
import {useToggleTaskDone} from '@Plan/hooks';
import {CodeExerciseView} from '@Practice/components/CodeExerciseView';
import {CODE_EXERCISE_COPY} from '@Practice/constants';
import {DocumentReader} from '@Reader/components/DocumentReader';
import {MarkdownContent} from '@Reader/components/MarkdownContent';
import {ReadingSurface} from '@Reader/components/ReadingSurface';
import type {ReadingTarget} from '@Reader/types';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {AppBar, HeaderBackLink, HeaderBreadcrumb} from '@components/widget/AppBar';
import {useStudyActivity} from '@libs/Activity';
import {ApiError} from '@libs/Http';
import {toFaNumber} from '@utils/number';
import {usePollingGuard} from '@utils/usePollingTimeout';

const GROUP_CONTENT_PENDING_MESSAGE =
  'سازندهٔ گروه هنوز این بخش را نساخته است؛ به‌محض ساخته شدن، برای تو هم نمایش داده می‌شود.';

const isGroupContentPendingError = (error: unknown): boolean =>
  error instanceof ApiError && error.status === 409 && error.code === 'group_content_pending';

const groupPendingLessonTaskIds = new Set<string>();
const groupPendingExerciseTaskIds = new Set<string>();

function GroupContentPendingCard() {
  return (
    <Card className="motion-fade flex items-start gap-3 border-line bg-surface p-6">
      <span className="grid size-10 shrink-0 place-items-center rounded-2xl bg-paper text-ink-soft">
        <Clock className="size-5" aria-hidden="true" />
      </span>
      <div className="flex flex-col gap-1">
        <p className="text-sm font-bold text-ink">در انتظار آماده‌سازی توسط سازندهٔ گروه</p>
        <p className="text-sm leading-relaxed text-ink-soft">{GROUP_CONTENT_PENDING_MESSAGE}</p>
      </div>
    </Card>
  );
}

const taskSearchSchema = z.object({
  annotationId: z.string().optional(),
  podcast: z.boolean().optional()
});

export const Route = createFileRoute('/_protected/_focus/tasks/$taskId')({
  validateSearch: taskSearchSchema,
  component: TaskPage
});

function TaskNoteEditor({
  task,
  id,
  label,
  placeholder,
  rows = 6
}: {
  task: TaskDetail;
  id: string;
  label: string;
  placeholder: string;
  rows?: number;
}) {
  const queryClient = useQueryClient();
  const [body, setBody] = useState(task.note ?? '');
  const [status, setStatus] = useState<'idle' | 'saving' | 'saved' | 'error'>('idle');
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const {mutate: saveNote} = usePutTaskNote();

  useEffect(
    () => () => {
      if (timerRef.current) clearTimeout(timerRef.current);
    },
    []
  );

  const handleChange = (value: string) => {
    setBody(value);
    setStatus('saving');

    if (timerRef.current) clearTimeout(timerRef.current);
    timerRef.current = setTimeout(() => {
      saveNote(
        {taskId: task.id, data: {body: value}},
        {
          onSuccess: () => {
            setStatus('saved');
            queryClient.setQueryData(getGetTaskQueryKey(task.id), (prev) => {
              if (!prev || prev.status !== 200) return prev;
              return {...prev, data: {...prev.data, note: value || null}};
            });
          },
          onError: () => {
            setStatus('error');
          }
        }
      );
    }, 600);
  };

  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-center justify-between gap-2">
        <label htmlFor={id} className="text-sm font-bold text-ink">
          {label}
        </label>
        <span aria-live="polite" className="text-xs font-semibold text-ink-soft">
          {status === 'saving' && 'در حال ذخیره…'}
          {status === 'saved' && <span className="text-emerald-700">ذخیره شد</span>}
          {status === 'error' && <span className="text-danger">ذخیره انجام نشد</span>}
        </span>
      </div>
      <textarea
        id={id}
        rows={rows}
        dir="rtl"
        value={body}
        onChange={(event) => handleChange(event.target.value)}
        placeholder={placeholder}
        className="w-full resize-y rounded-card border-2 border-line bg-surface p-5 text-base leading-relaxed text-ink outline-none transition placeholder:text-ink-soft/60 focus:border-ink"
      />
    </div>
  );
}

function ReadTaskFocusCard({focus}: {focus: string}) {
  return (
    <Card className="flex flex-col gap-3 p-6 sm:p-7">
      <span className="text-xs font-bold text-accent">به چه چیزهایی دقت کنی</span>
      <div className="[&>*:first-child]:mt-0 [&>*:last-child]:mb-0">
        <MarkdownContent content={focus} />
      </div>
    </Card>
  );
}

function ReadTaskMissingDocBody({task}: {task: TaskDetail}) {
  return (
    <div className="flex flex-col gap-6">
      {task.focus && <ReadTaskFocusCard focus={task.focus} />}

      <Card className="flex items-start gap-3 border-amber-200/80 bg-amber-50/50 p-5 text-sm text-ink">
        <AlertCircle className="mt-0.5 size-5 shrink-0 text-accent" />
        <div className="flex flex-col gap-1">
          <p className="font-bold">سند مرتبط با این کار در دسترس نیست</p>
          <p className="text-ink-soft">
            ممکن است منبع این سند حذف شده باشد. می‌توانی پس از مطالعه، این کار را انجام‌شده علامت بزنی یا از
            صفحه‌ی پروژه منابع را بررسی کنی.
          </p>
        </div>
      </Card>
    </div>
  );
}

function LessonTaskBody({
  task,
  isPollingPaused,
  isChecking,
  onManualCheck
}: {
  task: TaskDetail;
  isPollingPaused: boolean;
  isChecking: boolean;
  onManualCheck: () => void;
}) {
  const queryClient = useQueryClient();
  const triggeredTaskRef = useRef<string | null>(null);

  const generateLesson = useGenerateLesson({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 202) {
          groupPendingLessonTaskIds.delete(task.id);
          queryClient.setQueryData(getGetTaskQueryKey(task.id), {
            status: 200 as const,
            data: res.data,
            headers: res.headers
          });
        }
      },
      onError: (err) => {
        if (isGroupContentPendingError(err)) {
          groupPendingLessonTaskIds.add(task.id);
        }
      }
    }
  });

  useEffect(() => {
    if (task.lessonStatus !== 'none') {
      groupPendingLessonTaskIds.delete(task.id);
      return;
    }
    if (groupPendingLessonTaskIds.has(task.id)) return;
    if (triggeredTaskRef.current === task.id) return;
    triggeredTaskRef.current = task.id;
    generateLesson.mutate({taskId: task.id});
  }, [generateLesson, task.id, task.lessonStatus]);

  const isGroupPending =
    isGroupContentPendingError(generateLesson.error) ||
    (task.lessonStatus === 'none' && groupPendingLessonTaskIds.has(task.id));

  return (
    <div className="flex flex-col gap-6">
      {task.focus && (
        <div className="rounded-2xl border border-line bg-surface/80 px-5 py-4">
          <span className="mb-1.5 block text-xs font-bold text-accent">چکیده‌ی این درس</span>
          <div className="text-sm [&>*:first-child]:mt-0 [&>*:last-child]:mb-0 [&_p]:my-2 [&_p]:text-sm">
            <MarkdownContent content={task.focus} />
          </div>
        </div>
      )}

      {isGroupPending && <GroupContentPendingCard />}

      {generateLesson.error && !isGroupPending && (
        <PlanErrorAlert error={generateLesson.error} projectId={task.projectId} />
      )}

      {(task.lessonStatus === 'none' || task.lessonStatus === 'generating') &&
        !generateLesson.error &&
        !isGroupPending && (
          <WaitingPanel
            title="در حال نوشتن درس تو"
            messages={LESSON_WAITING_MESSAGES}
            fallbackMessage="بر اساس سطحت، یه درس کوتاه و شخصی برات می‌نویسیم…"
            hint="به‌محض آماده شدن، متن درس خودکار نمایش داده می‌شود."
            isPollingPaused={isPollingPaused}
            isChecking={isChecking}
            onManualCheck={onManualCheck}
          />
        )}

      {task.lessonStatus === 'failed' && (
        <Card className="flex flex-col items-start gap-4 border-danger/30 p-6">
          <div className="flex items-center gap-2 text-danger">
            <AlertCircle className="size-5 shrink-0" />
            <h2 className="font-bold">نوشتن درس انجام نشد</h2>
          </div>
          <p className="text-sm leading-relaxed text-ink-soft">
            {task.lessonError?.trim() ? (
              <BidiText>{task.lessonError.trim()}</BidiText>
            ) : (
              'مشکلی هنگام آماده‌سازی این درس پیش آمد. دوباره تلاش کن.'
            )}
          </p>
          <Button
            type="button"
            variant="outline"
            size="sm"
            isDisabled={generateLesson.isPending}
            onPress={() => generateLesson.mutate({taskId: task.id})}
          >
            <RefreshCw className={cn('size-4', generateLesson.isPending && 'animate-spin')} />
            تلاش دوباره
          </Button>
        </Card>
      )}

      {task.lessonStatus === 'ready' && task.lessonContent && (
        <article className="w-full max-w-[var(--reader-max-width)]">
          <MarkdownContent content={task.lessonContent} readerMode />
        </article>
      )}
    </div>
  );
}

function ExerciseTaskBody({task}: {task: TaskDetail}) {
  return (
    <div className="flex flex-col gap-5">
      {task.prompt && (
        <Card className="p-6 sm:p-8">
          <div className="[&>*:first-child]:mt-0 [&>*:last-child]:mb-0">
            <MarkdownContent content={task.prompt} />
          </div>
        </Card>
      )}

      {task.hint && (
        <Disclosure className="overflow-hidden rounded-card border border-line bg-surface">
          {({isExpanded}) => (
            <>
              <AriaButton
                slot="trigger"
                className="flex w-full cursor-pointer items-center justify-between gap-3 px-5 py-4 text-start transition outline-none hover:bg-paper/60 focus-visible:ring-4 focus-visible:ring-inset focus-visible:ring-accent/30"
              >
                <span className="inline-flex items-center gap-2 text-sm font-bold text-ink">
                  <Lightbulb className="size-4 text-accent" />
                  راهنمایی
                </span>
                <ChevronDown
                  className={cn(
                    'size-4 text-ink-soft transition-transform duration-200',
                    isExpanded && 'rotate-180'
                  )}
                />
              </AriaButton>
              <DisclosurePanel className="border-t border-line px-5 py-4">
                <div className="[&>*:first-child]:mt-0 [&>*:last-child]:mb-0">
                  <MarkdownContent content={task.hint ?? ''} />
                </div>
              </DisclosurePanel>
            </>
          )}
        </Disclosure>
      )}

      {task.solution && (
        <Disclosure className="overflow-hidden rounded-card border border-line bg-surface">
          {({isExpanded}) => (
            <>
              <AriaButton
                slot="trigger"
                className="flex w-full cursor-pointer items-center justify-between gap-3 px-5 py-4 text-start transition outline-none hover:bg-paper/60 focus-visible:ring-4 focus-visible:ring-inset focus-visible:ring-accent/30"
              >
                <span className="inline-flex items-center gap-2 text-sm font-bold text-ink">
                  <Eye className="size-4 text-ink-soft" />
                  جواب
                </span>
                <ChevronDown
                  className={cn(
                    'size-4 text-ink-soft transition-transform duration-200',
                    isExpanded && 'rotate-180'
                  )}
                />
              </AriaButton>
              <DisclosurePanel className="border-t border-line px-5 py-4">
                <div className="[&>*:first-child]:mt-0 [&>*:last-child]:mb-0">
                  <MarkdownContent content={task.solution ?? ''} />
                </div>
              </DisclosurePanel>
            </>
          )}
        </Disclosure>
      )}

      <TaskNoteEditor
        task={task}
        id={`exercise-note-${task.id}`}
        label="یادداشت شخصی (اختیاری)"
        placeholder="راه‌حل، نکته‌ها یا برداشتت از این تمرین را اینجا بنویس…"
        rows={4}
      />
    </div>
  );
}

function CollapsibleTaskNote({task}: {task: TaskDetail}) {
  return (
    <Disclosure className="overflow-hidden rounded-card border border-line bg-surface">
      {({isExpanded}) => (
        <>
          <AriaButton
            slot="trigger"
            className="flex w-full cursor-pointer items-center justify-between gap-3 px-5 py-4 text-start transition outline-none hover:bg-paper/60 focus-visible:ring-4 focus-visible:ring-inset focus-visible:ring-accent/30"
          >
            <span className="text-sm font-bold text-ink">{CODE_EXERCISE_COPY.taskNoteToggle}</span>
            <ChevronDown
              className={cn(
                'size-4 text-ink-soft transition-transform duration-200',
                isExpanded && 'rotate-180'
              )}
            />
          </AriaButton>
          <DisclosurePanel className="border-t border-line px-5 py-4">
            <TaskNoteEditor
              task={task}
              id={`code-exercise-note-${task.id}`}
              label={CODE_EXERCISE_COPY.taskNoteToggle}
              placeholder={CODE_EXERCISE_COPY.taskNotePlaceholder}
              rows={4}
            />
          </DisclosurePanel>
        </>
      )}
    </Disclosure>
  );
}

function CodeExerciseTaskBody({
  task,
  exercise,
  onGenerate,
  isGenerating,
  generateError,
  isGroupPending
}: {
  task: TaskDetail;
  exercise: CodeExercise;
  onGenerate: () => void;
  isGenerating: boolean;
  generateError: ApiError | null;
  isGroupPending?: boolean;
}) {
  return (
    <div className="flex flex-col gap-6">
      <CodeExerciseView
        exercise={exercise}
        onGenerate={onGenerate}
        isGenerating={isGenerating}
        generateError={generateError}
        isGroupPending={isGroupPending}
      />
      <CollapsibleTaskNote task={task} />
    </div>
  );
}

function RecapTaskBody({task}: {task: TaskDetail}) {
  return (
    <div className="flex flex-col gap-5">
      {task.prompt && (
        <Card className="p-6 sm:p-8">
          <div className="[font-family:var(--reader-font)] [&>*:first-child]:mt-0 [&>*:last-child]:mb-0">
            <MarkdownContent content={task.prompt} readerMode />
          </div>
        </Card>
      )}

      <TaskNoteEditor
        task={task}
        id={`recap-answer-${task.id}`}
        label="با زبان خودت بنویس"
        placeholder="اینجا خلاصه یا توضیح خودت را بنویس تا مطمئن شوی خوب جا افتاده…"
        rows={7}
      />
    </div>
  );
}

function TaskPage() {
  const {taskId} = Route.useParams();
  const {annotationId, podcast} = Route.useSearch();
  const queryClient = useQueryClient();
  const [isPodcastPlaying, setIsPodcastPlaying] = useState(false);

  const lessonTarget = useMemo<ReadingTarget>(() => ({kind: 'lesson', taskId}), [taskId]);

  const lessonPoll = usePollingGuard();
  const exercisePoll = usePollingGuard();

  const taskQuery = useGetTask(taskId, {
    query: {
      refetchInterval: (query) => {
        const res = query.state.data;
        if (res?.status !== 200) return false;
        const active =
          res.data.kind === 'lesson' && res.data.lessonStatus === 'generating' ? 'generating' : false;
        return lessonPoll.poll(active, 2500);
      }
    }
  });

  const task = taskQuery.data?.status === 200 ? taskQuery.data.data : undefined;

  const isExerciseTask = task?.kind === 'exercise';

  const activityKind: ActivityKind =
    task?.kind === 'read' ? 'read' : task?.kind === 'exercise' ? 'code' : 'lesson';

  useStudyActivity({
    kind: isPodcastPlaying ? 'listen' : activityKind,
    projectId: task?.projectId,
    documentId: task?.documentId,
    taskId,
    enabled: Boolean(task),
    keepActive: isPodcastPlaying
  });

  const taskExerciseQuery = useGetTaskExercise(task?.id ?? '', {
    query: {
      enabled: Boolean(task && isExerciseTask),
      retry: (count, error) => error.status !== 404 && count < 2,
      refetchInterval: (query) => {
        const res = query.state.data;
        if (res?.status !== 200) return false;
        return exercisePoll.poll(res.data.status === 'pending' ? 'pending' : false, 3000);
      }
    }
  });

  const taskExercise = taskExerciseQuery.data?.status === 200 ? taskExerciseQuery.data.data : undefined;

  const generateTaskExercise = useGenerateTaskExercise({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 202 && task) {
          groupPendingExerciseTaskIds.delete(task.id);
          queryClient.setQueryData(getGetTaskExerciseQueryKey(task.id), {
            status: 200 as const,
            data: res.data,
            headers: res.headers
          });
        }
      },
      onError: (err, variables) => {
        if (isGroupContentPendingError(err)) {
          groupPendingExerciseTaskIds.add(variables.taskId);
        }
      }
    }
  });

  const triggeredExerciseRef = useRef<string | null>(null);
  useEffect(() => {
    if (!task || !isExerciseTask) return;
    if (taskExercise?.status && taskExercise.status !== 'none') {
      groupPendingExerciseTaskIds.delete(task.id);
      return;
    }
    if (taskExercise?.status !== 'none') return;
    if (groupPendingExerciseTaskIds.has(task.id)) return;
    if (triggeredExerciseRef.current === task.id) return;
    triggeredExerciseRef.current = task.id;
    generateTaskExercise.mutate({taskId: task.id});
  }, [generateTaskExercise, isExerciseTask, task, taskExercise?.status]);

  const isExerciseGroupPending = Boolean(
    task &&
    (isGroupContentPendingError(generateTaskExercise.error) ||
      (taskExercise?.status === 'none' && groupPendingExerciseTaskIds.has(task.id)))
  );

  const isFullWidthCodeExercise = Boolean(
    task && isExerciseTask && taskExercise && taskExercise.status === 'ready'
  );
  const showCodeExerciseState = Boolean(
    task && isExerciseTask && taskExercise && taskExercise.status !== 'not_applicable'
  );

  const planQuery = useGetPlan(task?.projectId ?? '', {
    query: {
      enabled: Boolean(task?.projectId),
      retry: (count, error) => error.status !== 404 && count < 2
    }
  });

  const plan = planQuery.data?.status === 200 ? planQuery.data.data : undefined;
  const currentStep = plan?.steps.find((step) => step.id === task?.stepId);

  const {toggleAsync, isPending: isToggling} = useToggleTaskDone();
  const [toggleError, setToggleError] = useState<string | null>(null);
  const [reflectionPromptTaskId, setReflectionPromptTaskId] = useState<string | null>(null);

  const showReflectionPrompt = Boolean(task && reflectionPromptTaskId === task.id);

  const handleMarkDone = async () => {
    if (!task) return;
    setToggleError(null);
    try {
      await toggleAsync({taskId: task.id, done: true, projectId: task.projectId});
      setReflectionPromptTaskId(task.id);
    } catch {
      setToggleError('ذخیره‌ی وضعیت انجام نشد. دوباره تلاش کن.');
    }
  };

  const handleUndoDone = async () => {
    if (!task) return;
    setToggleError(null);
    try {
      await toggleAsync({taskId: task.id, done: false, projectId: task.projectId});
      setReflectionPromptTaskId(null);
    } catch {
      setToggleError('برگرداندن وضعیت انجام نشد. دوباره تلاش کن.');
    }
  };

  const kindMeta = task ? TASK_KIND_META[task.kind] : undefined;
  const isDone = Boolean(task?.doneAt);
  const isReadyLesson = Boolean(
    task && task.kind === 'lesson' && task.lessonStatus === 'ready' && task.lessonContent
  );

  const readDocumentIds = useMemo(() => {
    if (!task || task.kind !== 'read') return [];
    return task.documentId ? [task.documentId] : [];
  }, [task]);

  const [selectedDocId, setSelectedDocId] = useState<string | null>(null);
  const activeReadDocId =
    selectedDocId && readDocumentIds.includes(selectedDocId) ? selectedDocId : (readDocumentIds[0] ?? null);
  const isInlineRead = Boolean(task && task.kind === 'read' && activeReadDocId);
  const hasReadingSurface = isReadyLesson || isInlineRead;

  const stepTasksPrimaryTab =
    task && currentStep && currentStep.tasks.length > 0
      ? {
          label: 'کارهای قدم',
          icon: <ListChecks className="size-3.5 shrink-0" />,
          content: (
            <div className="flex flex-col gap-3">
              <div className="flex flex-col gap-0.5">
                <span className="text-xs font-bold text-[var(--reader-muted)]">
                  قدم {toFaNumber(task.stepPosition)} از {toFaNumber(task.totalSteps)}
                </span>
                <h2 className="text-sm font-black text-[var(--reader-text)]">
                  <BidiText>{currentStep.title}</BidiText>
                </h2>
              </div>
              <StepTasksList tasks={currentStep.tasks} currentTaskId={task.id} />
            </div>
          )
        }
      : undefined;

  const taskHeaderBlock = task && (
    <div className="flex flex-col gap-3">
      <nav
        aria-label="مسیر"
        className="flex flex-wrap items-center gap-1.5 text-xs font-semibold text-ink-soft"
      >
        <Link
          to="/projects/$projectId"
          params={{projectId: task.projectId}}
          className="transition hover:text-ink"
        >
          <BidiText>{task.projectTitle}</BidiText>
        </Link>
        <ChevronLeft className="size-3.5 shrink-0 text-ink-soft/60" />
        <span>
          قدم {toFaNumber(task.stepPosition)} از {toFaNumber(task.totalSteps)}
        </span>
        <ChevronLeft className="size-3.5 shrink-0 text-ink-soft/60" />
        <span className="text-ink">
          <BidiText>{task.stepTitle}</BidiText>
        </span>
      </nav>

      <h1 className="text-2xl font-black leading-snug tracking-tight text-ink sm:text-3xl">
        <BidiText>{task.title}</BidiText>
      </h1>

      <StepPodcastCard
        stepId={task.stepId}
        autoFocusPodcast={Boolean(podcast)}
        onPlayingChange={setIsPodcastPlaying}
        className="mt-1"
      />
    </div>
  );

  const taskFooterBlock = task && (
    <>
      {toggleError && (
        <div
          role="alert"
          className="flex items-center gap-2 rounded-2xl border border-danger/25 bg-danger-soft px-4 py-3 text-sm text-danger"
        >
          <AlertCircle className="size-4 shrink-0" />
          <span>{toggleError}</span>
        </div>
      )}

      <TaskExamplesPanel taskId={task.id} className="mt-2" />

      <StepFeedbackCard
        stepId={task.stepId}
        projectId={task.projectId}
        taskId={task.id}
        initialFeedback={task.stepFeedback}
        className="mt-2"
      />

      <StepCommentsSection stepId={task.stepId} projectId={task.projectId} />

      {showReflectionPrompt && (
        <TaskReflectionPrompt
          key={task.id}
          projectId={task.projectId}
          nextTaskId={task.nextTaskId}
          onDismiss={() => setReflectionPromptTaskId(null)}
        />
      )}

      <footer className="mt-4 flex flex-wrap items-center justify-between gap-4 border-t border-line pt-6">
        <div className="flex items-center gap-2">
          {task.prevTaskId && (
            <Link
              to="/tasks/$taskId"
              params={{taskId: task.prevTaskId}}
              className="inline-flex h-11 items-center gap-1.5 rounded-full border border-line bg-surface px-4 text-sm font-bold text-ink transition hover:border-ink/40"
            >
              <ChevronRight className="size-4" />
              قبلی
            </Link>
          )}
          {task.nextTaskId && (
            <Link
              to="/tasks/$taskId"
              params={{taskId: task.nextTaskId}}
              className="inline-flex h-11 items-center gap-1.5 rounded-full border border-line bg-surface px-4 text-sm font-bold text-ink transition hover:border-ink/40"
            >
              بعدی
              <ChevronLeft className="size-4" />
            </Link>
          )}
        </div>

        {isDone ? (
          <div className="flex flex-wrap items-center gap-2">
            <span className="inline-flex h-11 items-center gap-2 rounded-full bg-success-soft px-5 text-sm font-bold text-success">
              <CheckCircle2 className="size-4" />
              انجام شده
            </span>
            <Button
              type="button"
              variant="ghost"
              size="sm"
              isDisabled={isToggling}
              onPress={() => void handleUndoDone()}
            >
              <Undo2 className="size-4" />
              برگرداندن
            </Button>
          </div>
        ) : (
          <Button
            type="button"
            variant="primary"
            size="md"
            isDisabled={isToggling}
            onPress={() => void handleMarkDone()}
          >
            {isToggling ? <Loader2 className="size-4 animate-spin" /> : <Check className="size-4" />}
            انجام شد
          </Button>
        )}
      </footer>
    </>
  );

  return (
    <div className={cn('min-h-dvh bg-paper', hasReadingSurface && 'pb-20 lg:pb-0')}>
      <AppBar
        containerClassName="max-w-[1500px] lg:px-10"
        back={<HeaderBackLink to="/" label="بازگشت به امروز" />}
        title={
          task ? (
            <HeaderBreadcrumb
              parent={task.projectTitle}
              parentLink={{to: '/projects/$projectId', params: {projectId: task.projectId}}}
              current={task.title}
              isCurrentBidi
            />
          ) : undefined
        }
        actions={
          task && kindMeta ? (
            <div className="hidden items-center gap-2 md:flex">
              <Badge variant={kindMeta.tone}>
                <TaskKindIcon kind={task.kind} className="size-3.5" />
                {kindMeta.label}
              </Badge>
              <span className="inline-flex items-center gap-1 text-xs font-semibold text-ink-soft">
                <Clock className="size-3.5" />
                {toFaNumber(task.minutes)} دقیقه
              </span>
            </div>
          ) : undefined
        }
      />

      <div className="mx-auto w-full max-w-[1500px] px-4 py-8 sm:px-6 sm:py-10 lg:px-10">
        {taskQuery.isPending && (
          <div className="mx-auto flex max-w-[70ch] flex-col gap-5">
            <div className="h-4 w-56 animate-pulse rounded-full bg-line/60" />
            <div className="h-10 w-3/4 animate-pulse rounded-2xl bg-line/60" />
            <Card className="h-64 animate-pulse bg-surface/70" />
          </div>
        )}

        {!taskQuery.isPending && (taskQuery.error || !task) && (
          <Card className="mx-auto flex max-w-xl flex-col items-start gap-4 p-6">
            <div className="flex items-center gap-2 text-danger">
              <AlertCircle className="size-5 shrink-0" />
              <h1 className="font-bold">
                {taskQuery.error?.status === 404 ? 'این کار پیدا نشد' : 'دریافت اطلاعات کار انجام نشد'}
              </h1>
            </div>
            {taskQuery.error && <p className="text-sm text-ink-soft">{taskQuery.error.message}</p>}
            <div className="flex flex-wrap gap-2">
              {taskQuery.error?.status !== 404 && (
                <Button type="button" variant="outline" size="sm" onPress={() => void taskQuery.refetch()}>
                  <RefreshCw className="size-3.5" />
                  تلاش دوباره
                </Button>
              )}
              <Link
                to="/"
                className="inline-flex h-9 items-center justify-center rounded-full bg-ink px-4 text-sm font-bold text-paper"
              >
                بازگشت به امروز
              </Link>
            </div>
          </Card>
        )}

        {!taskQuery.isPending && task && isInlineRead && activeReadDocId && (
          <DocumentReader
            projectId={task.projectId}
            documentId={activeReadDocId}
            initialAnnotationId={annotationId}
            embedded
            defaultTab={annotationId ? 'notes' : stepTasksPrimaryTab ? 'primary' : 'notes'}
            primaryTab={stepTasksPrimaryTab}
            mobileQuickCompleteTask={task}
            aboveHeader={
              <div className="flex flex-col gap-6">
                {taskHeaderBlock}
                {task.focus && <ReadTaskFocusCard focus={task.focus} />}
                {readDocumentIds.length > 1 && (
                  <div
                    className="flex flex-wrap items-center gap-2"
                    role="tablist"
                    aria-label="سندهای این کار"
                  >
                    {readDocumentIds.map((docId, idx) => {
                      const active = docId === activeReadDocId;
                      return (
                        <button
                          key={docId}
                          type="button"
                          role="tab"
                          aria-selected={active}
                          onClick={() => setSelectedDocId(docId)}
                          className={cn(
                            'inline-flex h-8.5 cursor-pointer items-center rounded-full border px-3.5 text-xs font-bold transition outline-none focus-visible:ring-2 focus-visible:ring-accent/40',
                            active
                              ? 'border-accent bg-accent-soft text-accent'
                              : 'border-line bg-surface text-ink-soft hover:text-ink'
                          )}
                        >
                          سند {toFaNumber(idx + 1)}
                        </button>
                      );
                    })}
                  </div>
                )}
              </div>
            }
            footer={taskFooterBlock}
          />
        )}

        {!taskQuery.isPending && task && isReadyLesson && task.lessonContent && (
          <ReadingSurface
            key={task.id}
            target={lessonTarget}
            projectId={task.projectId}
            content={task.lessonContent}
            contentKey={`lesson:${task.id}`}
            initialAnnotationId={annotationId}
            defaultTab={annotationId ? 'notes' : stepTasksPrimaryTab ? 'primary' : 'notes'}
            primaryTab={stepTasksPrimaryTab}
            mobileQuickCompleteTask={task}
            header={
              <div className="mb-8 flex flex-col gap-6">
                {taskHeaderBlock}
                {task.focus && (
                  <div className="rounded-2xl border border-line bg-surface/80 px-5 py-4">
                    <span className="mb-1.5 block text-xs font-bold text-accent">چکیده‌ی این درس</span>
                    <div className="text-sm [&>*:first-child]:mt-0 [&>*:last-child]:mb-0 [&_p]:my-2 [&_p]:text-sm">
                      <MarkdownContent content={task.focus} />
                    </div>
                  </div>
                )}
              </div>
            }
            footer={taskFooterBlock}
          />
        )}

        {!taskQuery.isPending && task && !hasReadingSurface && isFullWidthCodeExercise && taskExercise && (
          <main className="flex w-full min-w-0 flex-col gap-8">
            {taskHeaderBlock}

            <CodeExerciseTaskBody
              key={task.id}
              task={task}
              exercise={taskExercise}
              onGenerate={() => generateTaskExercise.mutate({taskId: task.id})}
              isGenerating={generateTaskExercise.isPending}
              generateError={generateTaskExercise.error}
              isGroupPending={isExerciseGroupPending}
            />

            {taskFooterBlock}
          </main>
        )}

        {!taskQuery.isPending && task && !hasReadingSurface && !isFullWidthCodeExercise && (
          <div className="grid items-start gap-10 lg:grid-cols-[minmax(0,1fr)_22rem] xl:grid-cols-[minmax(0,1fr)_24rem] xl:gap-12">
            <main className="flex w-full min-w-0 flex-col gap-8">
              {taskHeaderBlock}

              {task.kind === 'read' && <ReadTaskMissingDocBody task={task} />}
              {task.kind === 'lesson' && (
                <LessonTaskBody
                  key={task.id}
                  task={task}
                  isPollingPaused={lessonPoll.isTimedOut}
                  isChecking={taskQuery.isFetching}
                  onManualCheck={() => lessonPoll.checkNow(() => taskQuery.refetch())}
                />
              )}
              {task.kind === 'exercise' &&
                (showCodeExerciseState && taskExercise ? (
                  <CodeExerciseTaskBody
                    key={task.id}
                    task={task}
                    exercise={taskExercise}
                    onGenerate={() => generateTaskExercise.mutate({taskId: task.id})}
                    isGenerating={generateTaskExercise.isPending}
                    generateError={generateTaskExercise.error}
                    isGroupPending={isExerciseGroupPending}
                  />
                ) : taskExerciseQuery.isPending ? (
                  <Card className="h-64 animate-pulse bg-surface/70" />
                ) : (
                  <ExerciseTaskBody key={task.id} task={task} />
                ))}
              {task.kind === 'recap' && <RecapTaskBody key={task.id} task={task} />}

              {taskFooterBlock}
            </main>

            {currentStep && currentStep.tasks.length > 0 && (
              <aside className="sticky top-20 hidden flex-col gap-3 rounded-card border border-line bg-surface p-5 lg:flex">
                <div className="flex flex-col gap-0.5">
                  <span className="text-xs font-bold text-ink-soft">
                    قدم {toFaNumber(task.stepPosition)} از {toFaNumber(task.totalSteps)}
                  </span>
                  <h2 className="text-sm font-black text-ink">
                    <BidiText>{currentStep.title}</BidiText>
                  </h2>
                </div>
                <StepTasksList tasks={currentStep.tasks} currentTaskId={task.id} />
              </aside>
            )}
          </div>
        )}
      </div>
    </div>
  );
}
