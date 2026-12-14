import {ChevronLeft} from 'lucide-react';
import {cn} from 'tailwind-variants';

import {BidiText} from '@components/ui/BidiText';

export type HeaderBreadcrumbProps = {
  /** Optional parent context (e.g. project title) rendered before the separator. */
  parent?: string;
  /** Current section or item title. */
  current: string;
  /** Wrap `current` in `<BidiText>` when it comes from API/AI/user input. */
  isCurrentBidi?: boolean;
  className?: string;
};

/**
 * Consistent AppBar breadcrumb title (`projectTitle › section`), RTL-safe and truncating gracefully on mobile.
 */
export const HeaderBreadcrumb = ({
  parent,
  current,
  isCurrentBidi = false,
  className
}: HeaderBreadcrumbProps) => (
  <span className={cn('inline-flex max-w-full min-w-0 items-center gap-1', className)}>
    {parent && (
      <>
        <span className="min-w-0 truncate text-ink-soft">
          <BidiText>{parent}</BidiText>
        </span>
        <ChevronLeft className="size-3.5 shrink-0 text-ink-soft/60" aria-hidden="true" />
      </>
    )}
    <span className="min-w-0 truncate font-bold text-ink">
      {isCurrentBidi ? <BidiText>{current}</BidiText> : current}
    </span>
  </span>
);
