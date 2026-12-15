import {createFileRoute, Link} from '@tanstack/react-router';
import {AlertCircle, RefreshCw} from 'lucide-react';

import {useGetExercise} from '@API/Proxy/endpoints/practice/practice';
import {CodeExerciseView} from '@Practice/components/CodeExerciseView';
import {CODE_EXERCISE_COPY, CODE_LANGUAGE_META, REVIEW_COPY} from '@Practice/constants';

import {Badge} from '@components/ui/Badge';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {AppBar, HeaderBackLink, HeaderBreadcrumb} from '@components/widget/AppBar';
import {useStudyActivity} from '@libs/Activity';
import {usePollingGuard} from '@utils/usePollingTimeout';

export const Route = createFileRoute('/_protected/_focus/exercises/$exerciseId')({
  component: ExercisePage
});

function ExercisePage() {
  const {exerciseId} = Route.useParams();

  const exercisePoll = usePollingGuard();

  const exerciseQuery = useGetExercise(exerciseId, {
    query: {
      refetchInterval: (query) => {
        const res = query.state.data;
        if (res?.status !== 200) return false;
        return exercisePoll.poll(res.data.status === 'pending' ? 'pending' : false, 3000);
      }
    }
  });

  const exercise = exerciseQuery.data?.status === 200 ? exerciseQuery.data.data : undefined;
  const langMeta = exercise?.language ? CODE_LANGUAGE_META[exercise.language] : null;

  useStudyActivity({
    kind: 'code',
    projectId: exercise?.projectId,
    taskId: exercise?.taskId,
    enabled: Boolean(exercise)
  });

  return (
    <div className="min-h-dvh bg-paper">
      <AppBar
        containerClassName="max-w-[1500px] lg:px-10"
        back={
          exercise ? (
            <HeaderBackLink
              to="/projects/$projectId/exercises"
              params={{projectId: exercise.projectId}}
              label={CODE_EXERCISE_COPY.backToExercises}
            />
          ) : (
            <HeaderBackLink to="/" label={REVIEW_COPY.backToToday} />
          )
        }
        title={
          exercise?.title ? (
            <HeaderBreadcrumb
              parent={CODE_EXERCISE_COPY.pageTitle}
              parentLink={{to: '/projects/$projectId/exercises', params: {projectId: exercise.projectId}}}
              current={exercise.title}
              isCurrentBidi
            />
          ) : (
            CODE_EXERCISE_COPY.pageTitle
          )
        }
        actions={langMeta ? <Badge variant={langMeta.tone}>{langMeta.label}</Badge> : undefined}
      />

      <main className="mx-auto w-full max-w-[1500px] px-4 py-6 sm:px-6 sm:py-8 lg:px-10">
        {exerciseQuery.isPending && (
          <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.25fr)]">
            <Card className="h-96 animate-pulse bg-surface/70" />
            <Card className="h-[28rem] animate-pulse bg-surface/70" />
          </div>
        )}

        {!exerciseQuery.isPending && (exerciseQuery.error || !exercise) && (
          <Card className="mx-auto flex max-w-xl flex-col items-start gap-4 p-6">
            <div className="flex items-center gap-2 text-danger">
              <AlertCircle className="size-5 shrink-0" />
              <h1 className="font-bold">
                {exerciseQuery.error?.status === 404
                  ? CODE_EXERCISE_COPY.notFoundTitle
                  : CODE_EXERCISE_COPY.loadErrorTitle}
              </h1>
            </div>
            {exerciseQuery.error && <p className="text-sm text-ink-soft">{exerciseQuery.error.message}</p>}
            <div className="flex flex-wrap gap-2">
              {exerciseQuery.error?.status !== 404 && (
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onPress={() => void exerciseQuery.refetch()}
                >
                  <RefreshCw className="size-3.5" />
                  {REVIEW_COPY.retry}
                </Button>
              )}
              <Link
                to="/"
                className="inline-flex h-9 items-center justify-center rounded-full bg-ink px-4 text-sm font-bold text-paper"
              >
                {REVIEW_COPY.backToToday}
              </Link>
            </div>
          </Card>
        )}

        {!exerciseQuery.isPending && exercise && <CodeExerciseView exercise={exercise} showTitle />}
      </main>
    </div>
  );
}
