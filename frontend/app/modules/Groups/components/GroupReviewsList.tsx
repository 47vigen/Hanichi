import {Link} from '@tanstack/react-router';
import {MessageSquare, Star} from 'lucide-react';
import {cn} from 'tailwind-variants';

import type {GroupReview} from '@API/Proxy/types';

import {BidiText} from '@components/ui/BidiText';
import {UserAvatar} from '@components/ui/UserAvatar';
import {formatJalaliDateFa} from '@utils/date';
import {toFaNumber} from '@utils/number';

export type GroupReviewsListProps = {
  reviews: GroupReview[];
  isLoading?: boolean;
  emptyText?: string;
};

export const GroupReviewsList = ({
  reviews,
  isLoading = false,
  emptyText = 'هنوز دیدگاهی برای این گروه ثبت نشده است.'
}: GroupReviewsListProps) => {
  if (isLoading) {
    return (
      <div className="flex flex-col gap-3">
        {[1, 2].map((i) => (
          <div key={i} className="h-20 animate-pulse rounded-2xl bg-paper" />
        ))}
      </div>
    );
  }

  if (reviews.length === 0) {
    return (
      <div className="flex flex-col items-center gap-2 rounded-2xl border border-dashed border-line bg-paper/50 px-6 py-8 text-center">
        <MessageSquare className="size-5 text-ink-soft" aria-hidden="true" />
        <p className="text-sm text-ink-soft">{emptyText}</p>
      </div>
    );
  }

  return (
    <ul className="divide-y divide-line">
      {reviews.map((review, index) => (
        <li key={`${index}-${review.updatedAt}`} className="flex flex-col gap-2 py-4 first:pt-0 last:pb-0">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex min-w-0 items-center gap-2.5">
              <UserAvatar avatarKey={review.author.avatarKey} name={review.author.displayName} size="sm" />
              <div className="min-w-0">
                {review.author.handle ? (
                  <Link
                    to="/u/$handle"
                    params={{handle: review.author.handle}}
                    className="truncate text-sm font-bold text-ink transition hover:text-accent"
                  >
                    <BidiText>{review.author.displayName}</BidiText>
                  </Link>
                ) : (
                  <p className="truncate text-sm font-bold text-ink">
                    <BidiText>{review.author.displayName}</BidiText>
                  </p>
                )}
                <p className="text-xs text-ink-soft">{formatJalaliDateFa(review.updatedAt)}</p>
              </div>
            </div>

            <div
              className="inline-flex items-center gap-0.5 text-amber-500"
              aria-label={`امتیاز ${toFaNumber(review.stars)} از ۵`}
            >
              {[1, 2, 3, 4, 5].map((star) => (
                <Star
                  key={star}
                  className={cn('size-4', star <= review.stars ? 'fill-current' : 'text-line')}
                  aria-hidden="true"
                />
              ))}
            </div>
          </div>

          {review.comment && (
            <p className="text-sm leading-relaxed text-ink-soft">
              <BidiText>{review.comment}</BidiText>
            </p>
          )}
        </li>
      ))}
    </ul>
  );
};
