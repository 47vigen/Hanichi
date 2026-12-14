import {cva, type VariantProps} from 'class-variance-authority';
import {
  ProgressBar as AriaProgressBar,
  Label,
  type ProgressBarProps as AriaProgressBarProps
} from 'react-aria-components';

import {cn} from '@utils/style';

const trackVariants = cva('w-full overflow-hidden rounded-full bg-line/80', {
  variants: {
    size: {
      xs: 'h-1.5',
      sm: 'h-2',
      md: 'h-2.5'
    }
  },
  defaultVariants: {size: 'sm'}
});

const fillVariants = cva('h-full rounded-full transition-[width] duration-300 ease-out', {
  variants: {
    tone: {
      accent: 'bg-accent',
      ink: 'bg-ink',
      danger: 'bg-danger'
    }
  },
  defaultVariants: {tone: 'accent'}
});

export type ProgressBarProps = Omit<AriaProgressBarProps, 'className' | 'children'> &
  VariantProps<typeof trackVariants> &
  VariantProps<typeof fillVariants> & {
    label?: string;
    valueLabel?: string;
    className?: string;
  };

export const ProgressBar = ({label, valueLabel, size, tone, className, ...props}: ProgressBarProps) => (
  <AriaProgressBar {...props} className={cn('flex w-full flex-col gap-1.5', className)}>
    {({percentage}) => (
      <>
        {(label || valueLabel) && (
          <div className="flex items-center justify-between gap-2 text-xs font-medium text-ink-soft">
            {label ? <Label>{label}</Label> : <span />}
            {valueLabel && <span>{valueLabel}</span>}
          </div>
        )}
        <div className={trackVariants({size})}>
          <div
            className={fillVariants({tone})}
            style={{width: `${Math.max(0, Math.min(100, percentage ?? 0))}%`}}
          />
        </div>
      </>
    )}
  </AriaProgressBar>
);
