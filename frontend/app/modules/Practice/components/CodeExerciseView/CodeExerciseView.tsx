import {useQueryClient} from '@tanstack/react-query';
import {
  AlertCircle,
  CheckCircle2,
  Circle,
  Clock,
  Code2,
  Eye,
  Lightbulb,
  Loader2,
  Play,
  RefreshCw,
  RotateCcw,
  Send,
  Sparkles,
  XCircle
} from 'lucide-react';
import {useCallback, useEffect, useMemo, useRef, useState} from 'react';
import {cn} from 'tailwind-variants';

import {
  getGetExerciseQueryKey,
  getGetSubmissionQueryKey,
  getGetTaskExerciseQueryKey,
  getListExercisesQueryKey,
  getListSubmissionsQueryKey,
  useGetSubmission,
  useListSubmissions,
  useRevealSolution,
  useSubmitCode
} from '@API/Proxy/endpoints/practice/practice';
import type {CodeExercise, CodeLanguage, CodeRunResult, CodeSubmission} from '@API/Proxy/types';
import {WaitingPanel} from '@Plan/components/WaitingPanel';
import {AiErrorBanner} from '@Practice/components/AiErrorBanner';
import {CodeEditor} from '@Practice/components/CodeEditor';
import {CODE_EXERCISE_COPY, CODE_LANGUAGE_META, REVIEW_COPY} from '@Practice/constants';
import {runCode, type RunnerPhase} from '@Practice/runner';
import {MarkdownContent} from '@Reader/components/MarkdownContent';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Dialog} from '@components/ui/Dialog';
import {ApiError} from '@libs/Http';
import {toFaNumber} from '@utils/number';

const GROUP_CONTENT_PENDING_MESSAGE =
  'سازندهٔ گروه هنوز این بخش را نساخته است؛ به‌محض ساخته شدن، برای تو هم نمایش داده می‌شود.';

import {CodeOutputPanel} from './CodeOutputPanel';
import {clearCodeDraft, loadCodeDraft, saveCodeDraft} from './draft';
import {SubmissionReviewPanel} from './SubmissionReviewPanel';

export type CodeExerciseViewProps = {
  exercise: CodeExercise;
  /** Called when the learner clicks generate/retry on `none` or `failed` status. */
  onGenerate?: () => void;
  isGenerating?: boolean;
  generateError?: ApiError | null;
  /** True when the exercise belongs to a linked group task whose creator hasn't generated it yet. */
  isGroupPending?: boolean;
  /** Show the exercise title inside the prompt column (useful in standalone view). */
  showTitle?: boolean;
  /** Optional className on the outer wrapper. */
  className?: string;
};

function getInitialCode(exercise: CodeExercise): string {
  const saved = loadCodeDraft(exercise.id);
  if (saved !== null) return saved;
  if (exercise.latestSubmission?.code) return exercise.latestSubmission.code;
  return exercise.starterCode ?? '';
}

/**
 * Shared full-width split workspace for code exercises (both inline on Task page
 * and standalone on `/exercises/$exerciseId`).
 */
