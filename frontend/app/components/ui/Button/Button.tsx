import {cva, type VariantProps} from 'class-variance-authority';
import {Button as AriaButton, type ButtonProps as AriaButtonProps} from 'react-aria-components';

import {cn} from '@utils/style';

const buttonVariants = cva(
  'inline-flex items-center justify-center gap-2 rounded-full font-bold transition outline-none ' +
    'focus-visible:ring-4 focus-visible:ring-accent/30 disabled:opacity-50 disabled:cursor-not-allowed cursor-pointer',
  {
    variants: {
      variant: {
        primary: 'bg-ink text-paper hover:bg-ink/90 pressed:scale-[0.98]',
        accent: 'bg-accent text-white hover:bg-accent/90 pressed:scale-[0.98]',
        outline: 'border-2 border-ink text-ink hover:bg-ink/5',
        ghost: 'text-ink-soft hover:text-ink hover:bg-ink/5'
      },
      size: {
        sm: 'h-9 px-4 text-sm',
        md: 'h-12 px-6 text-base',
        lg: 'h-14 px-8 text-lg'
      },
      block: {true: 'w-full'}
    },
    defaultVariants: {variant: 'primary', size: 'md'}
  }
);

export type ButtonProps = AriaButtonProps & VariantProps<typeof buttonVariants> & {className?: string};

export const Button = ({variant, size, block, className, ...props}: ButtonProps) => (
  <AriaButton {...props} className={cn(buttonVariants({variant, size, block}), className)} />
);
