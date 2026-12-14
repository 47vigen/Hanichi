import {useNavigate} from '@tanstack/react-router';
import {Check, CheckCircle2, ChevronUp, Loader2} from 'lucide-react';
import {useState} from 'react';
import {cn} from 'tailwind-variants';

import type {PlanStep, TaskDetail} from '@API/Proxy/types';
import {StepTasksList} from '@Plan/components/StepTasksList';
import {useToggleTaskDone} from '@Plan/hooks';

import {Button} from '@components/ui/Button';
import {toFaNumber} from '@utils/number';

import {MarkdownContent} from '../MarkdownContent';

export type ReaderTaskPanelProps = {
  task: TaskDetail;
  step?: PlanStep;
};

/**
 * Task companion for the Reader when opened from a `read` task:
 * sticky side panel on desktop (lg+), sticky bottom bar on mobile.
 */
export const ReaderTaskPanel = ({task, step}: ReaderTaskPanelProps) => {
  const navigate = useNavigate();
  const {toggleAsync, isPending} = useToggleTaskDone();
  const [mobileExpanded, setMobileExpanded] = useState(false);

  const isDone = Boolean(task.doneAt);

  const handleComplete = async () => {
    await toggleAsync({taskId: task.id, done: true, projectId: task.projectId});
    if (task.nextTaskId) {
      await navigate({to: '/tasks/$taskId', params: {taskId: task.nextTaskId}});
    } else {
      await navigate({to: '/'});
    }
  };

  return (
    <>
      {/* Desktop sticky side panel */}
      <aside className="sticky top-20 hidden max-h-[calc(100dvh-6rem)] w-80 shrink-0 flex-col gap-5 self-start overflow-y-auto rounded-card border border-line bg-surface p-5 lg:flex">
        <div className="flex flex-col gap-1">
          <span className="text-xs font-bold text-accent">
            قدم {toFaNumber(task.stepPosition)} از {toFaNumber(task.totalSteps)}
          </span>
          <h2 dir="auto" className="text-base font-black leading-snug text-ink">
            {task.stepTitle}
          </h2>
        </div>

        {task.focus && (
          <div className="rounded-2xl bg-paper/80 px-4 py-3">
            <span className="mb-1 block text-xs font-bold text-ink-soft">به چه چیزهایی دقت کنی</span>
            <div className="text-sm [&>*:first-child]:mt-0 [&>*:last-child]:mb-0 [&_li]:text-sm [&_p]:my-2 [&_p]:text-sm">
              <MarkdownContent content={task.focus} />
            </div>
          </div>
        )}

        {step && step.tasks.length > 1 && (
          <div className="flex flex-col gap-2 border-t border-line pt-4">
            <span className="text-xs font-bold text-ink-soft">کارهای این قدم</span>
            <StepTasksList tasks={step.tasks} currentTaskId={task.id} compact />
          </div>
        )}

        <div className="mt-auto border-t border-line pt-4">
          {isDone ? (
            <div className="flex flex-col gap-2">
              <span className="inline-flex h-11 w-full items-center justify-center gap-2 rounded-full bg-emerald-100 px-4 text-sm font-bold text-emerald-800">
                <CheckCircle2 className="size-4" />
                خوانده شد
              </span>
              {task.nextTaskId && (
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  block
                  onPress={() => void navigate({to: '/tasks/$taskId', params: {taskId: task.nextTaskId!}})}
                >
                  کار بعدی
                </Button>
              )}
            </div>
          ) : (
            <Button
              type="button"
              variant="primary"
              size="md"
              block
              isDisabled={isPending}
              onPress={() => void handleComplete()}
            >
              {isPending ? <Loader2 className="size-4 animate-spin" /> : <Check className="size-4" />}
              این بخش رو خوندم
            </Button>
          )}
        </div>
      </aside>

      {/* Mobile sticky bottom bar */}
      <div className="fixed inset-x-0 bottom-0 z-20 border-t border-line bg-surface/95 backdrop-blur lg:hidden">
        {mobileExpanded && (
          <div className="max-h-[55dvh] space-y-4 overflow-y-auto border-b border-line px-4 py-4">
            {task.focus && (
              <div className="rounded-2xl bg-paper/80 px-4 py-3">
                <span className="mb-1 block text-xs font-bold text-ink-soft">به چه چیزهایی دقت کنی</span>
                <div className="text-sm [&>*:first-child]:mt-0 [&>*:last-child]:mb-0 [&_li]:text-sm [&_p]:my-2 [&_p]:text-sm">
                  <MarkdownContent content={task.focus} />
                </div>
              </div>
            )}
            {step && step.tasks.length > 1 && (
              <div className="flex flex-col gap-2">
                <span className="text-xs font-bold text-ink-soft">کارهای این قدم</span>
                <StepTasksList tasks={step.tasks} currentTaskId={task.id} compact />
              </div>
            )}
          </div>
        )}

        <div className="mx-auto flex max-w-2xl items-center justify-between gap-3 px-4 py-3">
          <button
            type="button"
            onClick={() => setMobileExpanded((prev) => !prev)}
            aria-expanded={mobileExpanded}
            className="flex min-w-0 flex-1 cursor-pointer items-center gap-2 text-start outline-none"
          >
            <ChevronUp
              className={cn(
                'size-4 shrink-0 text-ink-soft transition-transform duration-200',
                mobileExpanded && 'rotate-180'
              )}
            />
            <div className="min-w-0">
              <p className="text-[11px] font-bold text-accent">
                قدم {toFaNumber(task.stepPosition)} از {toFaNumber(task.totalSteps)}
              </p>
              <p dir="auto" className="truncate text-sm font-bold text-ink">
                {task.stepTitle}
              </p>
            </div>
          </button>

          {isDone ? (
            <span className="inline-flex h-10 shrink-0 items-center gap-1.5 rounded-full bg-emerald-100 px-4 text-xs font-bold text-emerald-800">
              <CheckCircle2 className="size-4" />
              خوانده شد
            </span>
          ) : (
            <Button
              type="button"
              variant="primary"
              size="sm"
              isDisabled={isPending}
              onPress={() => void handleComplete()}
              className="shrink-0"
            >
              {isPending ? <Loader2 className="size-4 animate-spin" /> : <Check className="size-4" />}
              این بخش رو خوندم
            </Button>
          )}
        </div>
      </div>
    </>
  );
};
