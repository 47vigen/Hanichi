import type {HTMLAttributes} from 'react';
import {tv, type VariantProps} from 'tailwind-variants';

const badgeVariants = tv({
  base: 'inline-flex items-center gap-1.5 rounded-full px-3 py-1 text-xs font-bold leading-none whitespace-nowrap',
  variants: {
    variant: {
      neutral: 'bg-paper text-ink-soft border border-line',
      ink: 'bg-ink text-paper',
      accent: 'bg-accent-soft text-accent',
      success: 'bg-success-soft text-success',
      danger: 'bg-danger-soft text-danger'
    }
  },
  defaultVariants: {variant: 'neutral'}
});

export type BadgeProps = HTMLAttributes<HTMLSpanElement> & VariantProps<typeof badgeVariants>;

export const Badge = ({variant, className, ...props}: BadgeProps) => (
  <span {...props} className={badgeVariants({variant, class: className})} />
);
