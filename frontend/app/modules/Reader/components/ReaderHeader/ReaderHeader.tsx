import {Link} from '@tanstack/react-router';
import {ArrowRight} from 'lucide-react';

import {toFaNumber} from '@utils/number';

export type ReaderHeaderProps = {
  projectId: string;
  currentIndex?: number;
  totalCount?: number;
};

export const ReaderHeader = ({projectId, currentIndex, totalCount}: ReaderHeaderProps) => (
  <header className="sticky top-0 z-10 border-b border-line/80 bg-paper/90 backdrop-blur">
    <div className="mx-auto flex h-14 max-w-6xl items-center justify-between gap-4 px-4 sm:px-6 lg:px-10">
      <Link
        to="/projects/$projectId"
        params={{projectId}}
        className="inline-flex items-center gap-1.5 text-sm font-semibold text-ink-soft transition hover:text-ink"
      >
        <ArrowRight className="size-4" />
        بازگشت به پروژه
      </Link>

      {currentIndex !== undefined && totalCount !== undefined && totalCount > 0 && (
        <span className="text-xs font-semibold text-ink-soft">
          سند {toFaNumber(currentIndex + 1)} از {toFaNumber(totalCount)}
        </span>
      )}
    </div>
  </header>
);
