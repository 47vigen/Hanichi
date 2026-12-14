import {Link} from '@tanstack/react-router';
import {BookOpen, ChevronLeft, Clock} from 'lucide-react';

import type {DocumentSummary} from '@API/Proxy/types';
import {estimateReadingMinutes, formatLangLabel} from '@Projects/utils/helpers';

import {Badge} from '@components/ui/Badge';
import {Card} from '@components/ui/Card';
import {toFaNumber} from '@utils/number';

export type DocumentListProps = {
  projectId: string;
  documents: DocumentSummary[];
  isProcessingSources?: boolean;
};

export const DocumentList = ({projectId, documents, isProcessingSources}: DocumentListProps) => {
  if (documents.length === 0) {
    return (
      <Card className="p-6 text-center text-sm text-ink-soft">
        {isProcessingSources
          ? 'منابع در حال خواندن هستند؛ اسناد به‌محض آماده شدن اینجا ظاهر می‌شوند.'
          : 'هنوز سندی برای خواندن آماده نیست.'}
      </Card>
    );
  }

  const ordered = [...documents].sort((a, b) => a.position - b.position);

  return (
    <Card className="divide-y divide-line/80 overflow-hidden p-0">
      {ordered.map((doc, index) => {
        const minutes = estimateReadingMinutes(doc.charCount);
        const langLabel = formatLangLabel(doc.lang);

        return (
          <Link
            key={doc.id}
            to="/projects/$projectId/documents/$documentId"
            params={{projectId, documentId: doc.id}}
            className="group flex items-center justify-between gap-3 px-4 py-4 transition outline-none hover:bg-paper/60 focus-visible:bg-paper/80 sm:px-5"
          >
            <div className="flex min-w-0 items-center gap-3.5">
              <span className="grid size-9 shrink-0 place-items-center rounded-xl bg-paper text-xs font-bold text-ink-soft transition group-hover:bg-accent-soft group-hover:text-accent">
                {toFaNumber(index + 1)}
              </span>

              <div className="flex min-w-0 flex-col gap-1">
                <h3 dir="auto" className="truncate font-bold text-ink transition group-hover:text-accent">
                  {doc.title}
                </h3>
                <div className="flex flex-wrap items-center gap-2.5 text-xs text-ink-soft">
                  <span className="inline-flex items-center gap-1">
                    <Clock className="size-3.5" />
                    حدود {toFaNumber(minutes)} دقیقه
                  </span>
                  {langLabel && <Badge variant="neutral">{langLabel}</Badge>}
                </div>
              </div>
            </div>

            <span className="inline-flex shrink-0 items-center gap-1 text-xs font-bold text-ink-soft transition group-hover:text-ink">
              <BookOpen className="hidden size-4 sm:inline" />
              <ChevronLeft className="size-4" />
            </span>
          </Link>
        );
      })}
    </Card>
  );
};
