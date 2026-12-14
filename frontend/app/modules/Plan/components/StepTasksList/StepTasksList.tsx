import {Link} from '@tanstack/react-router';
import {Check} from 'lucide-react';
import {cn} from 'tailwind-variants';

import type {PlanTask} from '@API/Proxy/types';
import {TASK_KIND_META} from '@Plan/constants';

import {BidiText} from '@components/ui/BidiText';
import {toFaNumber} from '@utils/number';

import {TaskKindIcon} from '../TaskKindIcon';

export type StepTasksListProps = {
  tasks: PlanTask[];
  currentTaskId: string;
  compact?: boolean;
};

/** Lists all tasks of a step with their completion state, highlighting the active task. */
export const StepTasksList = ({tasks, currentTaskId, compact = false}: StepTasksListProps) => {
  const ordered = [...tasks].sort((a, b) => a.position - b.position);

  return (
    <ol className="flex flex-col gap-1.5">
      {ordered.map((task) => {
        const isCurrent = task.id === currentTaskId;
        const isDone = Boolean(task.doneAt);
        const kindLabel = TASK_KIND_META[task.kind]?.label || task.kind;

        return (
          <li key={task.id}>
            <Link
              to="/tasks/$taskId"
              params={{taskId: task.id}}
              aria-current={isCurrent ? 'page' : undefined}
              className={cn(
                'flex items-start gap-2.5 rounded-2xl transition outline-none focus-visible:ring-4 focus-visible:ring-accent/30',
                compact ? 'px-3 py-2 text-xs' : 'px-3.5 py-2.5 text-sm',
                isCurrent
                  ? 'bg-ink/[0.07] font-bold text-ink'
                  : 'text-ink-soft hover:bg-ink/[0.04] hover:text-ink'
              )}
            >
              <span
                className={cn(
                  'mt-0.5 grid size-5 shrink-0 place-items-center rounded-full border text-[10px]',
                  isDone
                    ? 'border-emerald-600 bg-emerald-600 text-white'
                    : isCurrent
                      ? 'border-accent bg-accent-soft text-accent'
                      : 'border-line bg-surface text-ink-soft'
                )}
              >
                {isDone ? (
                  <Check className="size-3 stroke-[3]" />
                ) : (
                  <TaskKindIcon kind={task.kind} className="size-3" />
                )}
              </span>

              <div className="min-w-0 flex-1">
                <p
                  className={cn(
                    'leading-snug',
                    isDone && !isCurrent && 'line-through decoration-ink-soft/40 opacity-75'
                  )}
                >
                  <BidiText>{task.title}</BidiText>
                </p>
                <span className="mt-0.5 block text-[11px] font-medium text-ink-soft">
                  {kindLabel} · {toFaNumber(task.minutes)} دقیقه
                </span>
              </div>
            </Link>
          </li>
        );
      })}
    </ol>
  );
};
