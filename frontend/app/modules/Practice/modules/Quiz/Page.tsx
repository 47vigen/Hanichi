import {useQueryClient} from '@tanstack/react-query';
import {createFileRoute, Link} from '@tanstack/react-router';
import {AlertCircle, ArrowLeft, ClipboardCheck, Layers, RefreshCw, Sparkles} from 'lucide-react';
import {useCallback, useMemo, useState} from 'react';

import {
  getGetReviewQueueQueryKey,
  getGetTodayQuizQueryKey,
  getListCardsQueryKey,
  useGetTodayQuiz,
  useStartTodayQuiz
} from '@API/Proxy/endpoints/practice/practice';
import {useGetProject} from '@API/Proxy/endpoints/projects/projects';
import {getGetTodayQueryKey} from '@API/Proxy/endpoints/today/today';
import type {Quiz, QuizItem} from '@API/Proxy/types';
import {AiErrorBanner} from '@Practice/components/AiErrorBanner';
import {QUIZ_COPY} from '@Practice/constants';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {AppBar, HeaderBackLink, HeaderBreadcrumb} from '@components/widget/AppBar';
import {useStudyActivity} from '@libs/Activity';
import {getUserTimeZone} from '@utils/date';
import {toFaNumber} from '@utils/number';
import {usePollingGuard} from '@utils/usePollingTimeout';

import {QuizItemView} from './components/QuizItemView';
import {QuizWaitingView} from './components/QuizWaitingView';

export const Route = createFileRoute('/_protected/_focus/projects/$projectId/quiz')({
  component: QuizPage
});

function formatQuizScore(quiz: Quiz): {earned: string; total: string; percent: number} {
  const total = quiz.items.length;
  const rawScore = quiz.score ?? 0;
  const percent = Math.round(rawScore * 100);
  if (total === 0) return {earned: toFaNumber(0), total: toFaNumber(0), percent};

  const exactEarned = rawScore * total;
  const rounded = Math.round(exactEarned * 10) / 10;
  const earned = Number.isInteger(rounded) ? toFaNumber(rounded) : toFaNumber(rounded);
  return {earned, total: toFaNumber(total), percent};
}

