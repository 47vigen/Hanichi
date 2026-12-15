import {useQueryClient} from '@tanstack/react-query';
import {createFileRoute, Link} from '@tanstack/react-router';
import {AlertCircle, RefreshCw} from 'lucide-react';
import {useCallback} from 'react';

import {getGetAssessmentQueryKey, useGetAssessment} from '@API/Proxy/endpoints/assessment/assessment';
import {useGetProject} from '@API/Proxy/endpoints/projects/projects';
import type {Assessment, AssessmentStatus} from '@API/Proxy/types';

import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {AppBar, HeaderBackLink, HeaderBreadcrumb} from '@components/widget/AppBar';
import {useStudyActivity} from '@libs/Activity';
import {usePollingGuard} from '@utils/usePollingTimeout';

import {AnsweringView} from './components/AnsweringView';
import {FailedView} from './components/FailedView';
import {IntroView} from './components/IntroView';
import {ResultView} from './components/ResultView';
import {SelfCheckView} from './components/SelfCheckView';
import {WaitingView} from './components/WaitingView';

export const Route = createFileRoute('/_protected/_focus/projects/$projectId/assessment')({
  component: AssessmentPage
});

const POLLING_STATUSES = new Set<AssessmentStatus>(['mapping', 'questioning', 'grading']);

function AssessmentPage() {
  const {projectId} = Route.useParams();
  const queryClient = useQueryClient();

  useStudyActivity({kind: 'assessment', projectId});

  const projectQuery = useGetProject(projectId);
  const projectTitle = projectQuery.data?.status === 200 ? projectQuery.data.data.title : undefined;

  const assessmentPoll = usePollingGuard();

  const assessmentQuery = useGetAssessment(projectId, {
    query: {
      retry: (failureCount, error) => error.status !== 404 && failureCount < 3,
      refetchInterval: (query) => {
        const res = query.state.data;
        if (res?.status !== 200) return false;
        const active = POLLING_STATUSES.has(res.data.status) ? res.data.status : false;
        return assessmentPoll.poll(active, 2500);
      }
    }
  });

  const setAssessmentData = useCallback(
    (assessment: Assessment, headers: Headers) => {
      queryClient.setQueryData(getGetAssessmentQueryKey(projectId), {
        status: 200 as const,
        data: assessment,
        headers
      });
    },
    [projectId, queryClient]
  );

  const assessment = assessmentQuery.data?.status === 200 ? assessmentQuery.data.data : undefined;
  const isNotFound = assessmentQuery.error?.status === 404;

  return (
    <div className="flex min-h-dvh flex-col bg-paper">
      <AppBar
        containerClassName="max-w-6xl lg:px-10"
        back={<HeaderBackLink to="/projects/$projectId" params={{projectId}} label="بازگشت به پروژه" />}
        title={
          <HeaderBreadcrumb
            parent={projectTitle}
            parentLink={{to: '/projects/$projectId', params: {projectId}}}
            current="تعیین سطح"
          />
        }
      />

      <main className="mx-auto flex w-full max-w-6xl flex-1 flex-col justify-center px-4 py-8 sm:px-6 sm:py-10 lg:px-10">
        {assessmentQuery.isPending && (
          <div className="mx-auto flex w-full max-w-xl flex-col gap-5">
            <div className="h-9 w-48 animate-pulse rounded-2xl bg-line/60" />
            <Card className="h-56 animate-pulse bg-surface/70" />
            <div className="h-14 w-full animate-pulse rounded-full bg-line/60" />
          </div>
        )}

        {!assessmentQuery.isPending && isNotFound && (
          <IntroView
            projectId={projectId}
            onStarted={setAssessmentData}
            onRefetch={() => void assessmentQuery.refetch()}
          />
        )}

        {!assessmentQuery.isPending && !isNotFound && (assessmentQuery.error || !assessment) && (
          <Card className="mx-auto flex w-full max-w-xl flex-col items-start gap-4 p-6">
            <div className="flex items-center gap-2 text-danger">
              <AlertCircle className="size-5 shrink-0" />
              <h1 className="font-bold">دریافت وضعیت تعیین سطح انجام نشد</h1>
            </div>
            {assessmentQuery.error && (
              <p className="text-sm text-ink-soft">{assessmentQuery.error.message}</p>
            )}
            <div className="flex flex-wrap gap-2">
              <Button
                type="button"
                variant="outline"
                size="sm"
                onPress={() => void assessmentQuery.refetch()}
              >
                <RefreshCw className="size-3.5" />
                تلاش دوباره
              </Button>
              <Link
                to="/projects/$projectId"
                params={{projectId}}
                className="inline-flex h-9 items-center justify-center rounded-full bg-ink px-4 text-sm font-bold text-paper"
              >
                بازگشت به پروژه
              </Link>
            </div>
          </Card>
        )}

        {!assessmentQuery.isPending && assessment && (
          <>
            {(assessment.status === 'mapping' ||
              assessment.status === 'questioning' ||
              assessment.status === 'grading') && (
              <WaitingView
                stage={assessment.status}
                isPollingPaused={assessmentPoll.isTimedOut}
                isChecking={assessmentQuery.isFetching}
                onManualCheck={() => assessmentPoll.checkNow(() => assessmentQuery.refetch())}
              />
            )}

            {assessment.status === 'self_check' && (
              <SelfCheckView projectId={projectId} assessment={assessment} onSubmitted={setAssessmentData} />
            )}

            {assessment.status === 'answering' && (
              <AnsweringView projectId={projectId} assessment={assessment} onSubmitted={setAssessmentData} />
            )}

            {assessment.status === 'completed' && (
              <ResultView projectId={projectId} assessment={assessment} onRestarted={setAssessmentData} />
            )}

            {assessment.status === 'failed' && (
              <FailedView projectId={projectId} assessment={assessment} onUpdated={setAssessmentData} />
            )}
          </>
        )}
      </main>
    </div>
  );
}
