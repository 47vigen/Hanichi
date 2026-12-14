import {type ReactNode, useCallback, useEffect, useMemo, useRef, useState} from 'react';
import {cn} from 'tailwind-variants';

import type {HighlightColor, QuestionMode, TaskDetail, TextSelector} from '@API/Proxy/types';

import {ApiError} from '@libs/Http';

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
  /** Disable creating/rendering annotations (e.g. in translated document view). */
  annotationsDisabled?: boolean;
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
  /** Callback to switch back to the annotatable view (used in translated document mode). */
  onSwitchToAnnotatableView?: () => void;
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
  annotationsDisabled = false,
  initialAnnotationId,
  header,
  footer,
  primaryTab,
  defaultTab,
  onSwitchToAnnotatableView,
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

  const activeTab: ReaderPanelTab = selectedTab ?? defaultTab ?? (primaryTab ? 'primary' : 'notes');

  // Apply DOM highlight marks when annotations are enabled.
  useEffect(() => {
    const root = articleBodyRef.current;
    if (!root || annotationsDisabled) return;
    applyAnnotationMarks(root, annotations);

    if (pendingJumpAnnotationRef.current) {
      const targetId = pendingJumpAnnotationRef.current;
      pendingJumpAnnotationRef.current = null;
      window.requestAnimationFrame(() => {
        scrollToAnnotation(root, targetId);
      });
    }
  }, [annotations, annotationsDisabled, contentKey, settings]);

  // Jump to and flash an annotation requested via `?annotationId=...`.
  useEffect(() => {
    if (!initialAnnotationId || annotationsPending || annotationsDisabled) return;
    const scrollKey = `${contentKey}:${initialAnnotationId}`;
    if (scrolledAnnotationRef.current === scrollKey) return;
    const root = articleBodyRef.current;
    if (!root) return;

    const frame = window.requestAnimationFrame(() => {
      if (scrollToAnnotation(root, initialAnnotationId)) {
        scrolledAnnotationRef.current = scrollKey;
      }
    });
    return () => window.cancelAnimationFrame(frame);
  }, [annotations, annotationsDisabled, annotationsPending, contentKey, initialAnnotationId]);

  // Keep the open mark popover synchronized if the annotation is edited.
  const activeMarkAnchor = useMemo<MarkAnchor | null>(() => {
    if (!markAnchor || annotationsDisabled) return null;
    const latest = annotations.find((a) => a.id === markAnchor.annotation.id);
    if (!latest) return null;
    return {annotation: latest, rect: markAnchor.rect};
  }, [annotations, annotationsDisabled, markAnchor]);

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
      if (annotationsDisabled) return;
      const sel = window.getSelection();
      if (sel && !sel.isCollapsed && sel.toString().trim().length > 0) {
        return;
      }

      const targetEl = event.target as HTMLElement | null;
      const mark = targetEl?.closest<HTMLElement>('mark[data-annotation-id]');
      if (!mark) return;

      const id = mark.dataset.annotationId;
      if (!id) return;

      const found = annotations.find((a) => a.id === id);
      if (!found) return;

      setSelectionState(null);
      setMarkState({contentKey, anchor: {annotation: found, rect: mark.getBoundingClientRect()}});
    },
    [annotations, annotationsDisabled, contentKey]
  );

  const handleJumpToAnnotation = useCallback(
    (id: string) => {
      if (annotationsDisabled && onSwitchToAnnotatableView) {
        pendingJumpAnnotationRef.current = id;
        onSwitchToAnnotatableView();
        return;
      }
      const root = articleBodyRef.current;
      if (!root) return;
      scrollToAnnotation(root, id);
    },
    [annotationsDisabled, onSwitchToAnnotatableView]
  );

  const handleHighlight = useCallback(
    (color: HighlightColor) => {
      if (!selectionAnchor || annotationsDisabled) return;
      const {selector} = selectionAnchor;
      clearSelection();
      void createAnnotation({kind: 'highlight', color, selector});
    },
    [annotationsDisabled, clearSelection, createAnnotation, selectionAnchor]
  );

  const handleCreateNote = useCallback(
    (body: string, color: HighlightColor) => {
      if (!selectionAnchor || annotationsDisabled) return;
      const {selector} = selectionAnchor;
      clearSelection();
      void createAnnotation({kind: 'note', color, body, selector});
    },
    [annotationsDisabled, clearSelection, createAnnotation, selectionAnchor]
  );

  const handleMarkWeak = useCallback(() => {
    if (!selectionAnchor || annotationsDisabled) return;
    const {selector} = selectionAnchor;
    clearSelection();
    void createAnnotation({kind: 'weak', selector});
  }, [annotationsDisabled, clearSelection, createAnnotation, selectionAnchor]);

  const handleMarkReread = useCallback(() => {
    if (!selectionAnchor || annotationsDisabled) return;
    const {selector} = selectionAnchor;
    clearSelection();
    void createAnnotation({kind: 'reread', selector});
  }, [annotationsDisabled, clearSelection, createAnnotation, selectionAnchor]);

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
        await ask({mode, selector});
      } catch (err) {
        setAskError(err instanceof ApiError ? err.message : 'ارسال درخواست انجام نشد. دوباره تلاش کن.');
      }
    },
    [ask, clearSelection]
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
          primaryTab={primaryTab}
          mobileQuickCompleteTask={mobileQuickCompleteTask}
          activeTab={activeTab}
          onTabChange={setSelectedTab}
          mobileOpen={mobilePanelOpen}
          onMobileOpenChange={setMobilePanelOpen}
          annotations={annotations}
          annotationsPending={annotationsPending}
          isTranslatedView={annotationsDisabled}
          onSwitchToOriginal={onSwitchToAnnotatableView}
          questionsCount={questions.length}
          onJumpToAnnotation={handleJumpToAnnotation}
          onUpdateAnnotation={(id, data) => void updateAnnotation(id, data)}
          onDeleteAnnotation={(id) => void deleteAnnotation(id)}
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
          annotationsDisabled={annotationsDisabled}
          onHighlight={handleHighlight}
          onCreateNote={handleCreateNote}
          onMarkWeak={handleMarkWeak}
          onMarkReread={handleMarkReread}
          onAsk={(mode, selector) => void handleAskFromToolbar(mode, selector)}
          onClose={() => setSelectionState(null)}
        />
      )}

      {activeMarkAnchor && (
        <AnnotationPopover
          anchor={activeMarkAnchor}
          onUpdate={(id, data) => void updateAnnotation(id, data)}
          onDelete={(id) => void deleteAnnotation(id)}
          onClose={() => setMarkState(null)}
        />
      )}
    </div>
  );
};
