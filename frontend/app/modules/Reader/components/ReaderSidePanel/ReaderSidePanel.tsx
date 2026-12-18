import {useNavigate} from '@tanstack/react-router';
import {BookOpen, Check, CheckCircle2, Loader2, MessageSquare, StickyNote, X} from 'lucide-react';
import type {ReactNode} from 'react';
import {
  Button as AriaButton,
  Dialog,
  Modal,
  ModalOverlay,
  Tab,
  TabList,
  TabPanel,
  Tabs
} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import type {Annotation, AnnotationUpdate, TaskDetail, TextSelector, TranslationLang} from '@API/Proxy/types';
import {useToggleTaskDone} from '@Plan/hooks';

import {Button} from '@components/ui/Button';
import {toFaNumber} from '@utils/number';

import type {ReadingTarget} from '../../types';
import {ReaderAskTab} from '../ReaderAskTab';
import {ReaderNotesTab} from '../ReaderNotesTab';

export type ReaderPanelTab = 'primary' | 'notes' | 'ask';

export type ReaderPrimaryTab = {
  label: string;
  icon?: ReactNode;
  content: ReactNode;
};

export type ReaderSidePanelProps = {
  target: ReadingTarget;
  translationLang?: TranslationLang | null;
  primaryTab?: ReaderPrimaryTab;
  mobileQuickCompleteTask?: TaskDetail;
  activeTab: ReaderPanelTab;
  onTabChange: (tab: ReaderPanelTab) => void;
  mobileOpen: boolean;
  onMobileOpenChange: (open: boolean) => void;
  annotations: Annotation[];
  annotationsPending: boolean;
  questionsCount: number;
  onCreateFreeNote: (body: string) => void;
  onJumpToAnnotation: (annotation: Annotation) => void;
  onUpdateAnnotation: (annotationId: string, data: AnnotationUpdate) => void;
  onDeleteAnnotation: (annotationId: string) => void;
  onGenerateCardsFromAnnotation?: (annotationId: string) => void;
  draftPassage: TextSelector | null;
  askFocusCounter: number;
  onClearDraftPassage: () => void;
  askError?: string | null;
  onClearAskError?: () => void;
};

/**
 * Tabbed study companion for documents and lessons:
 * - Sticky side panel on desktop (lg+)
 * - Bottom bar + slide-up sheet on mobile (<lg)
 */
