import {useQueryClient} from '@tanstack/react-query';
import {Check, Star, Trash2} from 'lucide-react';
import {type FormEvent, useState} from 'react';
import {Label, TextArea, TextField as AriaTextField} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import {
  getGetGroupQueryKey,
  getListGroupRatingsQueryKey,
  useDeleteGroupRating,
  useRateGroup
} from '@API/Proxy/endpoints/groups/groups';
import {getGetTeamQueryKey} from '@API/Proxy/endpoints/teams/teams';

import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {toFaNumber} from '@utils/number';

import {MAX_RATING_COMMENT_LENGTH} from '../constants';
import {getGroupErrorMessage} from '../utils';

export type GroupRatingWidgetProps = {
  teamId: string;
  initialStars?: number | null;
  initialComment?: string | null;
};

export const GroupRatingWidget = ({
  teamId,
  initialStars = null,
  initialComment = null
}: GroupRatingWidgetProps) => {
  const queryClient = useQueryClient();
  const [draftStars, setDraftStars] = useState<number | null>(null);
  const [hoverStars, setHoverStars] = useState<number>(0);
  const [draftComment, setDraftComment] = useState<string | null>(null);
  const [saved, setSaved] = useState(false);

  const stars = draftStars ?? initialStars ?? 0;
  const comment = draftComment ?? initialComment ?? '';

  const invalidateAll = async () => {
    await Promise.all([
      queryClient.invalidateQueries({queryKey: getGetTeamQueryKey(teamId)}),
      queryClient.invalidateQueries({queryKey: getGetGroupQueryKey(teamId)}),
      queryClient.invalidateQueries({queryKey: getListGroupRatingsQueryKey(teamId)}),
      queryClient.invalidateQueries({queryKey: ['/api/groups/explore']})
    ]);
  };

  const rateGroup = useRateGroup({
    mutation: {
      onSuccess: async () => {
        setSaved(true);
        setDraftStars(null);
        setDraftComment(null);
        await invalidateAll();
      }
    }
  });

  const deleteRating = useDeleteGroupRating({
    mutation: {
      onSuccess: async () => {
        setDraftStars(null);
        setDraftComment(null);
        setSaved(false);
        await invalidateAll();
      }
    }
  });

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (stars < 1 || stars > 5) return;
    setSaved(false);
    const trimmed = comment.trim();
    rateGroup.mutate({
      teamId,
      data: {
        stars,
        comment: trimmed ? trimmed : null
      }
    });
  };

  const hasExistingRating = initialStars != null && initialStars >= 1;
  const displayStars = hoverStars || stars;
  const error = rateGroup.error ?? deleteRating.error;

  return (
    <Card className="p-5 sm:p-6">
      <form onSubmit={handleSubmit} className="flex flex-col gap-4" noValidate>
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h3 className="text-base font-black text-ink">
              {hasExistingRating ? 'امتیاز شما به این گروه' : 'به این گروه امتیاز بدهید'}
            </h3>
            <p className="mt-0.5 text-xs text-ink-soft">
              تجربه‌تان از این گروه به دیگران کمک می‌کند گروه مناسب خود را پیدا کنند.
            </p>
          </div>

          <div
            role="radiogroup"
            aria-label="امتیاز از ۱ تا ۵ ستاره"
            className="inline-flex items-center gap-1"
            onMouseLeave={() => setHoverStars(0)}
          >
            {[1, 2, 3, 4, 5].map((value) => {
              const active = value <= displayStars;
              return (
                <button
                  key={value}
                  type="button"
                  role="radio"
                  aria-checked={stars === value}
                  aria-label={`${toFaNumber(value)} ستاره`}
                  onMouseEnter={() => setHoverStars(value)}
                  onClick={() => {
                    setDraftStars(value);
                    setSaved(false);
                  }}
                  className="grid size-9 cursor-pointer place-items-center rounded-full transition outline-none hover:bg-amber-500/10 focus-visible:ring-4 focus-visible:ring-accent/30"
                >
                  <Star
                    className={cn(
                      'size-6 transition',
                      active ? 'fill-amber-500 text-amber-500' : 'text-line hover:text-amber-400'
                    )}
                    aria-hidden="true"
                  />
                </button>
              );
            })}
          </div>
        </div>

        <AriaTextField
          value={comment}
          onChange={(val) => {
            setDraftComment(val);
            setSaved(false);
          }}
          maxLength={MAX_RATING_COMMENT_LENGTH}
          className="flex flex-col gap-1.5"
        >
          <div className="flex items-center justify-between gap-2">
            <Label className="text-xs font-semibold text-ink-soft">دیدگاه کوتاه (اختیاری)</Label>
            <span className="text-xs font-semibold text-ink-soft">
              {toFaNumber(comment.length)} / {toFaNumber(MAX_RATING_COMMENT_LENGTH)}
            </span>
          </div>
          <TextArea
            rows={2}
            placeholder="نظرتان درباره‌ی محتوا، همراهی اعضا یا روند یادگیری این گروه..."
            className="resize-none rounded-2xl border-2 border-line bg-surface px-4 py-2.5 text-sm text-ink transition outline-none placeholder:text-ink-soft/60 focus:border-ink"
          />
        </AriaTextField>

        {error && (
          <p role="alert" className="rounded-xl bg-danger-soft px-3.5 py-2.5 text-sm font-medium text-danger">
            {getGroupErrorMessage(error, 'ثبت امتیاز انجام نشد.')}
          </p>
        )}

        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex flex-wrap items-center gap-2">
            <Button
              type="submit"
              size="sm"
              isDisabled={stars < 1 || deleteRating.isPending}
              isPending={rateGroup.isPending}
            >
              {hasExistingRating ? 'به‌روزرسانی امتیاز' : 'ثبت امتیاز'}
            </Button>

            {saved && (
              <span className="inline-flex items-center gap-1 text-xs font-bold text-success">
                <Check className="size-3.5" aria-hidden="true" />
                ثبت شد
              </span>
            )}
          </div>

          {hasExistingRating && (
            <Button
              type="button"
              variant="ghost"
              size="sm"
              isDisabled={rateGroup.isPending}
              isPending={deleteRating.isPending}
              onPress={() => deleteRating.mutate({teamId})}
              className="text-danger hover:bg-danger-soft hover:text-danger"
            >
              <Trash2 className="size-3.5" aria-hidden="true" />
              حذف امتیاز
            </Button>
          )}
        </div>
      </form>
    </Card>
  );
};