export const CodeExerciseView = ({
  exercise,
  onGenerate,
  isGenerating = false,
  generateError = null,
  isGroupPending = false,
  showTitle = false,
  className
}: CodeExerciseViewProps) => {
  if (exercise.status === 'not_applicable') {
    return null;
  }

  const groupContentPending =
    isGroupPending ||
    (generateError instanceof ApiError &&
      generateError.status === 409 &&
      generateError.code === 'group_content_pending');

  if ((exercise.status === 'none' || exercise.status === 'failed') && groupContentPending) {
    return (
      <div className={cn('flex flex-col gap-4', className)}>
        <Card className="motion-fade flex items-start gap-3 border-line bg-surface p-6">
          <span className="grid size-10 shrink-0 place-items-center rounded-2xl bg-paper text-ink-soft">
            <Clock className="size-5" aria-hidden="true" />
          </span>
          <div className="flex flex-col gap-1">
            <p className="text-sm font-bold text-ink">در انتظار آماده‌سازی توسط سازندهٔ گروه</p>
            <p className="text-sm leading-relaxed text-ink-soft">{GROUP_CONTENT_PENDING_MESSAGE}</p>
          </div>
        </Card>
      </div>
    );
  }

  if (exercise.status === 'none') {
    return (
      <div className={cn('flex flex-col gap-4', className)}>
        {generateError && <AiErrorBanner error={generateError} />}
        <Card className="flex flex-col items-start gap-4 p-6 sm:p-8">
          <div className="flex items-center gap-2.5 text-ink">
            <Code2 className="size-5 text-accent" />
            <h2 className="text-lg font-black">{CODE_EXERCISE_COPY.noneTitle}</h2>
          </div>
          <p className="max-w-prose text-sm leading-relaxed text-ink-soft">
            {CODE_EXERCISE_COPY.noneDescription}
          </p>
          {onGenerate && (
            <Button type="button" variant="primary" size="sm" isDisabled={isGenerating} onPress={onGenerate}>
              {isGenerating ? <Loader2 className="size-4 animate-spin" /> : <Sparkles className="size-4" />}
              {CODE_EXERCISE_COPY.generateExercise}
            </Button>
          )}
        </Card>
      </div>
    );
  }

  if (exercise.status === 'pending') {
    return (
      <div className={cn('flex flex-col gap-4', className)}>
        {generateError && <AiErrorBanner error={generateError} />}
        <WaitingPanel
          title={CODE_EXERCISE_COPY.waitingTitle}
          messages={[...CODE_EXERCISE_COPY.waitingMessages]}
          fallbackMessage={CODE_EXERCISE_COPY.waitingMessages[0]}
          hint={CODE_EXERCISE_COPY.waitingHint}
        />
      </div>
    );
  }

  if (exercise.status === 'failed') {
    return (
      <div className={cn('flex flex-col gap-4', className)}>
        {generateError && <AiErrorBanner error={generateError} />}
        <Card className="flex flex-col items-start gap-4 border-danger/30 p-6 sm:p-7">
          <div className="flex items-center gap-2 text-danger">
            <AlertCircle className="size-5 shrink-0" />
            <h2 className="font-bold">{CODE_EXERCISE_COPY.failedTitle}</h2>
          </div>
          <p className="text-sm leading-relaxed text-ink-soft">
            {exercise.error?.trim() ? (
              <BidiText>{exercise.error.trim()}</BidiText>
            ) : (
              CODE_EXERCISE_COPY.failedFallback
            )}
          </p>
          {onGenerate && (
            <Button type="button" variant="outline" size="sm" isDisabled={isGenerating} onPress={onGenerate}>
              <RefreshCw className={cn('size-4', isGenerating && 'animate-spin')} />
              {CODE_EXERCISE_COPY.retryGenerate}
            </Button>
          )}
        </Card>
      </div>
    );
  }

  return (
    <ReadyCodeExerciseView
      key={exercise.id}
      exercise={exercise}
      showTitle={showTitle}
      className={className}
    />
  );
};

