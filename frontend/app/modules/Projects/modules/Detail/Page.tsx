import {useQueryClient} from '@tanstack/react-query';
import {createFileRoute, Link} from '@tanstack/react-router';
import {AlertCircle, ArrowRight, Compass, RefreshCw} from 'lucide-react';
import {useEffect, useRef} from 'react';

import {
  getListDocumentsQueryKey,
  useGetProject,
  useListDocuments
} from '@API/Proxy/endpoints/projects/projects';

import {Badge} from '@components/ui/Badge';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {toFaNumber} from '@utils/number';

import {AddSource} from './components/AddSource';
import {DocumentList} from './components/DocumentList';
import {ProjectHeader} from './components/ProjectHeader';
import {SourceList} from './components/SourceList';

export const Route = createFileRoute('/_protected/_page/projects/$projectId')({
  component: ProjectDetailPage
});

function ProjectDetailPage() {
  const {projectId} = Route.useParams();
  const queryClient = useQueryClient();

  const projectQuery = useGetProject(projectId, {
    query: {
      refetchInterval: (query) => {
        const res = query.state.data;
        if (res?.status !== 200) return false;
        const hasPending = res.data.sources.some(
          (source) => source.status === 'queued' || source.status === 'processing'
        );
        return hasPending ? 2000 : false;
      }
    }
  });

  const documentsQuery = useListDocuments(projectId);

  const project = projectQuery.data?.status === 200 ? projectQuery.data.data : undefined;
  const documents = documentsQuery.data?.status === 200 ? documentsQuery.data.data : [];

  const hasProcessingSources =
    project?.sources.some((source) => source.status === 'queued' || source.status === 'processing') ?? false;

  // Refresh the documents list whenever ingestion finishes and changes document counts.
  const readySignature = project
    ? `${project.documentCount}:${project.sources.map((s) => `${s.id}:${s.status}:${s.documentCount}`).join(',')}`
    : null;
  const prevSignatureRef = useRef<string | null>(null);

  useEffect(() => {
    if (!readySignature) return;
    if (prevSignatureRef.current !== null && prevSignatureRef.current !== readySignature) {
      void queryClient.invalidateQueries({queryKey: getListDocumentsQueryKey(projectId)});
    }
    prevSignatureRef.current = readySignature;
  }, [projectId, queryClient, readySignature]);

  if (projectQuery.isPending) {
    return (
      <section className="mx-auto flex max-w-4xl flex-col gap-6">
        <div className="h-8 w-36 animate-pulse rounded-full bg-line/60" />
        <div className="h-10 w-2/3 animate-pulse rounded-2xl bg-line/60" />
        <Card className="h-44 animate-pulse bg-surface/70" />
        <Card className="h-52 animate-pulse bg-surface/70" />
      </section>
    );
  }

  if (projectQuery.error || !project) {
    const isNotFound = projectQuery.error?.status === 404;
    return (
      <section className="mx-auto flex max-w-2xl flex-col gap-6">
        <Link
          to="/"
          className="inline-flex items-center gap-1.5 text-sm font-semibold text-ink-soft transition hover:text-ink"
        >
          <ArrowRight className="size-4" />
          بازگشت به امروز
        </Link>

        <Card className="flex flex-col items-start gap-4 p-6">
          <div className="flex items-center gap-2 text-danger">
            <AlertCircle className="size-5 shrink-0" />
            <h1 className="font-bold">
              {isNotFound ? 'این پروژه پیدا نشد' : 'دریافت اطلاعات پروژه انجام نشد'}
            </h1>
          </div>
          {projectQuery.error && <p className="text-sm text-ink-soft">{projectQuery.error.message}</p>}
          <div className="flex flex-wrap gap-2">
            {!isNotFound && (
              <Button type="button" variant="outline" size="sm" onPress={() => void projectQuery.refetch()}>
                <RefreshCw className="size-3.5" />
                تلاش دوباره
              </Button>
            )}
            <Link
              to="/"
              className="inline-flex h-9 items-center justify-center rounded-full bg-ink px-4 text-sm font-bold text-paper"
            >
              برگشت به امروز
            </Link>
          </div>
        </Card>
      </section>
    );
  }

  return (
    <section className="mx-auto flex max-w-4xl flex-col gap-10">
      <ProjectHeader project={project} />

      <Card
        aria-disabled="true"
        className="flex flex-wrap items-center justify-between gap-4 border-dashed bg-surface/60 p-5 opacity-70 sm:p-6"
      >
        <div className="flex items-start gap-3.5">
          <span className="grid size-11 shrink-0 place-items-center rounded-2xl bg-paper text-ink-soft">
            <Compass className="size-5" />
          </span>
          <div className="flex flex-col gap-1">
            <div className="flex flex-wrap items-center gap-2">
              <h2 className="text-base font-bold text-ink">تعیین سطح — به‌زودی</h2>
              <Badge variant="neutral">به‌زودی</Badge>
            </div>
            <p className="text-sm text-ink-soft">
              پس از خواندن منابع، چند سؤال کوتاه می‌پرسم تا نقشه‌ی یادگیری اختصاصی تو ساخته شود.
            </p>
          </div>
        </div>
        <Button type="button" size="sm" isDisabled>
          شروع تعیین سطح
        </Button>
      </Card>

      <div className="flex flex-col gap-4">
        <div className="flex items-center justify-between gap-3">
          <h2 className="text-xl font-black tracking-tight">
            منابع{' '}
            <span className="text-base font-semibold text-ink-soft">
              ({toFaNumber(project.sources.length)})
            </span>
          </h2>
        </div>

        <SourceList projectId={project.id} sources={project.sources} />
        <AddSource projectId={project.id} />
      </div>

      <div className="flex flex-col gap-4">
        <div className="flex items-center justify-between gap-3">
          <h2 className="text-xl font-black tracking-tight">
            اسناد قابل خواندن{' '}
            <span className="text-base font-semibold text-ink-soft">({toFaNumber(documents.length)})</span>
          </h2>
        </div>

        {documentsQuery.isPending ? (
          <Card className="h-32 animate-pulse bg-surface/70" />
        ) : documentsQuery.error ? (
          <Card className="flex flex-col items-start gap-3 p-5">
            <p className="text-sm text-danger">{documentsQuery.error.message}</p>
            <Button type="button" variant="outline" size="sm" onPress={() => void documentsQuery.refetch()}>
              <RefreshCw className="size-3.5" />
              تلاش دوباره
            </Button>
          </Card>
        ) : (
          <DocumentList
            projectId={project.id}
            documents={documents}
            isProcessingSources={hasProcessingSources}
          />
        )}
      </div>
    </section>
  );
}
