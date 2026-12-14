import {Link} from '@tanstack/react-router';
import {cn} from 'tailwind-variants';

import type {DocumentSummary} from '@API/Proxy/types';

import {toFaNumber} from '@utils/number';

export type DocumentNavProps = {
  projectId: string;
  documents: DocumentSummary[];
  currentId: string;
  className?: string;
};

/** Desktop side list of the project's documents in reading order. */
export const DocumentNav = ({projectId, documents, currentId, className}: DocumentNavProps) => (
  <nav aria-label="اسناد این پروژه" className={cn('flex flex-col gap-1', className)}>
    <p className="px-3 pb-2 text-xs font-bold text-ink-soft/80">اسناد این پروژه</p>
    {documents.map((item, index) => {
      const isCurrent = item.id === currentId;
      return (
        <Link
          key={item.id}
          to="/projects/$projectId/documents/$documentId"
          params={{projectId, documentId: item.id}}
          aria-current={isCurrent ? 'page' : undefined}
          className={cn(
            'flex items-start gap-2.5 rounded-xl px-3 py-2 text-sm leading-relaxed text-ink-soft transition outline-none hover:bg-ink/5 hover:text-ink focus-visible:ring-4 focus-visible:ring-accent/30',
            isCurrent && 'bg-ink/[0.07] font-semibold text-ink'
          )}
        >
          <span className="mt-0.5 w-5 shrink-0 text-xs text-ink-soft/70">{toFaNumber(index + 1)}</span>
          <span dir="auto" className="line-clamp-2">
            {item.title}
          </span>
        </Link>
      );
    })}
  </nav>
);
