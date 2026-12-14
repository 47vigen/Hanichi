import {useQueryClient} from '@tanstack/react-query';
import {Link} from '@tanstack/react-router';
import {ArrowLeft, CalendarRange, Loader2, Sparkles} from 'lucide-react';

import {
  getListPendingPlanReviewsQueryKey,
  getListPlanReviewsQueryKey,
  useCreatePlanReview,
  useListPlanReviews
} from '@API/Proxy/endpoints/learner/learner';

import {Badge} from '@components/ui/Badge';
import {Button} from '@components/ui/Button';
import {formatJalaliDateFa} from '@utils/date';
import {toFaNumber} from '@utils/number';

import {PLAN_REVIEW_STATUS_META} from '../constants';
import {LearnerErrorAlert} from './LearnerErrorAlert';

export type ProjectPlanReviewsPanelProps = {
  projectId: string;
  planReady: boolean;
};

/** «بازبینی هفتگی» side panel on the Project Detail page listing past reviews and triggering a new one. */
export const ProjectPlanReviewsPanel = ({projectId, planReady}: ProjectPlanReviewsPanelProps) => {
  const queryClient = useQueryClient();

  const reviewsQuery = useListPlanReviews(projectId, {
    query: {
      refetchInterval: (query) => {
        const res = query.state.data;
        if (res?.status !== 200) return false;
        return res.data.items.some((item) => item.status === 'generating') ? 2500 : false;
      }
    }
  });

  const createMutation = useCreatePlanReview({
    mutation: {
      onSuccess: async () => {
        await Promise.all([
          queryClient.invalidateQueries({queryKey: getListPlanReviewsQueryKey(projectId)}),
          queryClient.invalidateQueries({queryKey: getListPendingPlanReviewsQueryKey()})
        ]);
      }
    }
  });

  const reviews = reviewsQuery.data?.status === 200 ? reviewsQuery.data.data.items : [];
  const hasGenerating = reviews.some((item) => item.status === 'generating');
  const isBusy = createMutation.isPending || hasGenerating;

  return (
    <section
      aria-label="بازبینی هفتگی"
      className="flex flex-col gap-3.5 rounded-card border border-line bg-surface/80 p-5"
    >
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <CalendarRange className="size-4 text-ink-soft" aria-hidden="true" />
          <h2 className="text-sm font-bold text-ink">بازبینی هفتگی</h2>
        </div>

        <Button
          type="button"
          variant="outline"
          size="sm"
          isDisabled={!planReady || isBusy}
          onPress={() => {
            createMutation.reset();
            createMutation.mutate({projectId});
          }}
          className="h-8 px-3 text-xs"
        >
          {isBusy ? <Loader2 className="size-3.5 animate-spin" /> : <Sparkles className="size-3.5" />}
          {isBusy ? 'در حال بازبینی…' : 'بازبینی کن'}
        </Button>
      </div>

      {createMutation.error && <LearnerErrorAlert error={createMutation.error} />}

      {reviewsQuery.isPending && <div className="h-16 animate-pulse rounded-xl bg-paper/70" />}

      {!reviewsQuery.isPending && reviews.length === 0 && (
        <p className="text-xs leading-relaxed text-ink-soft">
          {planReady
            ? 'هنی هر هفته برنامه‌ات را بر اساس پیشرفت واقعی بررسی می‌کند. هر زمان خواستی می‌توانی الان بازبینی بگیری.'
            : 'پس از آماده شدن برنامه‌ی پروژه، می‌توانی از هنی بخواهی آن را بازبینی کند.'}
        </p>
      )}

      {!reviewsQuery.isPending && reviews.length > 0 && (
        <ul className="flex flex-col gap-1.5">
          {reviews.slice(0, 5).map((review) => {
            const meta = PLAN_REVIEW_STATUS_META[review.status];
            return (
              <li key={review.id}>
                <Link
                  to="/projects/$projectId/reviews/$reviewId"
                  params={{projectId, reviewId: review.id}}
                  className="group flex items-center justify-between gap-2 rounded-xl border border-line/80 bg-paper/60 px-3 py-2.5 text-xs transition outline-none hover:border-ink/35 focus-visible:ring-4 focus-visible:ring-accent/30"
                >
                  <div className="flex min-w-0 flex-col gap-0.5">
                    <span className="truncate font-bold text-ink">
                      هفته‌ی {formatJalaliDateFa(review.weekStart, 'd MMMM')}
                    </span>
                    <span className="text-[11px] text-ink-soft">
                      {review.status === 'generating'
                        ? 'در حال بررسی برنامه…'
                        : review.changes.length > 0
                          ? `${toFaNumber(review.changes.length)} پیشنهاد`
                          : 'بدون تغییر پیشنهادی'}
                    </span>
                  </div>

                  <div className="flex shrink-0 items-center gap-1.5">
                    <Badge variant={meta.variant}>{meta.label}</Badge>
                    <ArrowLeft className="size-3.5 text-ink-soft transition group-hover:text-ink" />
                  </div>
                </Link>
              </li>
            );
          })}
        </ul>
      )}
    </section>
  );
};
