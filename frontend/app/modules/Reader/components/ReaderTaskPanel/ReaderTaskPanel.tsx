import {useNavigate} from '@tanstack/react-router';
import {Check, CheckCircle2, Loader2} from 'lucide-react';

import type {PlanStep, TaskDetail} from '@API/Proxy/types';
import {StepTasksList} from '@Plan/components/StepTasksList';
import {useToggleTaskDone} from '@Plan/hooks';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {toFaNumber} from '@utils/number';

import {MarkdownContent} from '../MarkdownContent';

export type ReaderTaskPanelProps = {
  task: TaskDetail;
  step?: PlanStep;
};

/**
 * Task companion content rendered inside the «کار امروز» tab of the Reader side panel.
 */
export const ReaderTaskPanel = ({task, step}: ReaderTaskPanelProps) => {
  const navigate = useNavigate();
  const {toggleAsync, isPending} = useToggleTaskDone();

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
    <div className="flex h-full flex-col gap-5">
      <div className="flex flex-col gap-1">
        <span className="text-xs font-bold text-[var(--reader-accent)]">
          قدم {toFaNumber(task.stepPosition)} از {toFaNumber(task.totalSteps)}
        </span>
        <h2 className="text-base font-black leading-snug text-[var(--reader-text)]">
          <BidiText>{task.stepTitle}</BidiText>
        </h2>
      </div>

      {task.focus && (
        <div className="rounded-2xl bg-[var(--reader-bg)]/80 px-4 py-3">
          <span className="mb-1 block text-xs font-bold text-[var(--reader-muted)]">
            به چه چیزهایی دقت کنی
          </span>
          <div className="text-sm [&>*:first-child]:mt-0 [&>*:last-child]:mb-0 [&_li]:text-sm [&_p]:my-2 [&_p]:text-sm">
            <MarkdownContent content={task.focus} readerMode />
          </div>
        </div>
      )}

      {step && step.tasks.length > 1 && (
        <div className="flex flex-col gap-2 border-t border-[var(--reader-line)] pt-4">
          <span className="text-xs font-bold text-[var(--reader-muted)]">کارهای این قدم</span>
          <StepTasksList tasks={step.tasks} currentTaskId={task.id} compact />
        </div>
      )}

      <div className="mt-auto border-t border-[var(--reader-line)] pt-4">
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
            variant="accent"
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
    </div>
  );
};
