import {useQueryClient} from '@tanstack/react-query';
import {createFileRoute, Link, useNavigate} from '@tanstack/react-router';
import {AlertCircle, ArrowLeft, Clock, Code2, Loader2, Plus, RefreshCw, Trash2} from 'lucide-react';
import {useMemo, useState} from 'react';

import {useGetAssessment} from '@API/Proxy/endpoints/assessment/assessment';
import {
  getListExercisesQueryKey,
  useCreateExercise,
  useDeleteExercise,
  useListExercises
} from '@API/Proxy/endpoints/practice/practice';
import {useGetProject} from '@API/Proxy/endpoints/projects/projects';
import type {CodeExercise, ExerciseCreate} from '@API/Proxy/types';
import {AiErrorBanner} from '@Practice/components/AiErrorBanner';
import {CODE_EXERCISE_COPY, CODE_LANGUAGE_META, EXERCISE_STATUS_META, REVIEW_COPY} from '@Practice/constants';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Dialog} from '@components/ui/Dialog';
import {PageTitle} from '@components/ui/PageTitle';
import {HeaderBreadcrumb, PageHeader} from '@components/widget/AppBar';
import {formatRelativeTimeFa} from '@utils/date';
import {toFaNumber} from '@utils/number';

import {CreateExerciseDialog} from './components/CreateExerciseDialog';

export const Route = createFileRoute('/_protected/_page/projects/$projectId/exercises')({
  component: ProjectExercisesPage
});

