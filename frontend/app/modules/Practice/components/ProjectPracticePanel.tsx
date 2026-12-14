import {Link} from '@tanstack/react-router';
import {ArrowLeft, CheckCircle2, ClipboardCheck, Code2, Layers, Sparkles} from 'lucide-react';
import {useMemo} from 'react';
import {cn} from 'tailwind-variants';

import {
  useGetReviewQueue,
  useGetTodayQuiz,
  useListCards,
  useListExercises
} from '@API/Proxy/endpoints/practice/practice';
import {ENTRY_COPY} from '@Practice/constants';

import {Badge} from '@components/ui/Badge';
import {getUserTimeZone} from '@utils/date';
import {toFaNumber} from '@utils/number';

export type ProjectPracticePanelProps = {
  projectId: string;
};

/** Quiet «تمرین» side panel on the Project detail page with card counts and links to cards, review, and quiz. */
export const ProjectPracticePanel = ({projectId}: ProjectPracticePanelProps) => {
  const tz = useMemo(() => getUserTimeZone(), []);

  const cardsQuery = useListCards(projectId);
  const exercisesQuery = useListExercises(projectId);
  const queueQuery = useGetReviewQueue({projectId, tz}, {query: {staleTime: 30_000}});
  const quizQuery = useGetTodayQuiz(projectId, {tz}, {query: {staleTime: 30_000}});

  const totalCards = cardsQuery.data?.status === 200 ? cardsQuery.data.data.length : 0;
  const totalExercises = exercisesQuery.data?.status === 200 ? exercisesQuery.data.data.length : 0;
  const queue = queueQuery.data?.status === 200 ? queueQuery.data.data : undefined;
  const dueTotal = queue ? queue.dueCount + queue.newCount : 0;
  const quizStatus = quizQuery.data?.status === 200 ? quizQuery.data.data.status : 'none';
  const isQuizDone = quizStatus === 'completed';

  return (
    <section
      aria-label={ENTRY_COPY.projectPanelTitle}
      className="flex flex-col gap-3.5 rounded-card border border-line bg-surface/80 p-5"
    >
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <Sparkles className="size-4 text-ink-soft" />
          <h2 className="text-sm font-bold text-ink">{ENTRY_COPY.projectPanelTitle}</h2>
        </div>

        {dueTotal > 0 && (
          <Badge variant="accent">
            {toFaNumber(dueTotal)} {ENTRY_COPY.dueSuffix}
          </Badge>
        )}
      </div>

      <div className="flex flex-col gap-1.5">
        <Link
          to="/review"
          search={{projectId}}
          className="group flex items-center justify-between gap-2 rounded-xl border border-line/80 bg-paper/60 px-3.5 py-2.5 text-xs font-bold text-ink transition outline-none hover:border-ink/35 focus-visible:ring-4 focus-visible:ring-accent/30"
        >
          <span className="inline-flex items-center gap-2">
            <Layers className="size-3.5 text-accent" />
            <span>{ENTRY_COPY.projectReviewLink}</span>
          </span>
          <span className="inline-flex items-center gap-1.5 text-ink-soft transition group-hover:text-ink">
            {dueTotal > 0 && <span>{toFaNumber(dueTotal)}</span>}
            <ArrowLeft className="size-3.5" />
          </span>
        </Link>

        <Link
          to="/projects/$projectId/quiz"
          params={{projectId}}
          className={cn(
            'group flex items-center justify-between gap-2 rounded-xl border px-3.5 py-2.5 text-xs font-bold transition outline-none focus-visible:ring-4 focus-visible:ring-accent/30',
            isQuizDone
              ? 'border-emerald-200 bg-success-soft/50 text-success hover:border-emerald-300'
              : 'border-line/80 bg-paper/60 text-ink hover:border-ink/35'
          )}
        >
          <span className="inline-flex items-center gap-2">
            {isQuizDone ? (
              <CheckCircle2 className="size-3.5 text-success" />
            ) : (
              <ClipboardCheck className="size-3.5 text-ink-soft" />
            )}
            <span>{isQuizDone ? ENTRY_COPY.quizDone : ENTRY_COPY.projectQuizLink}</span>
          </span>
          <ArrowLeft className="size-3.5 text-ink-soft transition group-hover:text-ink" />
        </Link>

        <Link
          to="/projects/$projectId/exercises"
          params={{projectId}}
          className="group flex items-center justify-between gap-2 rounded-xl border border-line/80 bg-paper/60 px-3.5 py-2.5 text-xs font-bold text-ink transition outline-none hover:border-ink/35 focus-visible:ring-4 focus-visible:ring-accent/30"
        >
          <span className="inline-flex items-center gap-2">
            <Code2 className="size-3.5 text-ink-soft" />
            <span>{ENTRY_COPY.projectExercisesLink}</span>
          </span>
          <span className="inline-flex items-center gap-1.5 text-ink-soft transition group-hover:text-ink">
            {!exercisesQuery.isPending && totalExercises > 0 && <span>{toFaNumber(totalExercises)}</span>}
            <ArrowLeft className="size-3.5" />
          </span>
        </Link>

        <Link
          to="/projects/$projectId/cards"
          params={{projectId}}
          className="group flex items-center justify-between gap-2 rounded-xl px-3.5 py-2 text-xs font-semibold text-ink-soft transition outline-none hover:bg-paper/70 hover:text-ink focus-visible:ring-4 focus-visible:ring-accent/30"
        >
          <span>{ENTRY_COPY.projectCardsLink}</span>
          <span className="inline-flex items-center gap-1.5">
            {!cardsQuery.isPending && <span>{toFaNumber(totalCards)}</span>}
            <ArrowLeft className="size-3.5" />
          </span>
        </Link>
      </div>
    </section>
  );
};
