import {format} from 'date-fns-jalali';
import {Pencil, Sparkles} from 'lucide-react';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Chip} from '@components/ui/Chip';

import type {OnboardingDraft} from '../../hooks';
import type {OnboardingQuestion} from '../../types';

type SummaryStepProps = {
  questions: OnboardingQuestion[];
  draft: OnboardingDraft;
  onEditStep: (stepIndex: number) => void;
  onSubmit: () => void;
  isSubmitting: boolean;
  errorMessage?: string | null;
};

const formatDeadline = (isoDate: string): string => {
  const parsed = new Date(`${isoDate}T00:00:00`);
  if (Number.isNaN(parsed.getTime())) return isoDate;
  return format(parsed, 'd MMMM yyyy');
};

export const SummaryStep = ({
  questions,
  draft,
  onEditStep,
  onSubmit,
  isSubmitting,
  errorMessage
}: SummaryStepProps) => (
  <div className="flex flex-col gap-6">
    <div className="flex flex-col gap-2">
      <span className="grid size-12 place-items-center rounded-2xl bg-accent-soft text-accent">
        <Sparkles className="size-6" />
      </span>
      <h1 className="mt-1 text-2xl font-black tracking-tight sm:text-3xl">پروفایل یادگیری‌ات آماده است</h1>
      <p className="text-base text-ink-soft">
        یک نگاه سریع به پاسخ‌هایت بینداز. هر وقت بخواهی می‌توانی دوباره این بخش را تغییر دهی.
      </p>
    </div>

    <Card className="divide-y divide-line p-0">
      {questions.map((question, index) => {
        const answer = draft[question.field];

        return (
          <div key={question.field} className="flex items-start justify-between gap-4 p-4 sm:p-5">
            <div className="flex min-w-0 flex-1 flex-col gap-1.5">
              <span className="text-xs font-semibold text-ink-soft">{question.title}</span>

              {question.kind === 'single' && (
                <div className="flex flex-wrap items-center gap-2 text-sm font-bold text-ink">
                  {(() => {
                    const matched = question.options.find((opt) => opt.value === answer);
                    if (!matched) return <span className="font-normal text-ink-soft">پاسخ داده نشده</span>;
                    return (
                      <>
                        {matched.emoji && <span aria-hidden>{matched.emoji}</span>}
                        <span>{matched.label}</span>
                        {question.field === 'seriousness' &&
                          draft.seriousness === 'deadline' &&
                          draft.deadline && (
                            <span className="rounded-full bg-accent-soft px-2.5 py-0.5 text-xs font-bold text-accent">
                              تا {formatDeadline(draft.deadline)}
                            </span>
                          )}
                      </>
                    );
                  })()}
                </div>
              )}

              {question.kind === 'multi' && (
                <div className="flex flex-wrap gap-1.5">
                  {Array.isArray(answer) && answer.length > 0 ? (
                    answer.map((val) => {
                      const matched = question.options.find((opt) => opt.value === val);
                      return (
                        <Chip key={String(val)} variant="subtle" className="py-1 text-xs">
                          {matched?.emoji ? `${matched.emoji} ` : ''}
                          {matched?.label ?? String(val)}
                        </Chip>
                      );
                    })
                  ) : (
                    <span className="text-sm text-ink-soft">پاسخ داده نشده</span>
                  )}
                </div>
              )}

              {question.kind === 'tags' && (
                <div className="flex flex-wrap gap-1.5">
                  {Array.isArray(answer) && answer.length > 0 ? (
                    answer.map((tag) => (
                      <Chip key={tag} variant="subtle" className="py-1 text-xs">
                        <BidiText>{tag}</BidiText>
                      </Chip>
                    ))
                  ) : (
                    <span className="text-sm text-ink-soft">موردی اضافه نشده</span>
                  )}
                </div>
              )}
            </div>

            <Button
              type="button"
              variant="ghost"
              size="sm"
              onPress={() => onEditStep(index)}
              aria-label={`ویرایش ${question.title}`}
              className="shrink-0 px-2.5"
            >
              <Pencil className="size-3.5" />
              <span className="hidden sm:inline">ویرایش</span>
            </Button>
          </div>
        );
      })}
    </Card>

    {errorMessage && (
      <p role="alert" className="rounded-2xl border border-danger/20 bg-red-50 px-4 py-3 text-sm text-danger">
        {errorMessage}
      </p>
    )}

    <Button
      size="lg"
      block
      className="md:w-auto md:min-w-60 md:self-end"
      onPress={onSubmit}
      isPending={isSubmitting}
    >
      بساز برنامه‌ام
    </Button>
  </div>
);
