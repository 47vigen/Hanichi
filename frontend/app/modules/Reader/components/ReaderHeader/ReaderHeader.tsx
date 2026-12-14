import {Link} from '@tanstack/react-router';
import {ArrowRight} from 'lucide-react';

import {Logo} from '@components/ui/Logo';
import {APP_NAME} from '@constants/app';
import {toFaNumber} from '@utils/number';

export type ReaderHeaderProps = {
  projectId: string;
  currentIndex?: number;
  totalCount?: number;
};

export const ReaderHeader = ({projectId, currentIndex, totalCount}: ReaderHeaderProps) => (
  <header className="sticky top-0 z-10 border-b border-line/80 bg-paper/90 backdrop-blur">
    <div className="mx-auto flex h-14 max-w-6xl items-center justify-between gap-4 px-4 sm:px-6 lg:px-10">
      <div className="flex items-center gap-2.5">
        <Link
          to="/"
          aria-label={APP_NAME}
          className="inline-flex shrink-0 rounded-full p-1 transition outline-none hover:opacity-80 focus-visible:ring-4 focus-visible:ring-accent/30"
        >
          <Logo variant="mark" size="sm" aria-hidden="true" />
        </Link>
        <span aria-hidden="true" className="h-4 w-px bg-line" />
        <Link
          to="/projects/$projectId"
          params={{projectId}}
          className="inline-flex items-center gap-1.5 text-sm font-semibold text-ink-soft transition hover:text-ink"
        >
          <ArrowRight className="size-4" />
          بازگشت به پروژه
        </Link>
      </div>

      {currentIndex !== undefined && totalCount !== undefined && totalCount > 0 && (
        <span className="text-xs font-semibold text-ink-soft">
          سند {toFaNumber(currentIndex + 1)} از {toFaNumber(totalCount)}
        </span>
      )}
    </div>
  </header>
);
