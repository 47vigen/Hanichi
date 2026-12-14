import type {ReactNode} from 'react';
import {cn} from 'tailwind-variants';

export type PageTitleProps = {
  /** Primary page heading rendered inside `<h1>` (or custom title content when `renderTitle` is used). */
  title: ReactNode;
  /** Optional subtitle displayed below the heading. */
  subtitle?: ReactNode;
  /** Optional action buttons/controls aligned to the end side. */
  actions?: ReactNode;
  /** Optional replacement for the `<h1>` element (e.g. inline-editable title form). */
  customTitle?: ReactNode;
  className?: string;
};

/**
 * Shared page-level heading block (H1, optional subtitle, actions slot).
 * Used across `_page` routes for consistent typography and spacing.
 */
export const PageTitle = ({title, subtitle, actions, customTitle, className}: PageTitleProps) => (
  <header className={cn('flex flex-wrap items-end justify-between gap-4', className)}>
    <div className="flex min-w-[min(100%,18rem)] flex-1 flex-col gap-1.5">
      {customTitle ?? <h1 className="text-3xl font-black tracking-tight text-ink sm:text-4xl">{title}</h1>}
      {subtitle && (
        <p className="max-w-prose text-sm leading-relaxed text-ink-soft sm:text-base">{subtitle}</p>
      )}
    </div>

    {actions && <div className="flex shrink-0 flex-wrap items-center gap-2.5">{actions}</div>}
  </header>
);
