import {Link} from '@tanstack/react-router';
import {ArrowLeft, CheckCircle2, ClipboardCheck, Layers} from 'lucide-react';
import {cn} from 'tailwind-variants';

import type {TodayPractice} from '@API/Proxy/types';
import {ENTRY_COPY} from '@Practice/constants';

import {BidiText} from '@components/ui/BidiText';
import {Card} from '@components/ui/Card';
import {toFaNumber} from '@utils/number';

export type TodayPracticeSectionProps = {
  practice: TodayPractice[];
};

/** Compact «تمرین امروز» section below today's steps on the Home page. */
export const TodayPracticeSection = ({practice}: TodayPracticeSectionProps) => {
  if (practice.length === 0) return null;

  const totalToReview = practice.reduce((sum, item) => sum + item.dueCards + item.newCards, 0);

  return (
    <section aria-label={ENTRY_COPY.todaySectionTitle} className="flex flex-col gap-3 pt-2">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <Layers className="size-4 text-accent" />
          <h2 className="text-sm font-black text-ink">{ENTRY_COPY.todaySectionTitle}</h2>
          {totalToReview > 0 && (
            <span className="text-xs font-semibold text-ink-soft">({toFaNumber(totalToReview)})</span>
          )}
        </div>

        {totalToReview > 0 && (
          <Link
            to="/review"
            className="inline-flex h-8 items-center gap-1.5 rounded-full bg-ink px-3.5 text-xs font-bold text-paper transition outline-none hover:bg-ink/90 focus-visible:ring-4 focus-visible:ring-accent/30"
          >
            {ENTRY_COPY.reviewAll} ({toFaNumber(totalToReview)})
            <ArrowLeft className="size-3.5" />
          </Link>
        )}
      </div>

      <Card className="divide-y divide-line/60 p-0">
        {practice.map((item) => {
          const itemTotal = item.dueCards + item.newCards;
          const isQuizCompleted = item.quizStatus === 'completed';

          return (
            <div
              key={item.projectId}
              className="flex flex-wrap items-center justify-between gap-3 px-5 py-4 sm:px-6"
            >
              <div className="flex min-w-0 flex-col gap-0.5">
                <Link
                  to="/projects/$projectId"
                  params={{projectId: item.projectId}}
                  className="truncate text-sm font-bold text-ink transition hover:text-accent"
                >
                  <BidiText>{item.projectTitle}</BidiText>
                </Link>

                <div className="flex flex-wrap items-center gap-2 text-xs text-ink-soft">
                  {itemTotal > 0 ? (
                    <>
                      {item.dueCards > 0 && (
                        <span>
                          {toFaNumber(item.dueCards)} {ENTRY_COPY.dueSuffix}
                        </span>
                      )}
                      {item.dueCards > 0 && item.newCards > 0 && <span aria-hidden="true">·</span>}
                      {item.newCards > 0 && (
                        <span>
                          {toFaNumber(item.newCards)} {ENTRY_COPY.newSuffix}
                        </span>
                      )}
                    </>
                  ) : (
                    <span>{ENTRY_COPY.noCardsDue}</span>
                  )}
                </div>
              </div>

              <div className="flex shrink-0 flex-wrap items-center gap-2">
                <Link
                  to="/review"
                  search={{projectId: item.projectId}}
                  className={cn(
                    'inline-flex h-8.5 items-center gap-1.5 rounded-full border px-3.5 text-xs font-bold transition outline-none focus-visible:ring-4 focus-visible:ring-accent/30',
                    itemTotal > 0
                      ? 'border-line bg-paper/80 text-ink hover:border-ink/40'
                      : 'border-line/70 bg-transparent text-ink-soft hover:border-ink/30 hover:text-ink'
                  )}
                >
                  <Layers className="size-3.5" />
                  {ENTRY_COPY.reviewCards}
                </Link>

                <Link
                  to="/projects/$projectId/quiz"
                  params={{projectId: item.projectId}}
                  className={cn(
                    'inline-flex h-8.5 items-center gap-1.5 rounded-full border px-3.5 text-xs font-bold transition outline-none focus-visible:ring-4 focus-visible:ring-accent/30',
                    isQuizCompleted
                      ? 'border-emerald-200 bg-success-soft/60 text-success hover:border-emerald-300'
                      : 'border-line bg-paper/80 text-ink hover:border-ink/40'
                  )}
                >
                  {isQuizCompleted ? (
                    <>
                      <CheckCircle2 className="size-3.5" />
                      {ENTRY_COPY.quizDone}
                    </>
                  ) : (
                    <>
                      <ClipboardCheck className="size-3.5" />
                      {ENTRY_COPY.todayQuiz}
                    </>
                  )}
                </Link>
              </div>
            </div>
          );
        })}
      </Card>
    </section>
  );
};
