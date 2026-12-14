import {useQueryClient} from '@tanstack/react-query';
import {createFileRoute, Link} from '@tanstack/react-router';
import {AlertCircle, Clock, ExternalLink, Languages, Loader2, RefreshCw} from 'lucide-react';
import {useCallback, useEffect, useMemo, useRef, useState} from 'react';
import {cn} from 'tailwind-variants';
import {z} from 'zod';

import {useGetPlan, useGetTask} from '@API/Proxy/endpoints/plan/plan';
import {useGetDocument} from '@API/Proxy/endpoints/projects/projects';
import {
  getGetDocumentTranslationQueryKey,
  getListDocumentQuestionsQueryKey,
  useAskDocument,
  useGetDocumentTranslation,
  useListDocumentQuestions,
  useTranslateDocument
} from '@API/Proxy/endpoints/reader/reader';
import type {
  DocQuestion,
  HighlightColor,
  QuestionMode,
  TextSelector,
  TranslationLang
} from '@API/Proxy/types';
import {estimateReadingMinutes, formatLangLabel} from '@Projects/utils/helpers';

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

type DocumentViewMode = 'original' | 'translated';

function getViewStorageKey(documentId: string): string {
  return `hanichishi:reader-view:${documentId}`;
}

function readStoredViewMode(documentId: string): DocumentViewMode {
  if (typeof window === 'undefined') return 'original';
  try {
    const val = window.localStorage.getItem(getViewStorageKey(documentId));
    return val === 'translated' ? 'translated' : 'original';
  } catch {
    return 'original';
  }
}

function writeStoredViewMode(documentId: string, mode: DocumentViewMode): void {
  if (typeof window === 'undefined') return;
  try {
    window.localStorage.setItem(getViewStorageKey(documentId), mode);
  } catch {
    // Ignore storage errors.
  }
}

