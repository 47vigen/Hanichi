import {Check} from 'lucide-react';
import {useMemo} from 'react';
import {Button as AriaButton, Tooltip, TooltipTrigger} from 'react-aria-components';
import {tv} from 'tailwind-variants';

import type {MemberProgress, MemberStepStatus, StepStatus} from '@API/Proxy/types';

import {BidiText} from '@components/ui/BidiText';
import {Card} from '@components/ui/Card';
import {UserAvatar} from '@components/ui/UserAvatar';
import {formatJalaliDateFa} from '@utils/date';
import {toFaNumber} from '@utils/number';

export type StepStatusMatrixProps = {
  members: MemberProgress[];
};

const STATUS_LABELS: Record<StepStatus, string> = {
  done: 'انجام شده',
  in_progress: 'در حال انجام',
  todo: 'شروع نشده'
};

const cellVariants = tv({
  base: 'grid size-7 cursor-default place-items-center rounded-lg transition outline-none focus-visible:ring-2 focus-visible:ring-accent/50',
  variants: {
    status: {
      done: 'bg-accent text-on-accent',
      in_progress: 'bg-accent/35 text-ink ring-1 ring-inset ring-accent',
      todo: 'bg-line/55 text-ink-soft/60'
    }
  }
});

export const StepStatusMatrix = ({members}: StepStatusMatrixProps) => {
  const columns = useMemo(() => {
    const map = new Map<number, {position: number; title: string}>();
    for (const member of members) {
      for (const step of member.steps) {
        if (!map.has(step.position)) {
          map.set(step.position, {position: step.position, title: step.title});
        }
      }
    }
    return [...map.values()].sort((a, b) => a.position - b.position);
  }, [members]);

  if (columns.length === 0) return null;

  return (
    <Card className="overflow-hidden">
      <div className="flex flex-wrap items-center justify-between gap-3 border-b border-line px-6 py-4">
        <h2 className="text-base font-black text-ink">ماتریس قدم‌ها</h2>
        <div className="flex flex-wrap items-center gap-4 text-xs font-semibold text-ink-soft">
          <span className="inline-flex items-center gap-1.5">
            <span
              className="inline-grid size-4 place-items-center rounded bg-accent text-on-accent"
              aria-hidden="true"
            >
              <Check className="size-2.5 stroke-[3]" />
            </span>
            انجام شده
          </span>
          <span className="inline-flex items-center gap-1.5">
            <span
              className="inline-block size-4 rounded bg-accent/35 ring-1 ring-inset ring-accent"
              aria-hidden="true"
            />
            در حال انجام
          </span>
          <span className="inline-flex items-center gap-1.5">
            <span className="inline-block size-4 rounded bg-line/55" aria-hidden="true" />
            شروع نشده
          </span>
        </div>
      </div>

      <div className="overflow-x-auto">
        <table className="w-full border-collapse text-xs">
          <thead>
            <tr className="border-b border-line bg-paper/60">
              <th
                scope="col"
                className="sticky start-0 z-10 min-w-44 bg-paper/95 py-3 ps-6 pe-4 text-start font-bold text-ink-soft backdrop-blur"
              >
                عضو
              </th>
              {columns.map((col) => (
                <th
                  key={col.position}
                  scope="col"
                  title={`قدم ${toFaNumber(col.position)}: ${col.title}`}
                  className="px-1.5 py-3 text-center font-bold text-ink-soft"
                >
                  {toFaNumber(col.position)}
                </th>
              ))}
            </tr>
          </thead>

          <tbody className="divide-y divide-line">
            {members.map((member) => {
              const stepByPosition = new Map<number, MemberStepStatus>();
              for (const s of member.steps) {
                stepByPosition.set(s.position, s);
              }

              return (
                <tr key={member.userId} className="hover:bg-paper/35">
                  <th
                    scope="row"
                    className="sticky start-0 z-10 bg-surface/95 py-3 ps-6 pe-4 text-start font-semibold text-ink backdrop-blur"
                  >
                    <div className="flex items-center gap-2.5">
                      <UserAvatar avatarKey={member.avatarKey} name={member.name} size="xs" />
                      <span className="max-w-36 truncate">
                        <BidiText>{member.name}</BidiText>
                      </span>
                    </div>
                  </th>

                  {columns.map((col) => {
                    const step = stepByPosition.get(col.position);
                    const status: StepStatus = step?.status ?? 'todo';
                    const stepTitle = step?.title ?? col.title;
                    const completedLabel = step?.completedAt ? formatJalaliDateFa(step.completedAt) : null;
                    const ariaLabel = `${member.name} — قدم ${toFaNumber(col.position)} (${stepTitle}): ${STATUS_LABELS[status]}${completedLabel ? ` در ${completedLabel}` : ''}`;

                    return (
                      <td key={col.position} className="px-1.5 py-2.5 text-center">
                        <div className="inline-flex justify-center">
                          <TooltipTrigger delay={150} closeDelay={0}>
                            <AriaButton
                              type="button"
                              aria-label={ariaLabel}
                              className={cellVariants({status})}
                            >
                              {status === 'done' ? (
                                <Check className="size-3.5 stroke-[3]" aria-hidden="true" />
                              ) : status === 'in_progress' ? (
                                <span className="size-1.5 rounded-full bg-accent" aria-hidden="true" />
                              ) : null}
                            </AriaButton>
                            <Tooltip
                              offset={6}
                              className="z-50 max-w-64 rounded-xl border border-line bg-ink px-3 py-2 text-xs text-paper shadow-lg"
                            >
                              <p className="font-bold">
                                قدم {toFaNumber(col.position)}: <BidiText>{stepTitle}</BidiText>
                              </p>
                              <p className="mt-0.5 text-paper/80">
                                <BidiText>{member.name}</BidiText> · {STATUS_LABELS[status]}
                                {completedLabel ? ` (${completedLabel})` : ''}
                              </p>
                            </Tooltip>
                          </TooltipTrigger>
                        </div>
                      </td>
                    );
                  })}
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </Card>
  );
};
