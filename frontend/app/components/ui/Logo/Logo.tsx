import {useId} from 'react';
import {tv, type VariantProps} from 'tailwind-variants';

import {APP_NAME} from '@constants/app';

const logoVariants = tv({
  slots: {
    root: 'inline-flex shrink-0 items-center select-none',
    mark: 'shrink-0',
    wordmark: 'leading-none font-black tracking-tight'
  },
  variants: {
    size: {
      sm: {root: 'gap-2', mark: 'size-7', wordmark: 'text-lg'},
      md: {root: 'gap-2.5', mark: 'size-8', wordmark: 'text-2xl'},
      lg: {root: 'gap-3', mark: 'size-10', wordmark: 'text-3xl'},
      xl: {root: 'gap-3.5', mark: 'size-12', wordmark: 'text-4xl'}
    },
    tone: {
      default: {mark: 'text-ink', wordmark: 'text-ink'},
      inverted: {mark: 'text-paper', wordmark: 'text-paper'}
    }
  },
  defaultVariants: {
    size: 'md',
    tone: 'default'
  }
});

/** Pebble-shaped RTL speech/map badge with a subtle bottom-right corner. */
const BADGE_PATH = 'M16 2A14 14 0 0 0 2 16A14 14 0 0 0 16 30H25.5A4.5 4.5 0 0 0 30 25.5V16A14 14 0 0 0 16 2Z';

/** Curious Persian question-trail path curving right-to-left toward the next step. */
const TRAIL_PATH = 'M20.7 11.7A4.7 4.7 0 1 0 11.3 11.7C11.3 14.9 16 15.3 16 17.9';

export type LogoProps = VariantProps<typeof logoVariants> & {
  variant?: 'mark' | 'full';
  className?: string;
  'aria-hidden'?: boolean | 'true' | 'false';
  'aria-label'?: string;
};

type LogoMarkProps = {
  className?: string;
  decorative?: boolean;
  label?: string;
};

const LogoMark = ({className, decorative, label}: LogoMarkProps) => {
  const maskId = useId();

  return (
    <svg
      viewBox="0 0 32 32"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      className={className}
      role={decorative ? undefined : 'img'}
      aria-hidden={decorative ? true : undefined}
      aria-label={decorative ? undefined : (label ?? APP_NAME)}
    >
      <defs>
        <mask id={maskId}>
          <rect width="32" height="32" fill="white" />
          <path
            d={TRAIL_PATH}
            stroke="black"
            strokeWidth="3.2"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </mask>
      </defs>
      <path d={BADGE_PATH} fill="currentColor" mask={`url(#${maskId})`} />
      <circle cx="16" cy="24.2" r="2.3" className="fill-accent" />
    </svg>
  );
};

/** Hanichishi brand mark and optional live-text wordmark. */
export const Logo = ({
  variant = 'full',
  size,
  tone,
  className,
  'aria-hidden': ariaHidden,
  'aria-label': ariaLabel
}: LogoProps) => {
  const {root, mark, wordmark} = logoVariants({size, tone});
  const isHidden = ariaHidden === true || ariaHidden === 'true';

  if (variant === 'mark') {
    return <LogoMark className={mark({class: className})} decorative={isHidden} label={ariaLabel} />;
  }

  return (
    <span className={root({class: className})} aria-hidden={isHidden ? true : undefined}>
      <LogoMark className={mark()} decorative />
      <span className={wordmark()}>{APP_NAME}</span>
    </span>
  );
};
