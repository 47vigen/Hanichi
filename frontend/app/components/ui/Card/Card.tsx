import type {HTMLAttributes} from 'react';
import {cn} from 'tailwind-variants';

export const Card = ({className, ...props}: HTMLAttributes<HTMLDivElement>) => (
  <div
    {...props}
    className={cn(
      'rounded-card border border-line bg-surface p-6 shadow-[0_1px_0_rgba(0,0,0,0.03)]',
      className
    )}
  />
);