function ReadyCodeExerciseView({
  exercise,
  showTitle,
  className
}: {
  exercise: CodeExercise;
  showTitle: boolean;
  className?: string;
}) {
  const queryClient = useQueryClient();
  const language: CodeLanguage = exercise.language ?? 'javascript';
  const langMeta = CODE_LANGUAGE_META[language];
  const tests = useMemo(() => exercise.tests ?? [], [exercise.tests]);
  const hints = useMemo(() => exercise.hints ?? [], [exercise.hints]);

  const [code, setCode] = useState<string>(() => getInitialCode(exercise));
  const [runnerPhase, setRunnerPhase] = useState<RunnerPhase>('idle');
  const [runResult, setRunResult] = useState<CodeRunResult | null>(null);
  const [lastRunCode, setLastRunCode] = useState<string | null>(null);
  const [revealedHintsCount, setRevealedHintsCount] = useState(0);
  const [resetDialogOpen, setResetDialogOpen] = useState(false);
  const [solutionDialogOpen, setSolutionDialogOpen] = useState(false);
  const [selectedSubmissionId, setSelectedSubmissionId] = useState<string | null>(
    exercise.latestSubmission?.id ?? null
  );

  const abortRef = useRef<AbortController | null>(null);

  useEffect(
    () => () => {
      abortRef.current?.abort();
    },
    []
  );

  // Autosave code draft to localStorage per exercise.
  useEffect(() => {
    const timer = window.setTimeout(() => {
      saveCodeDraft(exercise.id, code);
    }, 300);
    return () => window.clearTimeout(timer);
  }, [code, exercise.id]);

  const submissionsQuery = useListSubmissions(exercise.id);
  const submissions = useMemo(
    () => (submissionsQuery.data?.status === 200 ? submissionsQuery.data.data : []),
    [submissionsQuery.data]
  );

  const activeSubmissionId =
    selectedSubmissionId ?? exercise.latestSubmission?.id ?? submissions[0]?.id ?? null;

  const submissionQuery = useGetSubmission(activeSubmissionId ?? '', {
    query: {
      enabled: Boolean(activeSubmissionId),
      refetchInterval: (query) => {
        const res = query.state.data;
        if (res?.status !== 200) return false;
        return res.data.status === 'pending' ? 3000 : false;
      }
    }
  });

  const activeSubmission: CodeSubmission | null = useMemo(() => {
    if (submissionQuery.data?.status === 200) return submissionQuery.data.data;
    if (activeSubmissionId) {
      const fromList = submissions.find((s) => s.id === activeSubmissionId);
      if (fromList) return fromList;
      if (exercise.latestSubmission?.id === activeSubmissionId) return exercise.latestSubmission;
    }
    return exercise.latestSubmission ?? null;
  }, [activeSubmissionId, exercise.latestSubmission, submissionQuery.data, submissions]);

  // Keep submissions list & exercise cache fresh once a pending review settles.
  const settledSubmissionRef = useRef<string | null>(null);
  useEffect(() => {
    if (!activeSubmission || activeSubmission.status === 'pending') return;
    const key = `${activeSubmission.id}:${activeSubmission.status}`;
    if (settledSubmissionRef.current === key) return;
    settledSubmissionRef.current = key;
    void queryClient.invalidateQueries({queryKey: getListSubmissionsQueryKey(exercise.id)});
    void queryClient.invalidateQueries({queryKey: getListExercisesQueryKey(exercise.projectId)});
  }, [activeSubmission, exercise.id, exercise.projectId, queryClient]);

  const submitMutation = useSubmitCode();
  const revealMutation = useRevealSolution({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 200) {
          queryClient.setQueryData(getGetExerciseQueryKey(exercise.id), res);
          if (exercise.taskId) {
            queryClient.setQueryData(getGetTaskExerciseQueryKey(exercise.taskId), res);
          }
        }
      }
    }
  });

  const executeCode = useCallback(
    async (source: string): Promise<CodeRunResult> => {
      abortRef.current?.abort();
      const controller = new AbortController();
      abortRef.current = controller;

      const result = await runCode({
        code: source,
        language,
        tests,
        onPhaseChange: setRunnerPhase,
        signal: controller.signal
      });
      setRunResult(result);
      setLastRunCode(source);
      return result;
    },
    [language, tests]
  );

  const handleRun = useCallback(() => {
    if (runnerPhase !== 'idle') return;
    void executeCode(code);
  }, [code, executeCode, runnerPhase]);

  const handleSubmit = async () => {
    if (runnerPhase !== 'idle' || submitMutation.isPending) return;
    if (!code.trim()) return;

    const effectiveRun = runResult && lastRunCode === code ? runResult : await executeCode(code);

    submitMutation.mutate(
      {
        exerciseId: exercise.id,
        data: {
          code,
          language,
          run: effectiveRun
        }
      },
      {
        onSuccess: (res) => {
          if (res.status === 202) {
            setSelectedSubmissionId(res.data.id);
            queryClient.setQueryData(getGetSubmissionQueryKey(res.data.id), {
              status: 200 as const,
              data: res.data,
              headers: res.headers
            });
            void queryClient.invalidateQueries({queryKey: getListSubmissionsQueryKey(exercise.id)});
            void queryClient.invalidateQueries({
              queryKey: getListExercisesQueryKey(exercise.projectId)
            });
          }
        }
      }
    );
  };

  const handleResetToStarter = () => {
    const starter = exercise.starterCode ?? '';
    setCode(starter);
    clearCodeDraft(exercise.id);
    setRunResult(null);
    setLastRunCode(null);
    setResetDialogOpen(false);
  };

  const handleConfirmRevealSolution = () => {
    revealMutation.mutate(
      {exerciseId: exercise.id},
      {
        onSuccess: () => {
          setSolutionDialogOpen(false);
        }
      }
    );
  };

  const testResultByName = useMemo(() => {
    const map = new Map<string, {passed: boolean; message?: string}>();
    if (!runResult) return map;
    for (const r of runResult.results) {
      map.set(r.name, {passed: r.passed, message: r.message});
    }
    return map;
  }, [runResult]);

  const isRunning = runnerPhase !== 'idle';
  const isStarterModified = code !== (exercise.starterCode ?? '');
  const hasMoreHints = revealedHintsCount < hints.length;

  return (
    <div
      className={cn(
        'grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.25fr)] xl:gap-8',
        className
      )}
    >
      {/* Start side: prompt, hints, tests, reference solution */}
      <div className="flex min-w-0 flex-col gap-5">
        <Card className="flex flex-col gap-4 p-5 sm:p-7">
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant={langMeta.tone}>{langMeta.label}</Badge>
            {exercise.conceptTitle && (
              <Badge variant="neutral">
                <BidiText>{exercise.conceptTitle}</BidiText>
              </Badge>
            )}
          </div>

          {showTitle && exercise.title && (
            <h1 className="text-xl font-black leading-snug tracking-tight text-ink sm:text-2xl">
              <BidiText>{exercise.title}</BidiText>
            </h1>
          )}

          {exercise.prompt && (
            <div className="[&>*:first-child]:mt-0 [&>*:last-child]:mb-0">
              <MarkdownContent content={exercise.prompt} readerMode />
            </div>
          )}
        </Card>

        {/* Tests */}
        {tests.length > 0 && (
          <Card className="flex flex-col gap-3.5 p-5">
            <div className="flex items-center justify-between gap-2">
              <h2 className="text-sm font-bold text-ink">{CODE_EXERCISE_COPY.testsTitle}</h2>
              <span className="text-xs font-semibold text-ink-soft">
                {toFaNumber(tests.length)} {CODE_EXERCISE_COPY.testsCountPrefix}
              </span>
            </div>

            <ul className="flex flex-col gap-2">
              {tests.map((test, idx) => {
                const outcome = testResultByName.get(test.name);
                return (
                  <li
                    key={`${test.name}-${idx}`}
                    className={cn(
                      'flex flex-col gap-1 rounded-xl border px-3.5 py-2.5 text-xs transition-colors',
                      outcome?.passed === true && 'border-emerald-500/25 bg-success-soft/45',
                      outcome?.passed === false && 'border-danger/25 bg-danger-soft/45',
                      outcome === undefined && 'border-line bg-paper/60'
                    )}
                  >
                    <div className="flex items-center gap-2 font-semibold text-ink">
                      {outcome?.passed === true && <CheckCircle2 className="size-4 shrink-0 text-success" />}
                      {outcome?.passed === false && <XCircle className="size-4 shrink-0 text-danger" />}
                      {outcome === undefined && <Circle className="size-3.5 shrink-0 text-ink-soft/60" />}
                      <BidiText>{test.name}</BidiText>
                    </div>
                    {outcome?.passed === false && outcome.message && (
                      <p className="ps-6 leading-relaxed text-danger">
                        <BidiText>{outcome.message}</BidiText>
                      </p>
                    )}
                  </li>
                );
              })}
            </ul>
          </Card>
        )}

        {/* Hints */}
        {hints.length > 0 && (
          <Card className="flex flex-col gap-3.5 p-5">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="flex items-center gap-2">
                <Lightbulb className="size-4 text-accent" />
                <h2 className="text-sm font-bold text-ink">{CODE_EXERCISE_COPY.hintsTitle}</h2>
              </div>

              {hasMoreHints && (
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  onPress={() => setRevealedHintsCount((prev) => Math.min(hints.length, prev + 1))}
                  className="h-8 px-3 text-xs"
                >
                  <Lightbulb className="size-3.5 text-accent" />
                  {revealedHintsCount === 0
                    ? CODE_EXERCISE_COPY.hintAction
                    : CODE_EXERCISE_COPY.nextHintAction}
                  <span className="text-ink-soft">({toFaNumber(hints.length - revealedHintsCount)})</span>
                </Button>
              )}
            </div>

            {revealedHintsCount > 0 && (
              <ol className="flex flex-col gap-2.5">
                {hints.slice(0, revealedHintsCount).map((hint, idx) => (
                  <li
                    key={idx}
                    className="rounded-xl border border-line bg-paper/70 px-4 py-3 text-sm [&>*:first-child]:mt-0 [&>*:last-child]:mb-0"
                  >
                    <span className="mb-1 block text-xs font-bold text-accent">
                      {CODE_EXERCISE_COPY.hintAction} {toFaNumber(idx + 1)}
                    </span>
                    <MarkdownContent content={hint} />
                  </li>
                ))}
              </ol>
            )}
          </Card>
        )}

        {/* Reference solution */}
        <Card className="flex flex-col gap-3.5 p-5">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex items-center gap-2">
              <Eye className="size-4 text-ink-soft" />
              <h2 className="text-sm font-bold text-ink">{CODE_EXERCISE_COPY.solutionTitle}</h2>
            </div>

            {!(exercise.solutionRevealed && exercise.solution) && (
              <Button
                type="button"
                variant="ghost"
                size="sm"
                isDisabled={revealMutation.isPending}
                onPress={() => setSolutionDialogOpen(true)}
                className="h-8 px-3 text-xs"
              >
                <Eye className="size-3.5" />
                {CODE_EXERCISE_COPY.revealSolution}
              </Button>
            )}
          </div>

          {exercise.solutionRevealed && exercise.solution && (
            <CodeEditor
              value={exercise.solution}
              language={language}
              readOnly
              minHeight="160px"
              maxHeight="360px"
              ariaLabel={CODE_EXERCISE_COPY.solutionTitle}
            />
          )}
        </Card>
      </div>

      {/* End side: editor, actions, output, AI review & history */}
      <div className="flex min-w-0 flex-col gap-4">
        <div className="flex flex-col gap-3 rounded-card border border-line bg-surface p-4 sm:p-5">
          {/* Toolbar */}
          <div className="flex flex-wrap items-center justify-between gap-2.5">
            <div className="flex items-center gap-2">
              <Badge variant={langMeta.tone}>{langMeta.shortLabel}</Badge>
              <span className="text-xs text-ink-soft">{CODE_EXERCISE_COPY.draftSavedHint}</span>
            </div>

            <div className="flex flex-wrap items-center gap-2">
              {isStarterModified && (
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  isDisabled={isRunning || submitMutation.isPending}
                  onPress={() => setResetDialogOpen(true)}
                  className="h-9 px-3 text-xs"
                >
                  <RotateCcw className="size-3.5" />
                  {CODE_EXERCISE_COPY.resetStarter}
                </Button>
              )}

              <Button
                type="button"
                variant="outline"
                size="sm"
                isDisabled={isRunning}
                onPress={handleRun}
                className="h-9 border px-4 text-xs"
              >
                {isRunning ? <Loader2 className="size-3.5 animate-spin" /> : <Play className="size-3.5" />}
                <span>
                  {runnerPhase === 'preparing_python'
                    ? CODE_EXERCISE_COPY.preparingPython
                    : runnerPhase === 'running'
                      ? CODE_EXERCISE_COPY.runningAction
                      : CODE_EXERCISE_COPY.runAction}
                </span>
              </Button>

              <Button
                type="button"
                variant="primary"
                size="sm"
                isDisabled={isRunning || submitMutation.isPending || !code.trim()}
                onPress={() => void handleSubmit()}
                className="h-9 px-4 text-xs"
              >
                {submitMutation.isPending ? (
                  <Loader2 className="size-3.5 animate-spin" />
                ) : (
                  <Send className="size-3.5" />
                )}
                {submitMutation.isPending
                  ? CODE_EXERCISE_COPY.submittingAction
                  : CODE_EXERCISE_COPY.submitAction}
              </Button>
            </div>
          </div>

          <CodeEditor
            value={code}
            language={language}
            onChange={setCode}
            onRun={handleRun}
            minHeight="340px"
            maxHeight="540px"
          />

          <div className="flex items-center justify-end">
            <span className="text-[11px] text-ink-soft/80">
              {CODE_EXERCISE_COPY.runAction}:{' '}
              <bdi dir="ltr" className="font-mono">
                {CODE_EXERCISE_COPY.runShortcutHint}
              </bdi>
            </span>
          </div>
        </div>

        {submitMutation.error && <AiErrorBanner error={submitMutation.error} />}

        <CodeOutputPanel phase={runnerPhase} runResult={runResult} />

        <SubmissionReviewPanel
          activeSubmission={activeSubmission}
          submissions={submissions}
          onSelectSubmission={(sub) => setSelectedSubmissionId(sub.id)}
          onLoadCode={(nextCode) => setCode(nextCode)}
        />
      </div>

      {/* Confirm reset to starter */}
      <Dialog
        isOpen={resetDialogOpen}
        onOpenChange={setResetDialogOpen}
        title={CODE_EXERCISE_COPY.resetConfirmTitle}
        description={CODE_EXERCISE_COPY.resetConfirmDescription}
      >
        <div className="flex justify-end gap-2">
          <Button type="button" variant="ghost" size="sm" onPress={() => setResetDialogOpen(false)}>
            {REVIEW_COPY.cancel}
          </Button>
          <Button type="button" variant="accent" size="sm" onPress={handleResetToStarter}>
            {CODE_EXERCISE_COPY.resetConfirmAction}
          </Button>
        </div>
      </Dialog>

      {/* Confirm reveal solution */}
      <Dialog
        isOpen={solutionDialogOpen}
        onOpenChange={setSolutionDialogOpen}
        title={CODE_EXERCISE_COPY.solutionConfirmTitle}
        description={CODE_EXERCISE_COPY.solutionConfirmDescription}
      >
        <div className="flex justify-end gap-2">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            isDisabled={revealMutation.isPending}
            onPress={() => setSolutionDialogOpen(false)}
          >
            {REVIEW_COPY.cancel}
          </Button>
          <Button
            type="button"
            variant="accent"
            size="sm"
            isDisabled={revealMutation.isPending}
            onPress={handleConfirmRevealSolution}
          >
            {revealMutation.isPending && <Loader2 className="size-3.5 animate-spin" />}
            {CODE_EXERCISE_COPY.solutionConfirmAction}
          </Button>
        </div>
      </Dialog>
    </div>
  );
}
