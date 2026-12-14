import {Link} from '@tanstack/react-router';
import {CheckCircle2, Loader2, X} from 'lucide-react';
import {type ReactNode, useCallback, useEffect, useMemo, useRef, useState} from 'react';
import {cn} from 'tailwind-variants';

import type {
  Annotation,
  HighlightColor,
  QuestionMode,
  TaskDetail,
  TextSelector,
  TranslationLang
} from '@API/Proxy/types';
import {AiErrorBanner} from '@Practice/components/AiErrorBanner';
import {ENTRY_COPY} from '@Practice/constants';
import {useGenerateCardsBatch} from '@Practice/hooks';

import {ApiError} from '@libs/Http';
import {toFaNumber} from '@utils/number';

import {useAnnotations, useQuestions, useReaderSettings} from '../../hooks';
import type {ReadingTarget} from '../../types';
import {applyAnnotationMarks, scrollToAnnotation, selectorFromRange} from '../../utils/anchoring';
import {buildReaderStyleVars} from '../../utils/themes';
import {AnnotationPopover, type MarkAnchor} from '../AnnotationPopover';
import {MarkdownContent} from '../MarkdownContent';
import {type ReaderPanelTab, type ReaderPrimaryTab, ReaderSidePanel} from '../ReaderSidePanel';
import {type SelectionAnchor, SelectionToolbar} from '../SelectionToolbar';

export type ReadingSurfaceProps = {
  target: ReadingTarget;
  projectId: string;
  content: string;
  /** Key that remounts the Markdown subtree when switching target or view (e.g. original/translated). */
  contentKey: string;
  /** Active translation language when viewing a document translation; null for original text or lessons. */
  translationLang?: TranslationLang | null;
  /** Optional deep-linked annotation ID from `?annotationId=`. */
  initialAnnotationId?: string;
  /** Content rendered above the annotated article inside the main column. */
  header?: ReactNode;
  /** Content rendered below the annotated article inside the main column. */
  footer?: ReactNode;
  /** Optional first tab shown before «یادداشت‌ها» and «پرسش‌ها». */
  primaryTab?: ReaderPrimaryTab;
  /** Default tab when no tab has been explicitly picked by the user. */
  defaultTab?: ReaderPanelTab;
  /** Callback to switch between original (`null`) and translated (`'fa' | 'en'`) view when jumping to a note. */
  onSwitchTranslationView?: (lang: TranslationLang | null) => void;
  /** Optional task for the quick-complete button in the mobile bottom bar. */
  mobileQuickCompleteTask?: TaskDetail;
  /** Extra classes for the `<article>` element. */
  articleClassName?: string;
};

/**
 * Shared study reading surface for documents and lessons.
 * Renders Markdown with reader typography & ruled lines, and owns annotation anchoring,
 * selection toolbar, mark popover, notes/questions side panel, and AI ask dispatch/polling.
 */
