import {createFileRoute, Link} from '@tanstack/react-router';
import {AlertCircle, Clock, ExternalLink, RefreshCw} from 'lucide-react';
import {useMemo} from 'react';

import {useGetDocument, useListDocuments} from '@API/Proxy/endpoints/projects/projects';
import {estimateReadingMinutes, formatLangLabel} from '@Projects/utils/helpers';

import {Badge} from '@components/ui/Badge';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {toFaNumber} from '@utils/number';

import {DocumentNav} from './components/DocumentNav';
import {MarkdownContent} from './components/MarkdownContent';
import {ReaderFooter} from './components/ReaderFooter';
import {ReaderHeader} from './components/ReaderHeader';

export const Route = createFileRoute('/_protected/_focus/projects/$projectId/documents/$documentId')({
  component: ReaderPage
});

function ReaderPage() {
  const {projectId, documentId} = Route.useParams();

  const documentQuery = useGetDocument(documentId);
  const documentsQuery = useListDocuments(projectId);

  const orderedDocs = useMemo(() => {
    if (documentsQuery.data?.status !== 200) return [];
    return [...documentsQuery.data.data].sort((a, b) => a.position - b.position);
  }, [documentsQuery.data]);

  const currentIndex = orderedDocs.findIndex((item) => item.id === documentId);
  const prevDoc = currentIndex > 0 ? orderedDocs[currentIndex - 1] : undefined;
  const nextDoc =
    currentIndex >= 0 && currentIndex < orderedDocs.length - 1 ? orderedDocs[currentIndex + 1] : undefined;

  const doc = documentQuery.data?.status === 200 ? documentQuery.data.data : undefined;

  return (
    <div className="min-h-dvh bg-paper">
      <ReaderHeader
        projectId={projectId}
        currentIndex={currentIndex >= 0 ? currentIndex : undefined}
        totalCount={orderedDocs.length > 0 ? orderedDocs.length : undefined}
      />

      {/* The text column stays ~70ch for comfortable reading; desktop adds the document list beside it. */}
      <div className="mx-auto flex max-w-6xl justify-center gap-12 px-4 sm:px-6 lg:px-10">
        {orderedDocs.length > 1 && (
          <DocumentNav
            projectId={projectId}
            documents={orderedDocs}
            currentId={documentId}
            className="sticky top-20 hidden max-h-[calc(100dvh-6rem)] w-64 shrink-0 self-start overflow-y-auto py-12 xl:flex"
          />
        )}
        <main className="w-full max-w-[70ch] min-w-0 py-8 sm:py-12">
          {documentQuery.isPending && (
            <div className="flex flex-col gap-5">
              <div className="h-9 w-3/4 animate-pulse rounded-2xl bg-line/60" />
              <div className="h-4 w-1/3 animate-pulse rounded-full bg-line/60" />
              <div className="mt-4 flex flex-col gap-3">
                <div className="h-4 w-full animate-pulse rounded-full bg-line/50" />
                <div className="h-4 w-11/12 animate-pulse rounded-full bg-line/50" />
                <div className="h-4 w-4/5 animate-pulse rounded-full bg-line/50" />
              </div>
            </div>
          )}

          {!documentQuery.isPending && (documentQuery.error || !doc) && (
            <Card className="flex flex-col items-start gap-4 p-6">
              <div className="flex items-center gap-2 text-danger">
                <AlertCircle className="size-5 shrink-0" />
                <h1 className="font-bold">
                  {documentQuery.error?.status === 404 ? 'این سند پیدا نشد' : 'دریافت سند انجام نشد'}
                </h1>
              </div>
              {documentQuery.error && <p className="text-sm text-ink-soft">{documentQuery.error.message}</p>}
              <div className="flex flex-wrap gap-2">
                {documentQuery.error?.status !== 404 && (
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    onPress={() => void documentQuery.refetch()}
                  >
                    <RefreshCw className="size-3.5" />
                    تلاش دوباره
                  </Button>
                )}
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

          {!documentQuery.isPending && !documentQuery.error && doc && (
            <article>
              <header className="mb-8 flex flex-col gap-3 border-b border-line pb-6">
                <h1 dir="auto" className="text-2xl font-black leading-snug tracking-tight sm:text-3xl">
                  {doc.title}
                </h1>

                <div className="flex flex-wrap items-center gap-3 text-xs text-ink-soft">
                  <span className="inline-flex items-center gap-1">
                    <Clock className="size-3.5" />
                    حدود {toFaNumber(estimateReadingMinutes(doc.charCount))} دقیقه خواندن
                  </span>
                  {formatLangLabel(doc.lang) && <Badge variant="neutral">{formatLangLabel(doc.lang)}</Badge>}
                </div>

                {doc.url && (
                  <a
                    href={doc.url}
                    target="_blank"
                    rel="noopener noreferrer"
                    dir="ltr"
                    className="inline-flex max-w-full items-center gap-1.5 self-start text-xs text-ink-soft underline-offset-4 transition hover:text-accent hover:underline"
                  >
                    <span className="truncate">{doc.url}</span>
                    <ExternalLink className="size-3.5 shrink-0" />
                  </a>
                )}
              </header>

              <MarkdownContent content={doc.content} />

              <ReaderFooter projectId={projectId} prevDoc={prevDoc} nextDoc={nextDoc} />
            </article>
          )}
        </main>
      </div>
    </div>
  );
}
