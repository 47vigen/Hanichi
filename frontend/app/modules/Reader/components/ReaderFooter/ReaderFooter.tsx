import {Link} from '@tanstack/react-router';
import {ChevronLeft, ChevronRight} from 'lucide-react';

import type {DocumentSummary} from '@API/Proxy/types';

export type ReaderFooterProps = {
  projectId: string;
  prevDoc?: DocumentSummary;
  nextDoc?: DocumentSummary;
};

export const ReaderFooter = ({projectId, prevDoc, nextDoc}: ReaderFooterProps) => {
  if (!prevDoc && !nextDoc) return null;

  return (
    <nav
      aria-label="جابه‌جایی بین اسناد"
      className="mt-12 grid gap-3 border-t border-line pt-8 sm:grid-cols-2"
    >
      {prevDoc ? (
        <Link
          to="/projects/$projectId/documents/$documentId"
          params={{projectId, documentId: prevDoc.id}}
          className="group flex items-center gap-3 rounded-card border border-line bg-surface p-4 transition outline-none hover:border-ink/30 focus-visible:ring-4 focus-visible:ring-accent/30"
        >
          <ChevronRight className="size-5 shrink-0 text-ink-soft transition group-hover:text-ink" />
          <div className="min-w-0">
            <p className="text-xs font-semibold text-ink-soft">سند قبلی</p>
            <p dir="auto" className="mt-0.5 truncate text-sm font-bold text-ink group-hover:text-accent">
              {prevDoc.title}
            </p>
          </div>
        </Link>
      ) : (
        <div className="hidden sm:block" />
      )}

      {nextDoc ? (
        <Link
          to="/projects/$projectId/documents/$documentId"
          params={{projectId, documentId: nextDoc.id}}
          className="group flex items-center justify-between gap-3 rounded-card border border-line bg-surface p-4 text-end transition outline-none hover:border-ink/30 focus-visible:ring-4 focus-visible:ring-accent/30"
        >
          <div className="min-w-0 flex-1">
            <p className="text-xs font-semibold text-ink-soft">سند بعدی</p>
            <p dir="auto" className="mt-0.5 truncate text-sm font-bold text-ink group-hover:text-accent">
              {nextDoc.title}
            </p>
          </div>
          <ChevronLeft className="size-5 shrink-0 text-ink-soft transition group-hover:text-ink" />
        </Link>
      ) : (
        <div className="hidden sm:block" />
      )}
    </nav>
  );
};