function ProjectExercisesPage() {
  const {projectId} = Route.useParams();
  const navigate = useNavigate();
  const queryClient = useQueryClient();

  const [createOpen, setCreateOpen] = useState(false);
  const [deletingExercise, setDeletingExercise] = useState<CodeExercise | null>(null);

  const projectQuery = useGetProject(projectId);
  const projectTitle = projectQuery.data?.status === 200 ? projectQuery.data.data.title : undefined;

  const exercisesQuery = useListExercises(projectId, {
    query: {
      refetchInterval: (query) => {
        const res = query.state.data;
        if (res?.status !== 200) return false;
        return res.data.some((ex) => ex.status === 'pending') ? 3000 : false;
      }
    }
  });

  const exercises = useMemo(
    () => (exercisesQuery.data?.status === 200 ? exercisesQuery.data.data : []),
    [exercisesQuery.data]
  );

  const assessmentQuery = useGetAssessment(projectId, {
    query: {retry: (failureCount, error) => error.status !== 404 && failureCount < 2}
  });

  const concepts = useMemo(() => {
    if (assessmentQuery.data?.status !== 200) return [];
    return [...assessmentQuery.data.data.concepts].sort((a, b) => a.position - b.position);
  }, [assessmentQuery.data]);

  const createMutation = useCreateExercise();
  const deleteMutation = useDeleteExercise();

  const handleCreate = (input: ExerciseCreate) => {
    createMutation.mutate(
      {projectId, data: input},
      {
        onSuccess: (res) => {
          if (res.status === 202) {
            setCreateOpen(false);
            void queryClient.invalidateQueries({queryKey: getListExercisesQueryKey(projectId)});
            void navigate({to: '/exercises/$exerciseId', params: {exerciseId: res.data.id}});
          }
        }
      }
    );
  };

  const handleConfirmDelete = async () => {
    if (!deletingExercise) return;
    await deleteMutation.mutateAsync({exerciseId: deletingExercise.id});
    setDeletingExercise(null);
    void queryClient.invalidateQueries({queryKey: getListExercisesQueryKey(projectId)});
  };

  return (
    <section className="flex flex-col gap-7 lg:gap-8">
      <PageHeader
        back={{to: '/projects/$projectId', params: {projectId}, label: CODE_EXERCISE_COPY.backToProject}}
        title={
          <HeaderBreadcrumb
            parent={projectTitle}
            parentLink={{to: '/projects/$projectId', params: {projectId}}}
            current={CODE_EXERCISE_COPY.pageTitle}
          />
        }
      />

      <PageTitle
        title={
          <>
            {CODE_EXERCISE_COPY.pageTitle}
            {!exercisesQuery.isPending && (
              <span className="ms-2 text-lg font-bold text-ink-soft">({toFaNumber(exercises.length)})</span>
            )}
          </>
        }
        actions={
          <Button
            type="button"
            variant="primary"
            size="sm"
            onPress={() => {
              createMutation.reset();
              setCreateOpen(true);
            }}
            className="h-10"
          >
            <Plus className="size-4" />
            {CODE_EXERCISE_COPY.newExercise}
          </Button>
        }
      />

      {createMutation.error && <AiErrorBanner error={createMutation.error} />}

      {/* Loading */}
      {exercisesQuery.isPending && (
        <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
          <Card className="h-44 animate-pulse bg-surface/70" />
          <Card className="h-44 animate-pulse bg-surface/70" />
          <Card className="h-44 animate-pulse bg-surface/70" />
        </div>
      )}

      {/* Error */}
      {!exercisesQuery.isPending && exercisesQuery.error && (
        <Card className="flex flex-col items-start gap-4 p-6">
          <div className="flex items-center gap-2 text-danger">
            <AlertCircle className="size-5 shrink-0" />
            <h2 className="font-bold">{CODE_EXERCISE_COPY.loadErrorTitle}</h2>
          </div>
          <p className="text-sm text-ink-soft">{exercisesQuery.error.message}</p>
          <Button type="button" variant="outline" size="sm" onPress={() => void exercisesQuery.refetch()}>
            <RefreshCw className="size-3.5" />
            {REVIEW_COPY.retry}
          </Button>
        </Card>
      )}

      {/* Empty state */}
      {!exercisesQuery.isPending && !exercisesQuery.error && exercises.length === 0 && (
        <Card className="flex flex-col items-start gap-4 p-7 sm:p-9">
          <div className="grid size-11 place-items-center rounded-2xl bg-accent-soft text-accent">
            <Code2 className="size-5" />
          </div>
          <h2 className="text-xl font-black tracking-tight text-ink">{CODE_EXERCISE_COPY.listEmptyTitle}</h2>
          <p className="max-w-prose text-sm leading-relaxed text-ink-soft">
            {CODE_EXERCISE_COPY.listEmptyDescription}
          </p>
          <Button
            type="button"
            variant="primary"
            size="sm"
            onPress={() => {
              createMutation.reset();
              setCreateOpen(true);
            }}
          >
            <Plus className="size-4" />
            {CODE_EXERCISE_COPY.newExercise}
          </Button>
        </Card>
      )}

      {/* Exercises grid */}
      {!exercisesQuery.isPending && !exercisesQuery.error && exercises.length > 0 && (
        <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
          {exercises.map((exercise) => {
            const statusMeta = EXERCISE_STATUS_META[exercise.status];
            const langMeta = exercise.language ? CODE_LANGUAGE_META[exercise.language] : null;
            const latestScore = exercise.latestSubmission?.score;
            const isStandalone = !exercise.taskId;

            return (
              <Card
                key={exercise.id}
                className="flex flex-col justify-between gap-4 p-5 transition hover:border-ink/30"
              >
                <div className="flex flex-col gap-3">
                  <div className="flex items-start justify-between gap-2">
                    <div className="flex flex-wrap items-center gap-1.5">
                      {langMeta && <Badge variant={langMeta.tone}>{langMeta.label}</Badge>}
                      <Badge variant={statusMeta.tone}>
                        {exercise.status === 'pending' && <Loader2 className="size-3 animate-spin" />}
                        {statusMeta.label}
                      </Badge>
                    </div>

                    {isStandalone && (
                      <button
                        type="button"
                        title={CODE_EXERCISE_COPY.deleteAction}
                        aria-label={CODE_EXERCISE_COPY.deleteAction}
                        onClick={() => setDeletingExercise(exercise)}
                        className="grid size-8 shrink-0 cursor-pointer place-items-center rounded-full text-ink-soft transition hover:bg-danger-soft hover:text-danger"
                      >
                        <Trash2 className="size-3.5" />
                      </button>
                    )}
                  </div>

                  <Link
                    to="/exercises/$exerciseId"
                    params={{exerciseId: exercise.id}}
                    className="group flex flex-col gap-1.5 outline-none"
                  >
                    <h2 className="text-base font-black leading-snug text-ink transition group-hover:text-accent">
                      <BidiText>{exercise.title?.trim() || CODE_EXERCISE_COPY.pageTitle}</BidiText>
                    </h2>

                    {exercise.conceptTitle && (
                      <p className="text-xs font-semibold text-ink-soft">
                        <BidiText>{exercise.conceptTitle}</BidiText>
                      </p>
                    )}
                  </Link>
                </div>

                <div className="flex items-center justify-between gap-2 border-t border-line/70 pt-3 text-xs">
                  <div className="flex items-center gap-2 text-ink-soft">
                    {typeof latestScore === 'number' ? (
                      <Badge variant={latestScore >= 0.75 ? 'success' : 'accent'}>
                        {CODE_EXERCISE_COPY.latestScoreLabel}: {toFaNumber(Math.round(latestScore * 100))}٪
                      </Badge>
                    ) : (
                      <span>{CODE_EXERCISE_COPY.noSubmissionsYet}</span>
                    )}
                  </div>

                  <Link
                    to="/exercises/$exerciseId"
                    params={{exerciseId: exercise.id}}
                    className="inline-flex items-center gap-1 font-bold text-ink transition hover:text-accent"
                  >
                    <span className="inline-flex items-center gap-1 text-ink-soft">
                      <Clock className="size-3" />
                      {formatRelativeTimeFa(exercise.createdAt)}
                    </span>
                    <ArrowLeft className="size-3.5" />
                  </Link>
                </div>
              </Card>
            );
          })}
        </div>
      )}

      <CreateExerciseDialog
        isOpen={createOpen}
        onOpenChange={setCreateOpen}
        concepts={concepts}
        isSubmitting={createMutation.isPending}
        onCreate={handleCreate}
      />

      <Dialog
        isOpen={Boolean(deletingExercise)}
        onOpenChange={(open) => {
          if (!open) setDeletingExercise(null);
        }}
        title={CODE_EXERCISE_COPY.deleteTitle}
        description={CODE_EXERCISE_COPY.deleteDescription}
      >
        <div className="flex justify-end gap-2">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            isDisabled={deleteMutation.isPending}
            onPress={() => setDeletingExercise(null)}
          >
            {REVIEW_COPY.cancel}
          </Button>
          <Button
            type="button"
            variant="accent"
            size="sm"
            isDisabled={deleteMutation.isPending}
            onPress={() => void handleConfirmDelete()}
          >
            {CODE_EXERCISE_COPY.deleteConfirm}
          </Button>
        </div>
      </Dialog>
    </section>
  );
}
