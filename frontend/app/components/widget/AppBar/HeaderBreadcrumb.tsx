import {Link, type LinkProps} from '@tanstack/react-router';
import {ChevronLeft} from 'lucide-react';
import {cn} from 'tailwind-variants';

import {BidiText} from '@components/ui/BidiText';

export type HeaderBreadcrumbLink = {
  to: NonNullable<LinkProps['to']>;
  params?: LinkProps['params'];
  search?: LinkProps['search'];
};

export type HeaderBreadcrumbProps = {
  /** Optional parent context (e.g. project title) rendered before the separator. */
  parent?: string;
  /** Optional destination for the parent segment; renders it as a clickable link when provided. */
  parentLink?: HeaderBreadcrumbLink;
  /** Current section or item title. */
  current: string;
  /** Optional destination for the current segment; renders it as a link when provided. */
  currentLink?: HeaderBreadcrumbLink;
  /** Wrap `current` in `<BidiText>` when it comes from API/AI/user input. */
  isCurrentBidi?: boolean;
  className?: string;
};

const parentLinkClasses =
  'min-w-0 truncate rounded-md px-1 -mx-1 py-0.5 text-ink-soft transition outline-none hover:bg-ink/5 hover:text-ink focus-visible:ring-4 focus-visible:ring-accent/30';

const currentLinkClasses =
  'min-w-0 truncate rounded-md px-1 -mx-1 py-0.5 font-bold text-ink transition outline-none hover:bg-ink/5 focus-visible:ring-4 focus-visible:ring-accent/30';

/**
 * Consistent AppBar breadcrumb title (`projectTitle › section`), RTL-safe and truncating gracefully on mobile.
 */
export const HeaderBreadcrumb = ({
  parent,
  parentLink,
  current,
  currentLink,
  isCurrentBidi = false,
  className
}: HeaderBreadcrumbProps) => {
  const currentContent = isCurrentBidi ? <BidiText>{current}</BidiText> : current;

  return (
    <nav
      aria-label="مسیر صفحه"
      className={cn('inline-flex max-w-full min-w-0 items-center gap-1', className)}
    >
      {parent && (
        <>
          {parentLink ? (
            <Link
              to={parentLink.to}
              params={parentLink.params as never}
              search={parentLink.search as never}
              className={parentLinkClasses}
            >
              <BidiText>{parent}</BidiText>
            </Link>
          ) : (
            <span className="min-w-0 truncate text-ink-soft">
              <BidiText>{parent}</BidiText>
            </span>
          )}
          <ChevronLeft className="size-3.5 shrink-0 text-ink-soft/60" aria-hidden="true" />
        </>
      )}
      {currentLink ? (
        <Link
          to={currentLink.to}
          params={currentLink.params as never}
          search={currentLink.search as never}
          aria-current="page"
          className={currentLinkClasses}
        >
          {currentContent}
        </Link>
      ) : (
        <span aria-current="page" className="min-w-0 truncate font-bold text-ink">
          {currentContent}
        </span>
      )}
    </nav>
  );
};