export const ReaderSidePanel = ({
  target,
  translationLang = null,
  primaryTab,
  mobileQuickCompleteTask,
  activeTab,
  onTabChange,
  mobileOpen,
  onMobileOpenChange,
  annotations,
  annotationsPending,
  questionsCount,
  onCreateFreeNote,
  onJumpToAnnotation,
  onUpdateAnnotation,
  onDeleteAnnotation,
  onGenerateCardsFromAnnotation,
  draftPassage,
  askFocusCounter,
  onClearDraftPassage,
  askError,
  onClearAskError
}: ReaderSidePanelProps) => {
  const navigate = useNavigate();
  const {toggleAsync, isPending: isCompletingTask} = useToggleTaskDone();

  const resolvedTab: ReaderPanelTab = !primaryTab && activeTab === 'primary' ? 'notes' : activeTab;

  const handleJump = (annotation: Annotation) => {
    onJumpToAnnotation(annotation);
    onMobileOpenChange(false);
  };

  const handleQuickComplete = async () => {
    if (!mobileQuickCompleteTask) return;
    await toggleAsync({
      taskId: mobileQuickCompleteTask.id,
      done: true,
      projectId: mobileQuickCompleteTask.projectId
    });
    if (mobileQuickCompleteTask.nextTaskId) {
      await navigate({to: '/tasks/$taskId', params: {taskId: mobileQuickCompleteTask.nextTaskId}});
    } else {
      await navigate({to: '/'});
    }
  };

  const tabContent = (
    <Tabs
      selectedKey={resolvedTab}
      onSelectionChange={(key) => onTabChange(key as ReaderPanelTab)}
      className="flex min-h-0 flex-1 flex-col"
    >
      <TabList
        aria-label="پنل مطالعه"
        className="flex shrink-0 items-center gap-1 border-b border-[var(--reader-line)] px-3 py-2.5"
      >
        {primaryTab && (
          <Tab
            id="primary"
            className={({isSelected, isFocusVisible}) =>
              cn(
                'inline-flex flex-1 cursor-pointer items-center justify-center gap-1.5 rounded-full px-2.5 py-1.5 text-xs font-bold transition outline-none',
                isSelected
                  ? 'bg-[var(--reader-accent-soft)] text-[var(--reader-accent)]'
                  : 'text-[var(--reader-muted)] hover:text-[var(--reader-text)]',
                isFocusVisible && 'ring-2 ring-[var(--reader-accent)]/40'
              )
            }
          >
            {primaryTab.icon ?? <BookOpen className="size-3.5 shrink-0" />}
            <span>{primaryTab.label}</span>
          </Tab>
        )}

        <Tab
          id="notes"
          className={({isSelected, isFocusVisible}) =>
            cn(
              'inline-flex flex-1 cursor-pointer items-center justify-center gap-1.5 rounded-full px-2.5 py-1.5 text-xs font-bold transition outline-none',
              isSelected
                ? 'bg-[var(--reader-accent-soft)] text-[var(--reader-accent)]'
                : 'text-[var(--reader-muted)] hover:text-[var(--reader-text)]',
              isFocusVisible && 'ring-2 ring-[var(--reader-accent)]/40'
            )
          }
        >
          <StickyNote className="size-3.5 shrink-0" />
          <span>یادداشت‌ها</span>
          {annotations.length > 0 && (
            <span className="text-[10px] opacity-75">{toFaNumber(annotations.length)}</span>
          )}
        </Tab>

        <Tab
          id="ask"
          className={({isSelected, isFocusVisible}) =>
            cn(
              'inline-flex flex-1 cursor-pointer items-center justify-center gap-1.5 rounded-full px-2.5 py-1.5 text-xs font-bold transition outline-none',
              isSelected
                ? 'bg-[var(--reader-accent-soft)] text-[var(--reader-accent)]'
                : 'text-[var(--reader-muted)] hover:text-[var(--reader-text)]',
              isFocusVisible && 'ring-2 ring-[var(--reader-accent)]/40'
            )
          }
        >
          <MessageSquare className="size-3.5 shrink-0" />
          <span>پرسش‌ها</span>
          {questionsCount > 0 && <span className="text-[10px] opacity-75">{toFaNumber(questionsCount)}</span>}
        </Tab>
      </TabList>

      {primaryTab && (
        <TabPanel id="primary" className="min-h-0 flex-1 overflow-y-auto p-4 outline-none">
          {primaryTab.content}
        </TabPanel>
      )}

      <TabPanel id="notes" className="min-h-0 flex-1 overflow-y-auto p-4 outline-none">
        <ReaderNotesTab
          annotations={annotations}
          isPending={annotationsPending}
          onCreateFreeNote={onCreateFreeNote}
          onJumpTo={handleJump}
          onUpdate={onUpdateAnnotation}
          onDelete={onDeleteAnnotation}
          onGenerateCards={onGenerateCardsFromAnnotation}
        />
      </TabPanel>

      <TabPanel id="ask" className="min-h-0 flex-1 overflow-y-auto p-4 outline-none">
        <ReaderAskTab
          target={target}
          translationLang={translationLang}
          draftPassage={draftPassage}
          focusCounter={askFocusCounter}
          onClearDraftPassage={onClearDraftPassage}
          externalError={askError}
          onClearExternalError={onClearAskError}
        />
      </TabPanel>
    </Tabs>
  );

  const openMobileTab = (tab: ReaderPanelTab) => {
    onTabChange(tab);
    onMobileOpenChange(true);
  };

  return (
    <>
      {/* Desktop sticky side panel */}
      <aside className="sticky top-20 hidden max-h-[calc(100dvh-6rem)] w-full flex-col self-start overflow-hidden rounded-card border border-[var(--reader-line)] bg-[var(--reader-surface)] text-[var(--reader-text)] lg:flex">
        {tabContent}
      </aside>

      {/* Mobile bottom bar */}
      <div className="fixed inset-x-0 bottom-0 z-20 border-t border-[var(--reader-line)] bg-[var(--reader-bg-translucent)] backdrop-blur lg:hidden">
        <div className="mx-auto flex max-w-2xl items-center justify-between gap-2 px-4 py-2.5">
          <div className="flex items-center gap-1.5">
            {primaryTab && (
              <button
                type="button"
                onClick={() => openMobileTab('primary')}
                className="inline-flex h-9 cursor-pointer items-center gap-1.5 rounded-full border border-[var(--reader-line)] bg-[var(--reader-surface)] px-3 text-xs font-bold text-[var(--reader-text)]"
              >
                <span className="text-[var(--reader-accent)]">
                  {primaryTab.icon ?? <BookOpen className="size-3.5" />}
                </span>
                {primaryTab.label}
              </button>
            )}
            <button
              type="button"
              onClick={() => openMobileTab('notes')}
              className="inline-flex h-9 cursor-pointer items-center gap-1.5 rounded-full border border-[var(--reader-line)] bg-[var(--reader-surface)] px-3 text-xs font-bold text-[var(--reader-text)]"
            >
              <StickyNote className="size-3.5 text-[var(--reader-accent)]" />
              یادداشت‌ها
              {annotations.length > 0 && (
                <span className="text-[10px] text-[var(--reader-muted)]">
                  {toFaNumber(annotations.length)}
                </span>
              )}
            </button>
            <button
              type="button"
              onClick={() => openMobileTab('ask')}
              className="inline-flex h-9 cursor-pointer items-center gap-1.5 rounded-full border border-[var(--reader-line)] bg-[var(--reader-surface)] px-3 text-xs font-bold text-[var(--reader-text)]"
            >
              <MessageSquare className="size-3.5 text-[var(--reader-accent)]" />
              پرسش‌ها
            </button>
          </div>

          {mobileQuickCompleteTask &&
            (mobileQuickCompleteTask.doneAt ? (
              <span className="inline-flex h-9 shrink-0 items-center gap-1 rounded-full bg-success-soft px-3 text-xs font-bold text-success">
                <CheckCircle2 className="size-3.5" />
                خوانده شد
              </span>
            ) : (
              <Button
                type="button"
                variant="accent"
                size="sm"
                isDisabled={isCompletingTask}
                onPress={() => void handleQuickComplete()}
                className="shrink-0"
              >
                {isCompletingTask ? (
                  <Loader2 className="size-3.5 animate-spin" />
                ) : (
                  <Check className="size-3.5" />
                )}
                خوندم
              </Button>
            ))}
        </div>
      </div>

      {/* Mobile bottom sheet */}
      <ModalOverlay
        isOpen={mobileOpen}
        onOpenChange={onMobileOpenChange}
        isDismissable
        className="motion-overlay fixed inset-0 z-50 flex items-end justify-center bg-black/50 p-0 backdrop-blur-[2px] lg:hidden"
      >
        <Modal className="motion-sheet flex max-h-[88dvh] w-full flex-col overflow-hidden rounded-t-3xl border-t border-line bg-surface pb-[env(safe-area-inset-bottom)] text-ink shadow-2xl outline-none">
          <Dialog aria-label="پنل مطالعه" className="flex min-h-0 flex-1 flex-col outline-none">
            {({close}) => (
              <div
                className="flex min-h-0 flex-1 flex-col"
                style={
                  {
                    '--reader-bg': 'var(--color-paper)',
                    '--reader-surface': 'var(--color-surface)',
                    '--reader-text': 'var(--color-ink)',
                    '--reader-muted': 'var(--color-ink-soft)',
                    '--reader-line': 'var(--color-line)',
                    '--reader-accent': 'var(--color-accent)',
                    '--reader-accent-soft': 'var(--color-accent-soft)'
                  } as React.CSSProperties
                }
              >
                <div className="flex shrink-0 justify-center pt-2.5 pb-1" aria-hidden="true">
                  <span className="h-1 w-10 rounded-full bg-line" />
                </div>
                <div className="flex shrink-0 items-center justify-between gap-4 px-5 pt-1 pb-2">
                  <span className="text-base font-bold text-ink">پنل مطالعه</span>
                  <AriaButton
                    type="button"
                    onPress={close}
                    aria-label="بستن"
                    className="grid size-9 shrink-0 cursor-pointer place-items-center rounded-full text-ink-soft transition-colors outline-none hover:bg-ink/5 pressed:scale-95 hover:text-ink focus-visible:ring-4 focus-visible:ring-accent/30"
                  >
                    <X className="size-4" />
                  </AriaButton>
                </div>
                {tabContent}
              </div>
            )}
          </Dialog>
        </Modal>
      </ModalOverlay>
    </>
  );
};
