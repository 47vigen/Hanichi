import {useQueryClient} from '@tanstack/react-query';
import {createFileRoute, Link} from '@tanstack/react-router';
import {AlertCircle, Clock, ExternalLink, RefreshCw} from 'lucide-react';
import {useCallback, useEffect, useMemo, useRef, useState} from 'react';
import {z} from 'zod';

import {useGetPlan, useGetTask} from '@API/Proxy/endpoints/plan/plan';
import {useGetDocument} from '@API/Proxy/endpoints/projects/projects';
import {
  getListDocumentQuestionsQueryKey,
  useAskDocument,
  useListDocumentQuestions
} from '@API/Proxy/endpoints/reader/reader';
import type {DocQuestion, HighlightColor, QuestionMode, TextSelector} from '@API/Proxy/types';
import {estimateReadingMinutes, formatLangLabel} from '@Projects/utils/helpers';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {ApiError} from '@libs/Http';
import {toFaNumber} from '@utils/number';

import {AnnotationPopover, type MarkAnchor} from './components/AnnotationPopover';
import {MarkdownContent} from './components/MarkdownContent';
import {ReaderHeader} from './components/ReaderHeader';
import {type ReaderPanelTab, ReaderSidePanel} from './components/ReaderSidePanel';
import {type SelectionAnchor, SelectionToolbar} from './components/SelectionToolbar';
import {useDocumentAnnotations, useReaderSettings} from './hooks';
import {applyAnnotationMarks, scrollToAnnotation, selectorFromRange} from './utils/anchoring';
import {buildReaderStyleVars} from './utils/themes';

const readerSearchSchema = z.object({
  taskId: z.string().optional(),
  annotationId: z.string().optional()
});

export const Route = createFileRoute('/_protected/_focus/projects/$projectId/documents/$documentId')({
  validateSearch: readerSearchSchema,
  component: ReaderPage
});

type QuestionsCache = {
  status: 200;
  data: DocQuestion[];
  headers: Headers;
};

