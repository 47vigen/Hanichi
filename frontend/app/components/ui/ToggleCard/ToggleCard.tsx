import {Check} from 'lucide-react';
import {ToggleButton, type ToggleButtonProps} from 'react-aria-components';
import {cn} from 'tailwind-variants';

export type ToggleCardProps = Omit<ToggleButtonProps, 'className' | 'children'> & {
  label: string;
  hint?: string;
  emoji?: string;
  /** Shows a checkbox-style indicator for multi-select questions. */
  multi?: boolean;
  className?: string;
};

export const ToggleCard = ({label, hint, emoji, multi, className, ...props}: ToggleCardProps) => (
  <ToggleButton
    {...props}
    className={({isSelected}) =>
      cn(
        'group flex w-full cursor-pointer items-center gap-4 rounded-card border-2 px-5 py-4 text-start transition-[transform,border-color,background-color] duration-150 ease-out outline-none',
        'focus-visible:ring-4 focus-visible:ring-accent/30 pressed:scale-[0.98]',
        isSelected
          ? 'border-accent bg-accent-soft/60 shadow-[0_1px_0_rgba(232,89,12,0.12)]'
          : 'border-line bg-surface hover:border-ink/30',
        className
      )
    }
  >
    {({isSelected}) => (
      <>
        {emoji && (
          <span
            aria-hidden
            className={cn(
              'grid size-11 shrink-0 place-items-center rounded-2xl text-2xl transition',
              isSelected ? 'bg-surface' : 'bg-paper'
            )}
          >
            {emoji}
          </span>
        )}
        <span className="flex min-w-0 flex-1 flex-col gap-0.5">
          <span className="text-base font-bold text-ink">{label}</span>
          {hint && <span className="text-sm text-ink-soft">{hint}</span>}
        </span>
        <span
          aria-hidden
          className={cn(
            'grid size-6 shrink-0 place-items-center border-2 transition-colors duration-150',
            multi ? 'rounded-lg' : 'rounded-full',
            isSelected ? 'border-accent bg-accent text-on-accent' : 'border-line bg-paper'
          )}
        >
          {isSelected && <Check className="motion-check-pop size-3.5 stroke-[3]" />}
        </span>
      </>
    )}
  </ToggleButton>
);
