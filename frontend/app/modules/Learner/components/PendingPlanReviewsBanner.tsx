import {Link} from '@tanstack/react-router';
import {ArrowLeft, Sparkles} from 'lucide-react';

import {useListPendingPlanReviews} from '@API/Proxy/endpoints/learner/learner';

import {BidiText} from '@components/ui/BidiText';
import {Card} from '@components/ui/Card';
import {toFaNumber} from '@utils/number';

/** Banners on the Today page for weekly AI plan reviews waiting for the learner's decision. */
export const PendingPlanReviewsBanner = () => {
  const pendingQuery = useListPendingPlanReviews({query: {staleTime: 30_000}});
  const reviews = pendingQuery.data?.status === 200 ? pendingQuery.data.data.items : [];

  if (reviews.length === 0) return null;

  return (
    <div className="flex flex-col gap-3">
      {reviews.map((review) => {
        const count = review.changes.length;
        return (
          <Card
            key={review.id}
            className="flex flex-wrap items-center justify-between gap-4 border-accent/35 bg-accent-soft/25 px-5 py-4"
          >
            <div className="flex min-w-0 items-center gap-3">
              <span className="grid size-9 shrink-0 place-items-center rounded-2xl bg-accent-soft text-accent">
                <Sparkles className="size-4" aria-hidden="true" />
              </span>
              <p className="text-sm font-bold leading-relaxed text-ink">
                هنی برنامه‌ی «<BidiText>{review.projectTitle}</BidiText>» را بازبینی کرد
                {count > 0 ? ` — ${toFaNumber(count)} پیشنهاد` : ' — بدون نیاز به تغییر'}
              </p>
            </div>

            <Link
              to="/projects/$projectId/reviews/$reviewId"
              params={{projectId: review.projectId, reviewId: review.id}}
              className="inline-flex h-9 shrink-0 items-center gap-1.5 rounded-full bg-ink px-4 text-xs font-bold text-paper transition outline-none hover:bg-ink/90 focus-visible:ring-4 focus-visible:ring-accent/30"
            >
              بررسی پیشنهادها
              <ArrowLeft className="size-3.5" />
            </Link>
          </Card>
        );
      })}
    </div>
  );
};