export const ReadingSurface = ({
  target,
  projectId,
  content,
  contentKey,
  translationLang = null,
  initialAnnotationId,
  header,
  footer,
  primaryTab,
  defaultTab,
  onSwitchTranslationView,
  mobileQuickCompleteTask,
  articleClassName
}: ReadingSurfaceProps) => {
  const articleBodyRef = useRef<HTMLDivElement>(null);
  const scrolledAnnotationRef = useRef<string | null>(null);
  const pendingJumpAnnotationRef = useRef<string | null>(null);

  const [selectedTab, setSelectedTab] = useState<ReaderPanelTab | null>(null);
  const [mobilePanelOpen, setMobilePanelOpen] = useState(false);
  const [selectionState, setSelectionState] = useState<{
    contentKey: string;
    anchor: SelectionAnchor;
  } | null>(null);
  const [markState, setMarkState] = useState<{contentKey: string; anchor: MarkAnchor} | null>(null);
  const [draftPassage, setDraftPassage] = useState<TextSelector | null>(null);
  const [askFocusCounter, setAskFocusCounter] = useState(0);
  const [askError, setAskError] = useState<string | null>(null);

  const selectionAnchor = selectionState?.contentKey === contentKey ? selectionState.anchor : null;
  const markAnchor = markState?.contentKey === contentKey ? markState.anchor : null;

  const {settings} = useReaderSettings();
  const readerStyle = useMemo(() => buildReaderStyleVars(settings), [settings]);

  const {
    annotations,
    isPending: annotationsPending,
    createAnnotation,
    updateAnnotation,
    deleteAnnotation
  } = useAnnotations(target, projectId);

  const {questions, ask} = useQuestions(target);
  const cardBatch = useGenerateCardsBatch(projectId);

  const activeTab: ReaderPanelTab = selectedTab ?? defaultTab ?? (primaryTab ? 'primary' : 'notes');

  // Render only marks belonging to the active view (original vs matching translation).
  const visibleAnnotations = useMemo(
    () => annotations.filter((ann) => (ann.translationLang ?? null) === translationLang),
    [annotations, translationLang]
  );

  // Apply DOM highlight marks for the active view.
  useEffect(() => {
    const root = articleBodyRef.current;
    if (!root) return;
    applyAnnotationMarks(root, visibleAnnotations);

    if (pendingJumpAnnotationRef.current) {
      const targetId = pendingJumpAnnotationRef.current;
      const isInCurrentView = visibleAnnotations.some((ann) => ann.id === targetId && ann.selector !== null);
      if (isInCurrentView) {
        pendingJumpAnnotationRef.current = null;
        window.requestAnimationFrame(() => {
          scrollToAnnotation(root, targetId);
        });
      }
    }
  }, [contentKey, settings, visibleAnnotations]);

  // Jump to and flash an annotation requested via `?annotationId=...` (switching view if needed).
  useEffect(() => {
    if (!initialAnnotationId || annotationsPending) return;
    const scrollKey = `${contentKey}:${initialAnnotationId}`;
    if (scrolledAnnotationRef.current === scrollKey) return;

    const match = annotations.find((ann) => ann.id === initialAnnotationId);
    if (!match || !match.selector) return;

    const matchLang = match.translationLang ?? null;
    if (matchLang !== translationLang && onSwitchTranslationView) {
      pendingJumpAnnotationRef.current = initialAnnotationId;
      onSwitchTranslationView(matchLang);
      return;
    }

    const root = articleBodyRef.current;
    if (!root) return;

    const frame = window.requestAnimationFrame(() => {
      if (scrollToAnnotation(root, initialAnnotationId)) {
        scrolledAnnotationRef.current = scrollKey;
      }
    });
    return () => window.cancelAnimationFrame(frame);
  }, [
    annotations,
    annotationsPending,
    contentKey,
    initialAnnotationId,
    onSwitchTranslationView,
    translationLang
  ]);

  // Keep the open mark popover synchronized if the annotation is edited.
  const activeMarkAnchor = useMemo<MarkAnchor | null>(() => {
    if (!markAnchor) return null;
    const latest = visibleAnnotations.find((a) => a.id === markAnchor.annotation.id);
    if (!latest) return null;
    return {annotation: latest, rect: markAnchor.rect};
  }, [markAnchor, visibleAnnotations]);

  const clearSelection = useCallback(() => {
    setSelectionState(null);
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

    setMarkState(null);
    setSelectionState({contentKey, anchor: {selector, rect}});
  }, [contentKey]);

  const handleArticleClick = useCallback(
    (event: React.MouseEvent<HTMLDivElement>) => {
      const sel = window.getSelection();
      if (sel && !sel.isCollapsed && sel.toString().trim().length > 0) {
        return;
      }

      const targetEl = event.target as HTMLElement | null;
      const mark = targetEl?.closest<HTMLElement>('mark[data-annotation-id]');
      if (!mark) return;

      const id = mark.dataset.annotationId;
      if (!id) return;

      const found = visibleAnnotations.find((a) => a.id === id);
      if (!found) return;

      setSelectionState(null);
      setMarkState({contentKey, anchor: {annotation: found, rect: mark.getBoundingClientRect()}});
    },
    [contentKey, visibleAnnotations]
  );

  const handleJumpToAnnotation = useCallback(
    (ann: Annotation) => {
      if (!ann.selector) return;
      const annLang = ann.translationLang ?? null;
      if (annLang !== translationLang && onSwitchTranslationView) {
        pendingJumpAnnotationRef.current = ann.id;
        onSwitchTranslationView(annLang);
        return;
      }
      const root = articleBodyRef.current;
      if (!root) return;
      scrollToAnnotation(root, ann.id);
    },
    [onSwitchTranslationView, translationLang]
  );

  const handleHighlight = useCallback(
    (color: HighlightColor) => {
      if (!selectionAnchor) return;
      const {selector} = selectionAnchor;
      clearSelection();
      void createAnnotation({kind: 'highlight', color, selector, translationLang});
    },
    [clearSelection, createAnnotation, selectionAnchor, translationLang]
  );

  const handleCreateNote = useCallback(
    (body: string, color: HighlightColor) => {
      if (!selectionAnchor) return;
      const {selector} = selectionAnchor;
      clearSelection();
      void createAnnotation({kind: 'note', color, body, selector, translationLang});
    },
    [clearSelection, createAnnotation, selectionAnchor, translationLang]
  );

  const handleCreateFreeNote = useCallback(
    (body: string) => {
      void createAnnotation({kind: 'note', body, selector: null, translationLang});
    },
    [createAnnotation, translationLang]
  );

  const handleMarkWeak = useCallback(() => {
    if (!selectionAnchor) return;
    const {selector} = selectionAnchor;
    clearSelection();
    void createAnnotation({kind: 'weak', selector, translationLang});
  }, [clearSelection, createAnnotation, selectionAnchor, translationLang]);

  const handleMarkReread = useCallback(() => {
    if (!selectionAnchor) return;
    const {selector} = selectionAnchor;
    clearSelection();
    void createAnnotation({kind: 'reread', selector, translationLang});
  }, [clearSelection, createAnnotation, selectionAnchor, translationLang]);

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

      try {
        await ask({mode, selector, translationLang});
      } catch (err) {
        setAskError(err instanceof ApiError ? err.message : 'ارسال درخواست انجام نشد. دوباره تلاش کن.');
      }
    },
    [ask, clearSelection, translationLang]
  );

  const handleGenerateCardsFromSelection = useCallback(
    (selector: TextSelector) => {
      clearSelection();
      if (target.kind === 'document') {
        void cardBatch.generate({documentId: target.documentId, selector, count: 3});
      } else {
        void cardBatch.generate({taskId: target.taskId, selector, count: 3});
      }
    },
    [cardBatch, clearSelection, target]
  );

  const handleGenerateCardsFromAnnotation = useCallback(
    (annotationId: string) => {
      void cardBatch.generate({annotationIds: [annotationId]});
    },
    [cardBatch]
  );

  return (
    <div style={readerStyle}>
      <div className="grid items-start gap-10 lg:grid-cols-[minmax(0,1fr)_22rem] xl:grid-cols-[minmax(0,1fr)_24rem] xl:gap-12">
        <main className="flex w-full min-w-0 flex-col gap-8">
          <article
            className={cn(
              'w-full max-w-[var(--reader-max-width)] [font-family:var(--reader-font)]',
              articleClassName
            )}
          >
            {header}

            {/* Keyed by contentKey: injected <mark> wrappers replace React-owned text nodes,
                so switching targets or toggling original/translated must remount the subtree. */}
            <div
              key={contentKey}
              ref={articleBodyRef}
              onMouseUp={readCurrentSelection}
              onTouchEnd={() => window.setTimeout(readCurrentSelection, 10)}
              onKeyUp={readCurrentSelection}
              onClick={handleArticleClick}
              className="reader-article"
            >
              <MarkdownContent content={content} readerMode />
            </div>
          </article>

          {footer}
        </main>

        <ReaderSidePanel
          target={target}
          translationLang={translationLang}
          primaryTab={primaryTab}
          mobileQuickCompleteTask={mobileQuickCompleteTask}
          activeTab={activeTab}
          onTabChange={setSelectedTab}
          mobileOpen={mobilePanelOpen}
          onMobileOpenChange={setMobilePanelOpen}
          annotations={annotations}
          annotationsPending={annotationsPending}
          questionsCount={questions.length}
          onCreateFreeNote={handleCreateFreeNote}
          onJumpToAnnotation={handleJumpToAnnotation}
          onUpdateAnnotation={(id, data) => void updateAnnotation(id, data)}
          onDeleteAnnotation={(id) => void deleteAnnotation(id)}
          onGenerateCardsFromAnnotation={handleGenerateCardsFromAnnotation}
          draftPassage={draftPassage}
          askFocusCounter={askFocusCounter}
          onClearDraftPassage={() => setDraftPassage(null)}
          askError={askError}
          onClearAskError={() => setAskError(null)}
        />
      </div>

      {selectionAnchor && (
        <SelectionToolbar
          anchor={selectionAnchor}
          onHighlight={handleHighlight}
          onCreateNote={handleCreateNote}
          onMarkWeak={handleMarkWeak}
          onMarkReread={handleMarkReread}
          onAsk={(mode, selector) => void handleAskFromToolbar(mode, selector)}
          onGenerateCards={handleGenerateCardsFromSelection}
          onClose={() => setSelectionState(null)}
        />
      )}

      {activeMarkAnchor && (
        <AnnotationPopover
          anchor={activeMarkAnchor}
          onUpdate={(id, data) => void updateAnnotation(id, data)}
          onDelete={(id) => void deleteAnnotation(id)}
          onGenerateCards={handleGenerateCardsFromAnnotation}
          onClose={() => setMarkState(null)}
        />
      )}

      {cardBatch.phase !== 'idle' && (
        <div
          role="status"
          aria-live="polite"
          className="fixed end-4 bottom-20 z-40 w-[min(24rem,calc(100vw-2rem))] lg:bottom-6"
        >
          {cardBatch.phase === 'submitting' || cardBatch.phase === 'pending' ? (
            <div className="flex items-center gap-3 rounded-2xl border border-line bg-surface px-4 py-3 text-sm font-semibold text-ink shadow-xl">
              <Loader2 className="size-4 shrink-0 animate-spin text-accent" />
              <span>{ENTRY_COPY.readerGenerating}</span>
            </div>
          ) : cardBatch.phase === 'ready' && cardBatch.batch ? (
            <div className="flex items-center justify-between gap-3 rounded-2xl border border-emerald-200 bg-surface px-4 py-3 text-sm text-ink shadow-xl">
              <div className="flex items-center gap-2.5">
                <CheckCircle2 className="size-4.5 shrink-0 text-success" />
                <span className="font-bold">
                  {toFaNumber(cardBatch.batch.cards.length)} {ENTRY_COPY.readerGeneratedSuffix}
                </span>
              </div>
              <div className="flex shrink-0 items-center gap-2">
                <Link
                  to="/projects/$projectId/cards"
                  params={{projectId}}
                  className="text-xs font-bold text-accent underline underline-offset-4"
                >
                  {ENTRY_COPY.readerViewCards}
                </Link>
                <button
                  type="button"
                  onClick={cardBatch.reset}
                  aria-label="بستن"
                  className="grid size-6 cursor-pointer place-items-center rounded-full text-ink-soft hover:bg-ink/5 hover:text-ink"
                >
                  <X className="size-3.5" />
                </button>
              </div>
            </div>
          ) : (
            <div className="relative shadow-xl">
              <AiErrorBanner error={cardBatch.error} message={cardBatch.errorMessage} />
              <button
                type="button"
                onClick={cardBatch.reset}
                aria-label="بستن"
                className="absolute top-2.5 end-2.5 grid size-6 cursor-pointer place-items-center rounded-full text-danger/80 hover:bg-danger/10 hover:text-danger"
              >
                <X className="size-3.5" />
              </button>
            </div>
          )}
        </div>
      )}
    </div>
  );
};
