import {Check} from 'lucide-react';
import {cn} from 'tailwind-variants';

import type {Assessment, Plan} from '@API/Proxy/types';

import {toFaNumber} from '@utils/number';

const JOURNEY_STEPS = ['منابع', 'تعیین سطح', 'برنامه', 'یادگیری روزانه'] as const;

export type ProjectJourneyProps = {
  hasProcessingSources: boolean;
  assessment?: Assessment;
  plan?: Plan;
};

type StepState = 'done' | 'active' | 'upcoming';

const getJourneyStates = (
  hasProcessingSources: boolean,
  assessment?: Assessment,
  plan?: Plan
): [StepState, StepState, StepState, StepState] => {
  const sourcesDone = !hasProcessingSources;
  const assessmentDone = assessment?.status === 'completed';
  const planReady = plan?.status === 'ready';
  const allStepsDone = planReady && plan.totalSteps > 0 && plan.completedSteps >= plan.totalSteps;

  if (!sourcesDone) {
    return ['active', 'upcoming', 'upcoming', 'upcoming'];
  }
  if (!assessmentDone) {
    return ['done', 'active', 'upcoming', 'upcoming'];
  }
  if (!planReady) {
    return ['done', 'done', 'active', 'upcoming'];
  }
  if (allStepsDone) {
    return ['done', 'done', 'done', 'done'];
  }
  return ['done', 'done', 'done', 'active'];
};

/** Slim horizontal stepper showing where the project is in the learner's journey. */
export const ProjectJourney = ({hasProcessingSources, assessment, plan}: ProjectJourneyProps) => {
  const states = getJourneyStates(hasProcessingSources, assessment, plan);

  return (
    <nav aria-label="مسیر پروژه" className="border-y border-line/70 py-3.5">
      <ol className="flex flex-wrap items-center gap-x-3 gap-y-2 sm:gap-x-5">
        {JOURNEY_STEPS.map((label, index) => {
          const state = states[index];
          const displayLabel = index === 1 && assessment?.mode === 'skipped_beginner' ? 'شروع از صفر' : label;
          return (
            <li key={label} className="flex items-center gap-2">
              <span
                className={cn(
                  'grid size-6 shrink-0 place-items-center rounded-full text-[11px] font-bold transition',
                  state === 'done' && 'bg-ink text-paper',
                  state === 'active' && 'bg-accent text-white',
                  state === 'upcoming' && 'border border-line bg-surface text-ink-soft'
                )}
              >
                {state === 'done' ? <Check className="size-3.5 stroke-[2.5]" /> : toFaNumber(index + 1)}
              </span>
              <span
                className={cn(
                  'text-xs sm:text-sm',
                  state === 'active'
                    ? 'font-bold text-ink'
                    : state === 'done'
                      ? 'font-semibold text-ink/80'
                      : 'text-ink-soft'
                )}
              >
                {displayLabel}
              </span>
              {index < JOURNEY_STEPS.length - 1 && (
                <span aria-hidden="true" className="ms-1 hidden h-px w-6 bg-line sm:inline-block" />
              )}
            </li>
          );
        })}
      </ol>
    </nav>
  );
};