function QuizPage() {
  const {projectId} = Route.useParams();
  const queryClient = useQueryClient();
  const tz = useMemo(() => getUserTimeZone(), []);

  useStudyActivity({kind: 'quiz', projectId});

  const projectQuery = useGetProject(projectId);
  const projectTitle = projectQuery.data?.status === 200 ? projectQuery.data.data.title : undefined;

  const quizPoll = usePollingGuard();

  const quizQuery = useGetTodayQuiz(
    projectId,
    {tz},
    {
      query: {
        refetchInterval: (query) => {
          const res = query.state.data;
          if (res?.status !== 200) return false;
          const data = res.data;
          if (data.status === 'pending') return quizPoll.poll('pending', 3000);
          if (data.status === 'ready' && data.items.some((item) => item.gradingStatus === 'pending')) {
            return quizPoll.poll('grading', 2500);
          }
          return quizPoll.poll(false, 2500);
        }
      }
    }
  );

  const quiz = quizQuery.data?.status === 200 ? quizQuery.data.data : undefined;

  const sortedItems = useMemo(
    () => (quiz ? [...quiz.items].sort((a, b) => a.position - b.position) : []),
    [quiz]
  );

  const [currentItemId, setCurrentItemId] = useState<string | null>(null);

  const activeItemId = useMemo(() => {
    if (currentItemId && sortedItems.some((item) => item.id === currentItemId)) {
      return currentItemId;
    }
    const nextUnfinished = sortedItems.find(
      (item) => item.gradingStatus === 'unanswered' || item.gradingStatus === 'pending'
    );
    return (nextUnfinished ?? sortedItems[0])?.id ?? null;
  }, [currentItemId, sortedItems]);

  const setQuizCache = useCallback(
    (nextQuiz: Quiz, headers: Headers) => {
      queryClient.setQueryData(getGetTodayQuizQueryKey(projectId, {tz}), {
        status: 200 as const,
        data: nextQuiz,
        headers
      });
    },
    [projectId, queryClient, tz]
  );

  const startMutation = useStartTodayQuiz({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 202) {
          setCurrentItemId(null);
          setQuizCache(res.data, res.headers);
          void queryClient.invalidateQueries({queryKey: getGetTodayQueryKey()});
        }
      }
    }
  });

  const handleStart = () => {
    startMutation.mutate({projectId, params: {tz}});
  };

  const handleItemAnswered = useCallback(
    (updatedItem: QuizItem) => {
      queryClient.setQueryData(getGetTodayQuizQueryKey(projectId, {tz}), (prev) => {
        if (!prev || prev.status !== 200) return prev;
        return {
          ...prev,
          data: {
            ...prev.data,
            items: prev.data.items.map((it) => (it.id === updatedItem.id ? updatedItem : it))
          }
        };
      });

      if (updatedItem.gradingStatus === 'graded') {
        void queryClient.invalidateQueries({queryKey: getGetTodayQueryKey()});
        void queryClient.invalidateQueries({queryKey: getListCardsQueryKey(projectId)});
        void queryClient.invalidateQueries({queryKey: getGetReviewQueueQueryKey()});
      }
    },
    [projectId, queryClient, tz]
  );

  const currentIndex = useMemo(() => {
    if (!activeItemId) return 0;
    const idx = sortedItems.findIndex((item) => item.id === activeItemId);
    return idx >= 0 ? idx : 0;
  }, [activeItemId, sortedItems]);

  const currentItem = sortedItems[currentIndex] ?? null;

  const handleNextItem = useCallback(() => {
    const nextItem = sortedItems[currentIndex + 1];
    if (nextItem) {
      setCurrentItemId(nextItem.id);
      return;
    }
    // Last item finished — refetch to pull the completed status, score, and summary.
    void quizQuery.refetch();
    void queryClient.invalidateQueries({queryKey: getGetTodayQueryKey()});
  }, [currentIndex, queryClient, quizQuery, sortedItems]);

  const scoreInfo = useMemo(() => (quiz ? formatQuizScore(quiz) : null), [quiz]);

  return (
    <div className="flex min-h-dvh flex-col bg-paper">
      <AppBar
        containerClassName="max-w-6xl lg:px-10"
        back={
          <HeaderBackLink to="/projects/$projectId" params={{projectId}} label={QUIZ_COPY.backToProject} />
        }
        title={
          <HeaderBreadcrumb
            parent={projectTitle}
            parentLink={{to: '/projects/$projectId', params: {projectId}}}
            current={QUIZ_COPY.pageTitle}
          />
        }
      />

      <main className="mx-auto flex w-full max-w-6xl flex-1 flex-col justify-center px-4 py-8 sm:px-6 sm:py-10 lg:px-10">
        {quizQuery.isPending && (
          <div className="mx-auto flex w-full max-w-xl flex-col gap-5">
            <div className="h-8 w-40 animate-pulse rounded-2xl bg-line/60" />
            <Card className="h-60 animate-pulse bg-surface/70" />
          </div>
        )}

        {!quizQuery.isPending && (quizQuery.error || !quiz) && (
          <Card className="mx-auto flex w-full max-w-xl flex-col items-start gap-4 p-6">
            <div className="flex items-center gap-2 text-danger">
              <AlertCircle className="size-5 shrink-0" />
              <h1 className="font-bold">{QUIZ_COPY.loadErrorTitle}</h1>
            </div>
            {quizQuery.error && <p className="text-sm text-ink-soft">{quizQuery.error.message}</p>}
            <Button type="button" variant="outline" size="sm" onPress={() => void quizQuery.refetch()}>
              <RefreshCw className="size-3.5" />
              {QUIZ_COPY.failedRetry}
            </Button>
          </Card>
        )}

        {!quizQuery.isPending && quiz?.status === 'none' && (
          <Card className="mx-auto flex w-full max-w-xl flex-col items-start gap-6 p-7 sm:p-10">
            <span className="grid size-13 place-items-center rounded-2xl bg-accent-soft text-accent">
              <ClipboardCheck className="size-6" />
            </span>

            <div className="flex flex-col gap-2">
              <h1 className="text-2xl font-black tracking-tight text-ink sm:text-3xl">
                {QUIZ_COPY.introTitle}
              </h1>
              <p className="text-base leading-relaxed text-ink-soft">{QUIZ_COPY.introDescription}</p>
            </div>

            {startMutation.error && <AiErrorBanner error={startMutation.error} className="w-full" />}

            <Button
              type="button"
              variant="primary"
              size="lg"
              isDisabled={startMutation.isPending}
              onPress={handleStart}
            >
              {startMutation.isPending ? QUIZ_COPY.introStarting : QUIZ_COPY.introCta}
              <ArrowLeft className="size-4.5" />
            </Button>
          </Card>
        )}

        {!quizQuery.isPending && quiz?.status === 'pending' && (
          <QuizWaitingView
            isPollingPaused={quizPoll.isTimedOut}
            isChecking={quizQuery.isFetching}
            onManualCheck={() => quizPoll.checkNow(() => quizQuery.refetch())}
          />
        )}

        {!quizQuery.isPending && quiz?.status === 'failed' && (
          <Card className="mx-auto flex w-full max-w-xl flex-col items-start gap-5 p-7 sm:p-9">
            <div className="flex items-center gap-3">
              <span className="grid size-11 shrink-0 place-items-center rounded-2xl bg-danger-soft text-danger">
                <AlertCircle className="size-5" />
              </span>
              <h1 className="text-xl font-black tracking-tight text-ink">{QUIZ_COPY.failedTitle}</h1>
            </div>

            <p className="text-sm leading-relaxed text-ink-soft">
              {quiz.error?.trim() ? <BidiText>{quiz.error.trim()}</BidiText> : QUIZ_COPY.failedFallback}
            </p>

            {startMutation.error && <AiErrorBanner error={startMutation.error} className="w-full" />}

            <Button
              type="button"
              variant="primary"
              size="md"
              isDisabled={startMutation.isPending}
              onPress={handleStart}
            >
              <RefreshCw className="size-4" />
              {startMutation.isPending ? QUIZ_COPY.introStarting : QUIZ_COPY.failedRetry}
            </Button>
          </Card>
        )}

        {!quizQuery.isPending && quiz?.status === 'ready' && currentItem && (
          <QuizItemView
            key={currentItem.id}
            item={currentItem}
            index={currentIndex}
            total={sortedItems.length}
            isLast={currentIndex === sortedItems.length - 1}
            onAnswered={handleItemAnswered}
            onNext={handleNextItem}
          />
        )}

        {!quizQuery.isPending && quiz?.status === 'completed' && scoreInfo && (
          <Card className="mx-auto flex w-full max-w-xl flex-col items-center gap-6 px-6 py-10 text-center sm:px-10">
            <span className="grid size-15 place-items-center rounded-full bg-success-soft text-success">
              <Sparkles className="size-7" />
            </span>

            <div className="flex flex-col items-center gap-2">
              <p className="text-sm font-bold text-ink-soft">{QUIZ_COPY.completedTitle}</p>
              <h1 className="text-4xl font-black tracking-tight text-ink sm:text-5xl">
                {scoreInfo.earned} {QUIZ_COPY.of} {scoreInfo.total}
              </h1>
              <span className="text-sm font-semibold text-ink-soft">{toFaNumber(scoreInfo.percent)}٪</span>
            </div>

            {quiz.summary?.trim() && (
              <p className="max-w-md text-base leading-relaxed text-ink">
                <BidiText>{quiz.summary.trim()}</BidiText>
              </p>
            )}

            <p className="max-w-md rounded-2xl border border-line bg-paper/70 px-4 py-3 text-xs leading-relaxed text-ink-soft">
              {QUIZ_COPY.completedCardsNote}
            </p>

            <div className="flex flex-wrap items-center justify-center gap-3 pt-1">
              <Link
                to="/review"
                search={{projectId}}
                className="inline-flex h-12 items-center justify-center gap-2 rounded-full bg-ink px-6 text-sm font-bold text-paper transition hover:bg-ink/90"
              >
                <Layers className="size-4" />
                {QUIZ_COPY.completedReviewCta}
              </Link>
              <Link
                to="/"
                className="inline-flex h-12 items-center justify-center rounded-full border border-line bg-surface px-6 text-sm font-bold text-ink transition hover:border-ink/40"
              >
                {QUIZ_COPY.completedTodayCta}
              </Link>
            </div>
          </Card>
        )}
      </main>
    </div>
  );
}
