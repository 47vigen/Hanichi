import {useQueryClient} from '@tanstack/react-query';
import {AlertCircle, CheckCircle2, Loader2, Pencil, Star} from 'lucide-react';
import {type FormEvent, useId, useState} from 'react';
import {cn} from 'tailwind-variants';

import {getGetPlanQueryKey, getGetTaskQueryKey, usePutStepFeedback} from '@API/Proxy/endpoints/plan/plan';
import {getGetTodayQueryKey} from '@API/Proxy/endpoints/today/today';
import type {StepFeedback} from '@API/Proxy/types';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {ApiError} from '@libs/Http';
import {toFaNumber} from '@utils/number';

export type StepFeedbackCardProps = {
  stepId: string;
  projectId?: string;
  taskId?: string;
  initialFeedback?: StepFeedback | null;
  compact?: boolean;
  onSaved?: (fb: StepFeedback) => void;
  className?: string;
};

const RATING_LABELS: Record<number, string> = {
  1: 'ضعیف',
  2: 'نیاز به بهبود',
  3: 'معمولی',
  4: 'خوب',
  5: 'عالی'
};

const STARS = [1, 2, 3, 4, 5] as const;

const StepFeedbackCardContent = ({
  stepId,
  projectId,
  taskId,
  initialFeedback,
  compact = false,
  onSaved,
  className
}: StepFeedbackCardProps) => {
  const queryClient = useQueryClient();
  const commentId = useId();

  const [savedFeedback, setSavedFeedback] = useState<StepFeedback | null>(initialFeedback ?? null);
  const [isEditing, setIsEditing] = useState(!initialFeedback);
  const [rating, setRating] = useState<number>(initialFeedback?.rating ?? 0);
  const [hoverRating, setHoverRating] = useState<number | null>(null);
  const [comment, setComment] = useState<string>(initialFeedback?.comment ?? '');
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  const putFeedback = usePutStepFeedback();

  const activeRating = hoverRating ?? rating;
  const activeLabel = activeRating > 0 ? RATING_LABELS[activeRating] : null;

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (rating < 1 || rating > 5 || putFeedback.isPending) return;

    setErrorMessage(null);
    try {
      const res = await putFeedback.mutateAsync({
        stepId,
        data: {rating, comment: comment.trim()}
      });
      if (res.status !== 200) {
        setErrorMessage('ثبت بازخورد انجام نشد. دوباره تلاش کن.');
        return;
      }

      const nextFeedback = res.data;
      setSavedFeedback(nextFeedback);
      setRating(nextFeedback.rating);
      setComment(nextFeedback.comment);
      setIsEditing(false);
      onSaved?.(nextFeedback);

      const invalidations: Promise<void>[] = [
        queryClient.invalidateQueries({queryKey: getGetTodayQueryKey()})
      ];
      if (projectId) {
        invalidations.push(queryClient.invalidateQueries({queryKey: getGetPlanQueryKey(projectId)}));
      }
      if (taskId) {
        invalidations.push(queryClient.invalidateQueries({queryKey: getGetTaskQueryKey(taskId)}));
      }
      await Promise.all(invalidations);
    } catch (err) {
      setErrorMessage(err instanceof ApiError ? err.message : 'ثبت بازخورد انجام نشد. دوباره تلاش کن.');
    }
  };

  const handleStartEdit = () => {
    setRating(savedFeedback?.rating ?? 0);
    setComment(savedFeedback?.comment ?? '');
    setHoverRating(null);
    setErrorMessage(null);
    setIsEditing(true);
  };

  const handleCancelEdit = () => {
    if (!savedFeedback) return;
    setRating(savedFeedback.rating);
    setComment(savedFeedback.comment);
    setHoverRating(null);
    setErrorMessage(null);
    setIsEditing(false);
  };

  if (savedFeedback && !isEditing) {
    return (
      <Card
        className={cn(
          'flex flex-col gap-2.5 border-amber-200/70 bg-amber-50/35',
          compact ? 'p-4' : 'p-5 sm:p-6',
          className
        )}
      >
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex flex-wrap items-center gap-2.5">
            <div
              className="flex items-center gap-0.5"
              aria-label={`امتیاز ${toFaNumber(savedFeedback.rating)} از ۵`}
            >
              {STARS.map((value) => (
                <Star
                  key={value}
                  aria-hidden="true"
                  className={cn(
                    compact ? 'size-4' : 'size-4.5',
                    value <= savedFeedback.rating ? 'fill-amber-400 text-amber-500' : 'text-ink-soft/30'
                  )}
                />
              ))}
            </div>
            <span className="inline-flex items-center gap-1.5 text-xs font-semibold text-emerald-700">
              <CheckCircle2 className="size-3.5 shrink-0" />
              ثبت شد — در قدم‌های بعدی لحاظ می‌شه
            </span>
          </div>

          <Button
            type="button"
            variant="ghost"
            size="sm"
            onPress={handleStartEdit}
            className="h-8 px-2.5 text-xs"
          >
            <Pencil className="size-3.5" />
            ویرایش
          </Button>
        </div>

        {savedFeedback.comment.trim() && (
          <p className="text-sm leading-relaxed text-ink">
            <BidiText>{savedFeedback.comment.trim()}</BidiText>
          </p>
        )}
      </Card>
    );
  }

  return (
    <Card
      className={cn(
        'flex flex-col border-amber-200/70 bg-amber-50/30',
        compact ? 'gap-3.5 p-4' : 'gap-4 p-5 sm:p-6',
        className
      )}
    >
      <div className="flex flex-col gap-1">
        <h3 className={cn('font-black text-ink', compact ? 'text-sm' : 'text-base')}>این قدم چطور بود؟</h3>
        <p className="text-xs leading-relaxed text-ink-soft">
          امتیاز و نظرت مستقیم روی ساخت قدم‌های بعدی همین پروژه و پروژه‌های آینده‌ت اثر می‌ذاره.
        </p>
      </div>

      <form onSubmit={(event) => void handleSubmit(event)} className="flex flex-col gap-3.5">
        <div className="flex flex-wrap items-center gap-3">
          <div
            role="group"
            aria-label="امتیاز به این قدم"
            onMouseLeave={() => setHoverRating(null)}
            className="flex items-center gap-1"
          >
            {STARS.map((value) => {
              const isFilled = value <= activeRating;
              return (
                <button
                  key={value}
                  type="button"
                  disabled={putFeedback.isPending}
                  aria-label={`${toFaNumber(value)} ستاره`}
                  aria-pressed={rating === value}
                  onMouseEnter={() => setHoverRating(value)}
                  onFocus={() => setHoverRating(value)}
                  onBlur={() => setHoverRating(null)}
                  onClick={() => {
                    setRating(value);
                    if (errorMessage) setErrorMessage(null);
                  }}
                  className={cn(
                    'grid cursor-pointer place-items-center rounded-xl transition outline-none hover:scale-110 focus-visible:ring-4 focus-visible:ring-accent/30 disabled:cursor-not-allowed disabled:opacity-50',
                    compact ? 'size-8' : 'size-9'
                  )}
                >
                  <Star
                    aria-hidden="true"
                    className={cn(
                      compact ? 'size-5' : 'size-6',
                      'transition-colors',
                      isFilled ? 'fill-amber-400 text-amber-500' : 'text-ink-soft/35 hover:text-amber-400'
                    )}
                  />
                </button>
              );
            })}
          </div>

          {activeLabel && (
            <span className="text-xs font-bold text-amber-700">
              {toFaNumber(activeRating)} از ۵ · {activeLabel}
            </span>
          )}
        </div>

        <div className="flex flex-col gap-1.5">
          <label htmlFor={commentId} className="text-xs font-bold text-ink">
            چی خوب بود یا چی بد بود؟ (اختیاری)
          </label>
          <textarea
            id={commentId}
            value={comment}
            onChange={(event) => setComment(event.target.value)}
            disabled={putFeedback.isPending}
            rows={compact ? 2 : 3}
            maxLength={2000}
            dir="rtl"
            placeholder="مثلاً: مثال‌های کدش عالی بود / خیلی تئوری بود و تمرین بیشتری می‌خواستم…"
            className="w-full resize-y rounded-2xl border border-line bg-surface px-3.5 py-2.5 text-sm leading-relaxed text-ink outline-none transition placeholder:text-ink-soft/60 focus:border-ink disabled:opacity-60"
          />
        </div>

        {errorMessage && (
          <div
            role="alert"
            className="flex items-start gap-2 rounded-2xl border border-danger/20 bg-red-50 px-3.5 py-2.5 text-xs text-danger"
          >
            <AlertCircle className="mt-0.5 size-4 shrink-0" />
            <span>{errorMessage}</span>
          </div>
        )}

        <div className="flex flex-wrap items-center justify-end gap-2">
          {savedFeedback && (
            <Button
              type="button"
              variant="ghost"
              size="sm"
              isDisabled={putFeedback.isPending}
              onPress={handleCancelEdit}
            >
              انصراف
            </Button>
          )}
          <Button type="submit" variant="accent" size="sm" isDisabled={rating < 1 || putFeedback.isPending}>
            {putFeedback.isPending && <Loader2 className="size-3.5 animate-spin" />}
            {savedFeedback ? 'ذخیره‌ی تغییرات' : 'ثبت بازخورد'}
          </Button>
        </div>
      </form>
    </Card>
  );
};

export const StepFeedbackCard = (props: StepFeedbackCardProps) => {
  const resetKey = `${props.stepId}:${props.initialFeedback?.updatedAt ?? ''}`;
  return <StepFeedbackCardContent key={resetKey} {...props} />;
};
