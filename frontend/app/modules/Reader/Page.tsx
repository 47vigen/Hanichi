import {createFileRoute} from '@tanstack/react-router';
import {BookOpen} from 'lucide-react';
import {useMemo} from 'react';
import {z} from 'zod';

import {useGetPlan, useGetTask} from '@API/Proxy/endpoints/plan/plan';
import {useGetDocument} from '@API/Proxy/endpoints/projects/projects';

import {useStudyActivity} from '@libs/Activity';

import {DocumentReader} from './components/DocumentReader';
import {ReaderHeader} from './components/ReaderHeader';
import {ReaderTaskPanel} from './components/ReaderTaskPanel';
import {useReaderSettings} from './hooks';
import {buildReaderStyleVars} from './utils/themes';

const readerSearchSchema = z.object({
  taskId: z.string().optional(),
  annotationId: z.string().optional()
});

export const Route = createFileRoute('/_protected/_focus/projects/$projectId/documents/$documentId')({
  validateSearch: readerSearchSchema,
  component: ReaderPage
});

function ReaderPage() {
  const {projectId, documentId} = Route.useParams();
  const {taskId, annotationId} = Route.useSearch();

  useStudyActivity({kind: 'read', projectId, documentId, taskId});

  const {settings} = useReaderSettings();
  const readerStyle = useMemo(() => buildReaderStyleVars(settings), [settings]);

  const documentQuery = useGetDocument(documentId);
  const docTitle = documentQuery.data?.status === 200 ? documentQuery.data.data.title : undefined;

  const taskQuery = useGetTask(taskId ?? '', {
    query: {
      enabled: Boolean(taskId),
      retry: (count, error) => error.status !== 404 && count < 2
    }
  });

  const task = taskQuery.data?.status === 200 ? taskQuery.data.data : undefined;

  const planQuery = useGetPlan(task?.projectId ?? '', {
    query: {
      enabled: Boolean(task?.projectId),
      retry: (count, error) => error.status !== 404 && count < 2
    }
  });

  const plan = planQuery.data?.status === 200 ? planQuery.data.data : undefined;
  const currentStep = plan?.steps.find((step) => step.id === task?.stepId);

  return (
    <div
      style={readerStyle}
      className="min-h-dvh bg-[var(--reader-bg)] pb-20 text-[var(--reader-text)] transition-colors duration-200 lg:pb-0"
    >
      <ReaderHeader projectId={projectId} taskId={taskId} title={docTitle} />

      <div className="mx-auto w-full max-w-[1500px] px-4 py-8 sm:px-6 sm:py-10 lg:px-10">
        <DocumentReader
          projectId={projectId}
          documentId={documentId}
          initialAnnotationId={annotationId}
          primaryTab={
            task
              ? {
                  label: 'کار امروز',
                  icon: <BookOpen className="size-3.5 shrink-0" />,
                  content: <ReaderTaskPanel task={task} step={currentStep} />
                }
              : undefined
          }
          defaultTab={taskId ? 'primary' : 'notes'}
          mobileQuickCompleteTask={task}
        />
      </div>
    </div>
  );
}
