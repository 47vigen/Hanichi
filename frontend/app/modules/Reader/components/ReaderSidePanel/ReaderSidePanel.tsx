import {useNavigate} from '@tanstack/react-router';
import {BookOpen, Check, CheckCircle2, Loader2, MessageSquare, StickyNote, X} from 'lucide-react';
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

import type {Annotation, AnnotationUpdate, PlanStep, TaskDetail, TextSelector} from '@API/Proxy/types';
import {useToggleTaskDone} from '@Plan/hooks';

import {Button} from '@components/ui/Button';
import {toFaNumber} from '@utils/number';

import {ReaderAskTab} from '../ReaderAskTab';
import {ReaderNotesTab} from '../ReaderNotesTab';
import {ReaderTaskPanel} from '../ReaderTaskPanel';

export type ReaderPanelTab = 'task' | 'notes' | 'ask';

export type ReaderSidePanelProps = {
  documentId: string;
  task?: TaskDetail;
  step?: PlanStep;
  activeTab: ReaderPanelTab;
  onTabChange: (tab: ReaderPanelTab) => void;
  mobileOpen: boolean;
  onMobileOpenChange: (open: boolean) => void;
  annotations: Annotation[];
  annotationsPending: boolean;
  isTranslatedView?: boolean;
  onSwitchToOriginal?: () => void;
  questionsCount: number;
  onJumpToAnnotation: (annotationId: string) => void;
  onUpdateAnnotation: (annotationId: string, data: AnnotationUpdate) => void;
  onDeleteAnnotation: (annotationId: string) => void;
  draftPassage: TextSelector | null;
  askFocusCounter: number;
  onClearDraftPassage: () => void;
  askError?: string | null;
  onClearAskError?: () => void;
};

/**
 * Tabbed study companion for the Reader:
 * - Sticky side panel on desktop (lg+)
 * - Bottom bar + slide-up sheet on mobile (<lg)
 */
export const ReaderSidePanel = ({
  documentId,
  task,
  step,
  activeTab,
  onTabChange,
  mobileOpen,
  onMobileOpenChange,
  annotations,
  annotationsPending,
  isTranslatedView,
  onSwitchToOriginal,
  questionsCount,
  onJumpToAnnotation,
  onUpdateAnnotation,
  onDeleteAnnotation,
  draftPassage,
  askFocusCounter,
  onClearDraftPassage,
  askError,
  onClearAskError
}: ReaderSidePanelProps) => {
  const navigate = useNavigate();
  const {toggleAsync, isPending: isCompletingTask} = useToggleTaskDone();

  const resolvedTab: ReaderPanelTab = !task && activeTab === 'task' ? 'notes' : activeTab;

  const handleJump = (annotationId: string) => {
    onJumpToAnnotation(annotationId);
    onMobileOpenChange(false);
  };

  const handleQuickComplete = async () => {
    if (!task) return;
    await toggleAsync({taskId: task.id, done: true, projectId: task.projectId});
    if (task.nextTaskId) {
      await navigate({to: '/tasks/$taskId', params: {taskId: task.nextTaskId}});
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
        {task && (
          <Tab
            id="task"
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
            <BookOpen className="size-3.5 shrink-0" />
            <span>کار امروز</span>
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

      {task && (
        <TabPanel id="task" className="min-h-0 flex-1 overflow-y-auto p-4 outline-none">
          <ReaderTaskPanel task={task} step={step} />
        </TabPanel>
      )}

      <TabPanel id="notes" className="min-h-0 flex-1 overflow-y-auto p-4 outline-none">
        <ReaderNotesTab
          annotations={annotations}
          isPending={annotationsPending}
          isTranslatedView={isTranslatedView}
          onSwitchToOriginal={onSwitchToOriginal}
          onJumpTo={handleJump}
          onUpdate={onUpdateAnnotation}
          onDelete={onDeleteAnnotation}
        />
      </TabPanel>

      <TabPanel id="ask" className="min-h-0 flex-1 overflow-y-auto p-4 outline-none">
        <ReaderAskTab
          documentId={documentId}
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
            {task && (
              <button
                type="button"
                onClick={() => openMobileTab('task')}
                className="inline-flex h-9 cursor-pointer items-center gap-1.5 rounded-full border border-[var(--reader-line)] bg-[var(--reader-surface)] px-3 text-xs font-bold text-[var(--reader-text)]"
              >
                <BookOpen className="size-3.5 text-[var(--reader-accent)]" />
                کار امروز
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

          {task &&
            (task.doneAt ? (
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
        className="fixed inset-0 z-50 flex items-end justify-center bg-black/45 backdrop-blur-[2px] lg:hidden"
      >
        <Modal className="flex max-h-[82dvh] w-full flex-col overflow-hidden rounded-t-3xl border-t border-line bg-surface text-ink shadow-2xl outline-none">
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
                <div className="flex items-center justify-between px-4 pt-3 pb-1">
                  <span className="mx-auto h-1 w-10 rounded-full bg-line" aria-hidden="true" />
                  <AriaButton
                    type="button"
                    onPress={close}
                    aria-label="بستن"
                    className="grid size-8 cursor-pointer place-items-center rounded-full text-ink-soft hover:bg-ink/5 hover:text-ink"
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
