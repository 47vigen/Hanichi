import {cva, type VariantProps} from 'class-variance-authority';
import {X} from 'lucide-react';
import type {ReactNode} from 'react';
import {Button as AriaButton} from 'react-aria-components';

import {cn} from '@utils/style';

const chipVariants = cva(
  'inline-flex items-center gap-1.5 rounded-full border text-sm font-semibold transition outline-none',
  {
    variants: {
      variant: {
        solid: 'border-ink bg-ink text-paper px-3.5 py-1.5',
        subtle:
          'border-line bg-surface text-ink px-3.5 py-1.5 hover:border-ink/40 focus-visible:ring-4 focus-visible:ring-accent/30',
        selected:
          'border-accent bg-accent-soft text-accent px-3.5 py-1.5 focus-visible:ring-4 focus-visible:ring-accent/30'
      }
    },
    defaultVariants: {variant: 'subtle'}
  }
);

export type ChipProps = VariantProps<typeof chipVariants> & {
  children: ReactNode;
  onPress?: () => void;
  onRemove?: () => void;
  removeLabel?: string;
  isDisabled?: boolean;
  className?: string;
};

export const Chip = ({
  children,
  variant,
  onPress,
  onRemove,
  removeLabel = 'حذف',
  isDisabled,
  className
}: ChipProps) => {
  if (onPress && !onRemove) {
    return (
      <AriaButton
        type="button"
        onPress={onPress}
        isDisabled={isDisabled}
        className={cn(chipVariants({variant}), 'cursor-pointer disabled:opacity-50', className)}
      >
        {children}
      </AriaButton>
    );
  }

  return (
    <span className={cn(chipVariants({variant}), className)}>
      <span>{children}</span>
      {onRemove && (
        <AriaButton
          type="button"
          onPress={onRemove}
          isDisabled={isDisabled}
          aria-label={removeLabel}
          className="-me-1 grid size-5 cursor-pointer place-items-center rounded-full opacity-75 transition outline-none hover:bg-black/10 hover:opacity-100 focus-visible:ring-2 focus-visible:ring-accent/50"
        >
          <X className="size-3.5" />
        </AriaButton>
      )}
    </span>
  );
};