function ReaderPage() {
  const {projectId, documentId} = Route.useParams();
  const {taskId, annotationId} = Route.useSearch();
  const queryClient = useQueryClient();

  const articleBodyRef = useRef<HTMLDivElement>(null);
  const scrolledAnnotationRef = useRef<string | null>(null);
  const pendingJumpAnnotationRef = useRef<string | null>(null);

  const [selectedTab, setSelectedTab] = useState<ReaderPanelTab | null>(null);
  const [mobilePanelOpen, setMobilePanelOpen] = useState(false);
  const [selectionAnchor, setSelectionAnchor] = useState<SelectionAnchor | null>(null);
  const [markAnchor, setMarkAnchor] = useState<MarkAnchor | null>(null);
  const [draftPassage, setDraftPassage] = useState<TextSelector | null>(null);
  const [askFocusCounter, setAskFocusCounter] = useState(0);
  const [askError, setAskError] = useState<string | null>(null);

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

  const isPersianDoc = doc?.lang?.toLowerCase().split('-')[0] === 'fa';
  const targetLang: TranslationLang = isPersianDoc ? 'en' : 'fa';
  const translateButtonLabel = targetLang === 'fa' ? 'ترجمه به فارسی' : 'ترجمه به انگلیسی';

  const translationQuery = useGetDocumentTranslation(
    documentId,
    {lang: targetLang},
    {
      query: {
        enabled: Boolean(doc),
        refetchInterval: (query) => {
          const res = query.state.data;
          if (res?.status !== 200) return false;
          return res.data.status === 'pending' ? 3000 : false;
        }
      }
    }
  );
  const translation = translationQuery.data?.status === 200 ? translationQuery.data.data : undefined;
  const translateMutation = useTranslateDocument();
  const [translateError, setTranslateError] = useState<ApiError | null>(null);
  const [translateFallbackError, setTranslateFallbackError] = useState<string | null>(null);

  const [viewModeByDoc, setViewModeByDoc] = useState<Record<string, DocumentViewMode>>(() => ({
    [documentId]: readStoredViewMode(documentId)
  }));
  const viewMode: DocumentViewMode = viewModeByDoc[documentId] ?? readStoredViewMode(documentId);

  const setViewMode = useCallback(
    (next: DocumentViewMode) => {
      setViewModeByDoc((prev) => ({...prev, [documentId]: next}));
      writeStoredViewMode(documentId, next);
      setSelectionAnchor(null);
      setMarkAnchor(null);
    },
    [documentId]
  );

  const hasReadyTranslation = translation?.status === 'ready' && Boolean(translation.content);
  const isTranslatedView = viewMode === 'translated' && hasReadyTranslation;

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

  const activeTab: ReaderPanelTab = selectedTab ?? (taskId ? 'task' : 'notes');

  // Apply DOM highlight marks only in the original view (annotations anchor to original text).
  useEffect(() => {
    const root = articleBodyRef.current;
    if (!root || !doc || isTranslatedView) return;
    applyAnnotationMarks(root, annotations);

    if (pendingJumpAnnotationRef.current) {
      const targetId = pendingJumpAnnotationRef.current;
      pendingJumpAnnotationRef.current = null;
      window.requestAnimationFrame(() => {
        scrollToAnnotation(root, targetId);
      });
    }
  }, [annotations, doc, isTranslatedView, settings]);

  // Jump to and flash an annotation requested via `?annotationId=...`.
  useEffect(() => {
    if (!annotationId || !doc || annotationsPending || isTranslatedView) return;
    if (scrolledAnnotationRef.current === annotationId) return;
    const root = articleBodyRef.current;
    if (!root) return;

    const frame = window.requestAnimationFrame(() => {
      if (scrollToAnnotation(root, annotationId)) {
        scrolledAnnotationRef.current = annotationId;
      }
    });
    return () => window.cancelAnimationFrame(frame);
  }, [annotationId, annotations, annotationsPending, doc, isTranslatedView]);

  // Keep the open mark popover synchronized if the annotation is edited.
  const activeMarkAnchor = useMemo<MarkAnchor | null>(() => {
    if (!markAnchor || isTranslatedView) return null;
    const latest = annotations.find((a) => a.id === markAnchor.annotation.id);
    if (!latest) return null;
    return {annotation: latest, rect: markAnchor.rect};
  }, [annotations, isTranslatedView, markAnchor]);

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
      if (isTranslatedView) return;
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
    [annotations, isTranslatedView]
  );

  const handleJumpToAnnotation = useCallback(
    (id: string) => {
      if (isTranslatedView) {
        pendingJumpAnnotationRef.current = id;
        setViewMode('original');
        return;
      }
      const root = articleBodyRef.current;
      if (!root) return;
      scrollToAnnotation(root, id);
    },
    [isTranslatedView, setViewMode]
  );

  const handleTranslate = useCallback(async () => {
    setTranslateError(null);
    setTranslateFallbackError(null);

    const queryKey = getGetDocumentTranslationQueryKey(documentId, {lang: targetLang});
    try {
      const res = await translateMutation.mutateAsync({
        documentId,
        data: {lang: targetLang}
      });
      if (res.status === 202) {
        queryClient.setQueryData(queryKey, {
          status: 200 as const,
          data: res.data,
          headers: res.headers
        });
        // Remember the learner's intent so the view switches automatically once ready.
        setViewMode('translated');
      }
      await queryClient.invalidateQueries({queryKey});
    } catch (err) {
      if (err instanceof ApiError) {
        setTranslateError(err);
      } else {
        setTranslateFallbackError('شروع ترجمه انجام نشد. دوباره تلاش کن.');
      }
    }
  }, [documentId, queryClient, setViewMode, targetLang, translateMutation]);

  const handleHighlight = useCallback(
    (color: HighlightColor) => {
      if (!selectionAnchor || isTranslatedView) return;
      const {selector} = selectionAnchor;
      clearSelection();
      void createAnnotation({kind: 'highlight', color, selector});
    },
    [clearSelection, createAnnotation, isTranslatedView, selectionAnchor]
  );

  const handleCreateNote = useCallback(
    (body: string, color: HighlightColor) => {
      if (!selectionAnchor || isTranslatedView) return;
      const {selector} = selectionAnchor;
      clearSelection();
      void createAnnotation({kind: 'note', color, body, selector});
    },
    [clearSelection, createAnnotation, isTranslatedView, selectionAnchor]
  );

  const handleMarkWeak = useCallback(() => {
    if (!selectionAnchor || isTranslatedView) return;
    const {selector} = selectionAnchor;
    clearSelection();
    void createAnnotation({kind: 'weak', selector});
  }, [clearSelection, createAnnotation, isTranslatedView, selectionAnchor]);

  const handleMarkReread = useCallback(() => {
    if (!selectionAnchor || isTranslatedView) return;
    const {selector} = selectionAnchor;
    clearSelection();
    void createAnnotation({kind: 'reread', selector});
  }, [clearSelection, createAnnotation, isTranslatedView, selectionAnchor]);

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

  const langLabel = formatLangLabel(doc?.lang);
  const isTranslating = translation?.status === 'pending' || translateMutation.isPending;
  const translationProgress =
    translation?.status === 'pending' && typeof translation.progress === 'number' && translation.progress > 0
      ? translation.progress
      : null;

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

      <div className="mx-auto w-full max-w-[1500px] px-4 py-8 sm:px-6 sm:py-10 lg:px-10">
        <div
          className={cn(
            'grid items-start gap-10',
            doc && 'lg:grid-cols-[minmax(0,1fr)_22rem] xl:grid-cols-[minmax(0,1fr)_24rem] xl:gap-12'
          )}
        >
          <main className="min-w-0">
            {documentQuery.isPending && (
              <div className="flex w-full max-w-[var(--reader-max-width)] flex-col gap-5">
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
              <Card className="flex max-w-xl flex-col items-start gap-4 p-6">
                <div className="flex items-center gap-2 text-danger">
                  <AlertCircle className="size-5 shrink-0" />
                  <h1 className="font-bold">
                    {documentQuery.error?.status === 404 ? 'این سند پیدا نشد' : 'دریافت سند انجام نشد'}
                  </h1>
                </div>
                {documentQuery.error && (
                  <p className="text-sm text-ink-soft">{documentQuery.error.message}</p>
                )}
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
              <article className="w-full max-w-[var(--reader-max-width)] [font-family:var(--reader-font)]">
                <header className="mb-8 flex flex-col gap-3 border-b border-[var(--reader-line)] pb-6">
                  <h1 className="text-2xl font-black leading-snug tracking-tight text-[var(--reader-text)] sm:text-3xl">
                    <BidiText>{doc.title}</BidiText>
                  </h1>

                  <div className="flex flex-wrap items-center gap-2.5 text-xs text-[var(--reader-muted)]">
                    <span className="inline-flex items-center gap-1">
                      <Clock className="size-3.5" />
                      حدود {toFaNumber(estimateReadingMinutes(doc.charCount))} دقیقه خواندن
                    </span>

                    {hasReadyTranslation ? (
                      <div
                        role="group"
                        aria-label="نسخه‌ی متن"
                        className="inline-flex items-center gap-0.5 rounded-full border border-[var(--reader-line)] bg-[var(--reader-surface)] p-0.5"
                      >
                        <button
                          type="button"
                          onClick={() => setViewMode('original')}
                          className={cn(
                            'cursor-pointer rounded-full px-3 py-1 text-xs font-bold transition outline-none focus-visible:ring-2 focus-visible:ring-[var(--reader-accent)]/40',
                            !isTranslatedView
                              ? 'bg-[var(--reader-accent-soft)] text-[var(--reader-accent)]'
                              : 'text-[var(--reader-muted)] hover:text-[var(--reader-text)]'
                          )}
                        >
                          متن اصلی
                        </button>
                        <button
                          type="button"
                          onClick={() => setViewMode('translated')}
                          className={cn(
                            'cursor-pointer rounded-full px-3 py-1 text-xs font-bold transition outline-none focus-visible:ring-2 focus-visible:ring-[var(--reader-accent)]/40',
                            isTranslatedView
                              ? 'bg-[var(--reader-accent-soft)] text-[var(--reader-accent)]'
                              : 'text-[var(--reader-muted)] hover:text-[var(--reader-text)]'
                          )}
                        >
                          ترجمه
                        </button>
                      </div>
                    ) : isTranslating ? (
                      <span
                        aria-live="polite"
                        className="inline-flex items-center gap-1.5 rounded-full border border-[var(--reader-accent)]/35 bg-[var(--reader-accent-soft)]/70 px-3 py-1 text-xs font-bold text-[var(--reader-accent)]"
                      >
                        <Loader2 className="size-3.5 animate-spin" />
                        <span>
                          {translationProgress !== null
                            ? `در حال ترجمه… ${toFaNumber(translationProgress)}٪`
                            : 'در حال ترجمه…'}
                        </span>
                      </span>
                    ) : (
                      <button
                        type="button"
                        onClick={() => void handleTranslate()}
                        className="inline-flex cursor-pointer items-center gap-1.5 rounded-full border border-[var(--reader-line)] bg-[var(--reader-surface)] px-3 py-1 text-xs font-bold text-[var(--reader-text)] transition outline-none hover:border-[var(--reader-accent)]/60 hover:text-[var(--reader-accent)] focus-visible:ring-2 focus-visible:ring-[var(--reader-accent)]/40"
                      >
                        <Languages className="size-3.5 text-[var(--reader-accent)]" />
                        {langLabel && (
                          <>
                            <span className="text-[var(--reader-muted)]">{langLabel}</span>
                            <span aria-hidden="true" className="opacity-40">
                              ·
                            </span>
                          </>
                        )}
                        <span>{translateButtonLabel}</span>
                      </button>
                    )}
                  </div>

                  {(translateError || translateFallbackError) && (
                    <div
                      role="alert"
                      className="flex items-start gap-2 rounded-2xl border border-danger/25 bg-danger-soft px-3.5 py-2.5 text-xs leading-relaxed text-danger"
                    >
                      <AlertCircle className="mt-0.5 size-4 shrink-0" />
                      <div className="flex flex-col gap-1">
                        {translateError?.status === 429 ? (
                          <p>
                            سهمیه‌ی رایگان امروزت تمام شده است. می‌توانی در{' '}
                            <Link
                              to="/settings/models"
                              className="font-bold text-[var(--reader-text)] underline underline-offset-4"
                            >
                              تنظیمات مدل‌ها
                            </Link>{' '}
                            کلید شخصی اضافه کنی یا فردا دوباره امتحان کنی.
                          </p>
                        ) : translateError?.status === 409 && translateError.code === 'ai_not_configured' ? (
                          <p>
                            مدل هوش مصنوعی تنظیم نشده است.{' '}
                            <Link
                              to="/settings/models"
                              className="font-bold text-[var(--reader-text)] underline underline-offset-4"
                            >
                              رفتن به تنظیمات مدل‌ها
                            </Link>
                          </p>
                        ) : (
                          <p>
                            <BidiText>{translateError?.message || translateFallbackError || ''}</BidiText>
                          </p>
                        )}
                      </div>
                    </div>
                  )}

                  {translation?.status === 'failed' && !isTranslating && (
                    <div
                      role="alert"
                      className="flex flex-wrap items-center justify-between gap-2 rounded-2xl border border-danger/25 bg-danger-soft px-3.5 py-2.5 text-xs text-danger"
                    >
                      <div className="flex items-start gap-2">
                        <AlertCircle className="mt-0.5 size-4 shrink-0" />
                        <span>
                          {translation.error?.trim() ? (
                            <BidiText>{translation.error.trim()}</BidiText>
                          ) : (
                            'ترجمه‌ی سند انجام نشد. دوباره تلاش کن.'
                          )}
                        </span>
                      </div>
                      <button
                        type="button"
                        onClick={() => void handleTranslate()}
                        className="inline-flex h-7.5 shrink-0 cursor-pointer items-center gap-1.5 rounded-full border border-danger/30 bg-surface px-3 text-xs font-bold text-danger transition hover:bg-danger-soft"
                      >
                        <RefreshCw className="size-3" />
                        تلاش دوباره
                      </button>
                    </div>
                  )}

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

                {/* Keyed by document + view: injected <mark> wrappers replace React-owned text nodes,
                    so switching documents or toggling original/translated must remount the subtree. */}
                <div
                  key={`${doc.id}:${isTranslatedView ? 'translated' : 'original'}`}
                  ref={articleBodyRef}
                  onMouseUp={readCurrentSelection}
                  onTouchEnd={() => window.setTimeout(readCurrentSelection, 10)}
                  onKeyUp={readCurrentSelection}
                  onClick={handleArticleClick}
                  className="reader-article"
                >
                  <MarkdownContent
                    content={isTranslatedView && translation?.content ? translation.content : doc.content}
                    readerMode
                  />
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
              isTranslatedView={isTranslatedView}
              onSwitchToOriginal={() => setViewMode('original')}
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
      </div>

      {selectionAnchor && (
        <SelectionToolbar
          anchor={selectionAnchor}
          annotationsDisabled={isTranslatedView}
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