function ReaderPage() {
  const {projectId, documentId} = Route.useParams();
  const {taskId, annotationId} = Route.useSearch();
  const queryClient = useQueryClient();

  const articleBodyRef = useRef<HTMLDivElement>(null);
  const scrolledAnnotationRef = useRef<string | null>(null);

  const {settings, updateSettings} = useReaderSettings();
  const readerStyle = useMemo(() => buildReaderStyleVars(settings), [settings]);

  const documentQuery = useGetDocument(documentId);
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
  const doc = documentQuery.data?.status === 200 ? documentQuery.data.data : undefined;

  const {
    annotations,
    isPending: annotationsPending,
    createAnnotation,
    updateAnnotation,
    deleteAnnotation
  } = useDocumentAnnotations(documentId, projectId);

  const questionsQuery = useListDocumentQuestions(documentId);
  const questionsCount = questionsQuery.data?.status === 200 ? questionsQuery.data.data.length : 0;
  const askMutation = useAskDocument();

  const [selectedTab, setSelectedTab] = useState<ReaderPanelTab | null>(null);
  const activeTab: ReaderPanelTab = selectedTab ?? (taskId ? 'task' : 'notes');
  const [mobilePanelOpen, setMobilePanelOpen] = useState(false);
  const [selectionAnchor, setSelectionAnchor] = useState<SelectionAnchor | null>(null);
  const [markAnchor, setMarkAnchor] = useState<MarkAnchor | null>(null);
  const [draftPassage, setDraftPassage] = useState<TextSelector | null>(null);
  const [askFocusCounter, setAskFocusCounter] = useState(0);
  const [askError, setAskError] = useState<string | null>(null);

  // Apply DOM highlight marks after Markdown renders and whenever annotations, content, or settings change.
  useEffect(() => {
    const root = articleBodyRef.current;
    if (!root || !doc) return;
    applyAnnotationMarks(root, annotations);
  }, [annotations, doc, settings]);

  // Jump to and flash an annotation requested via `?annotationId=...`.
  useEffect(() => {
    if (!annotationId || !doc || annotationsPending) return;
    if (scrolledAnnotationRef.current === annotationId) return;
    const root = articleBodyRef.current;
    if (!root) return;

    const frame = window.requestAnimationFrame(() => {
      if (scrollToAnnotation(root, annotationId)) {
        scrolledAnnotationRef.current = annotationId;
      }
    });
    return () => window.cancelAnimationFrame(frame);
  }, [annotationId, annotations, annotationsPending, doc]);

  // Keep the open mark popover synchronized if the annotation is edited.
  const activeMarkAnchor = useMemo<MarkAnchor | null>(() => {
    if (!markAnchor) return null;
    const latest = annotations.find((a) => a.id === markAnchor.annotation.id);
    if (!latest) return null;
    return {annotation: latest, rect: markAnchor.rect};
  }, [annotations, markAnchor]);

  const clearSelection = useCallback(() => {
    setSelectionAnchor(null);
    window.getSelection()?.removeAllRanges();
  }, []);

  const readCurrentSelection = useCallback(() => {
    const root = articleBodyRef.current;
    if (!root) return;

    const sel = window.getSelection();
    if (!sel || sel.isCollapsed || sel.rangeCount === 0) {
      return;
    }

    const range = sel.getRangeAt(0);
    if (!root.contains(range.startContainer) || !root.contains(range.endContainer)) {
      return;
    }

    const selector = selectorFromRange(root, range);
    if (!selector) return;

    const rect = range.getBoundingClientRect();
    if (rect.width === 0 && rect.height === 0) return;

    setMarkAnchor(null);
    setSelectionAnchor({selector, rect});
  }, []);

  const handleArticleClick = useCallback(
    (event: React.MouseEvent<HTMLDivElement>) => {
      const sel = window.getSelection();
      if (sel && !sel.isCollapsed && sel.toString().trim().length > 0) {
        return;
      }

      const target = event.target as HTMLElement | null;
      const mark = target?.closest<HTMLElement>('mark[data-annotation-id]');
      if (!mark) return;

      const id = mark.dataset.annotationId;
      if (!id) return;

      const found = annotations.find((a) => a.id === id);
      if (!found) return;

      setSelectionAnchor(null);
      setMarkAnchor({annotation: found, rect: mark.getBoundingClientRect()});
    },
    [annotations]
  );

  const handleJumpToAnnotation = useCallback((id: string) => {
    const root = articleBodyRef.current;
    if (!root) return;
    scrollToAnnotation(root, id);
  }, []);

  const handleHighlight = useCallback(
    (color: HighlightColor) => {
      if (!selectionAnchor) return;
      const {selector} = selectionAnchor;
      clearSelection();
      void createAnnotation({kind: 'highlight', color, selector});
    },
    [clearSelection, createAnnotation, selectionAnchor]
  );

  const handleCreateNote = useCallback(
    (body: string, color: HighlightColor) => {
      if (!selectionAnchor) return;
      const {selector} = selectionAnchor;
      clearSelection();
      void createAnnotation({kind: 'note', color, body, selector});
    },
    [clearSelection, createAnnotation, selectionAnchor]
  );

  const handleMarkWeak = useCallback(() => {
    if (!selectionAnchor) return;
    const {selector} = selectionAnchor;
    clearSelection();
    void createAnnotation({kind: 'weak', selector});
  }, [clearSelection, createAnnotation, selectionAnchor]);

  const handleMarkReread = useCallback(() => {
    if (!selectionAnchor) return;
    const {selector} = selectionAnchor;
    clearSelection();
    void createAnnotation({kind: 'reread', selector});
  }, [clearSelection, createAnnotation, selectionAnchor]);

  const handleAskFromToolbar = useCallback(
    async (mode: QuestionMode, selector: TextSelector) => {
      clearSelection();
      setSelectedTab('ask');
      setMobilePanelOpen(true);
      setAskError(null);

      if (mode === 'ask') {
        setDraftPassage(selector);
        setAskFocusCounter((c) => c + 1);
        return;
      }

      const listKey = getListDocumentQuestionsQueryKey(documentId);
      try {
        const res = await askMutation.mutateAsync({
          documentId,
          data: {mode, selector}
        });
        if (res.status === 202) {
          queryClient.setQueryData<QuestionsCache>(listKey, (prev) => {
            if (!prev || prev.status !== 200) {
              return {status: 200, data: [res.data], headers: res.headers};
            }
            return {...prev, data: [res.data, ...prev.data]};
          });
        }
        await queryClient.invalidateQueries({queryKey: listKey});
      } catch (err) {
        setAskError(err instanceof ApiError ? err.message : 'ارسال درخواست انجام نشد. دوباره تلاش کن.');
      }
    },
    [askMutation, clearSelection, documentId, queryClient]
  );

  return (
    <div
      style={readerStyle}
      className="min-h-dvh bg-[var(--reader-bg)] pb-20 text-[var(--reader-text)] transition-colors duration-200 lg:pb-0"
    >
      <ReaderHeader
        projectId={projectId}
        taskId={taskId}
        settings={settings}
        onUpdateSettings={updateSettings}
      />

      <div className="mx-auto flex max-w-7xl justify-center gap-10 px-4 py-8 sm:px-6 sm:py-12 lg:px-10">
        <main className="w-full max-w-[var(--reader-max-width)] min-w-0">
          {documentQuery.isPending && (
            <div className="flex flex-col gap-5">
              <div className="h-9 w-3/4 animate-pulse rounded-2xl bg-[var(--reader-line)]/60" />
              <div className="h-4 w-1/3 animate-pulse rounded-full bg-[var(--reader-line)]/60" />
              <div className="mt-4 flex flex-col gap-3">
                <div className="h-4 w-full animate-pulse rounded-full bg-[var(--reader-line)]/50" />
                <div className="h-4 w-11/12 animate-pulse rounded-full bg-[var(--reader-line)]/50" />
                <div className="h-4 w-4/5 animate-pulse rounded-full bg-[var(--reader-line)]/50" />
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
            <article className="[font-family:var(--reader-font)]">
              <header className="mb-8 flex flex-col gap-3 border-b border-[var(--reader-line)] pb-6">
                <h1 className="text-2xl font-black leading-snug tracking-tight text-[var(--reader-text)] sm:text-3xl">
                  <BidiText>{doc.title}</BidiText>
                </h1>

                <div className="flex flex-wrap items-center gap-3 text-xs text-[var(--reader-muted)]">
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
                    className="inline-flex max-w-full items-center gap-1.5 self-start text-xs text-[var(--reader-muted)] underline-offset-4 transition hover:text-[var(--reader-accent)] hover:underline"
                  >
                    <span className="truncate">{doc.url}</span>
                    <ExternalLink className="size-3.5 shrink-0" />
                  </a>
                )}
              </header>

              {/* Keyed by document: injected <mark> wrappers replace React-owned text nodes, so a new
                  document must remount the subtree instead of reconciling it. */}
              <div
                key={doc.id}
                ref={articleBodyRef}
                onMouseUp={readCurrentSelection}
                onTouchEnd={() => window.setTimeout(readCurrentSelection, 10)}
                onKeyUp={readCurrentSelection}
                onClick={handleArticleClick}
                className="reader-article"
              >
                <MarkdownContent content={doc.content} readerMode />
              </div>
            </article>
          )}
        </main>

        {doc && (
          <ReaderSidePanel
            documentId={documentId}
            task={task}
            step={currentStep}
            activeTab={activeTab}
            onTabChange={setSelectedTab}
            mobileOpen={mobilePanelOpen}
            onMobileOpenChange={setMobilePanelOpen}
            annotations={annotations}
            annotationsPending={annotationsPending}
            questionsCount={questionsCount}
            onJumpToAnnotation={handleJumpToAnnotation}
            onUpdateAnnotation={(id, data) => void updateAnnotation(id, data)}
            onDeleteAnnotation={(id) => void deleteAnnotation(id)}
            draftPassage={draftPassage}
            askFocusCounter={askFocusCounter}
            onClearDraftPassage={() => setDraftPassage(null)}
            askError={askError}
            onClearAskError={() => setAskError(null)}
          />
        )}
      </div>

      {selectionAnchor && (
        <SelectionToolbar
          anchor={selectionAnchor}
          onHighlight={handleHighlight}
          onCreateNote={handleCreateNote}
          onMarkWeak={handleMarkWeak}
          onMarkReread={handleMarkReread}
          onAsk={(mode, selector) => void handleAskFromToolbar(mode, selector)}
          onClose={() => setSelectionAnchor(null)}
        />
      )}

      {activeMarkAnchor && (
        <AnnotationPopover
          anchor={activeMarkAnchor}
          onUpdate={(id, data) => void updateAnnotation(id, data)}
          onDelete={(id) => void deleteAnnotation(id)}
          onClose={() => setMarkAnchor(null)}
        />
      )}
    </div>
  );
}
