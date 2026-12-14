import {
  AlertCircle,
  AlertTriangle,
  ArrowLeft,
  Check,
  CheckCircle2,
  Loader2,
  Send,
  XCircle
} from 'lucide-react';
import {useMemo, useState} from 'react';
import {Label, Radio, RadioGroup, TextArea, TextField as AriaTextField} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import {useAnswerQuizItem} from '@API/Proxy/endpoints/practice/practice';
import type {QuizAnswerInput, QuizItem} from '@API/Proxy/types';
import {QUIZ_COPY} from '@Practice/constants';
import {countClozeBlanks} from '@Practice/utils/cloze';
import {MarkdownContent} from '@Reader/components/MarkdownContent';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {ProgressBar} from '@components/ui/ProgressBar';
import {toFaNumber} from '@utils/number';

import {ClozePromptInput} from './ClozePromptInput';

export type QuizItemViewProps = {
  item: QuizItem;
  index: number;
  total: number;
  isLast: boolean;
  onAnswered: (updatedItem: QuizItem) => void;
  onNext: () => void;
};

/**
 * Renders one daily-quiz item (choice, cloze, or short answer), submits the answer,
 * and shows inline grading feedback (with a pending state for background-graded short answers).
 */
export const QuizItemView = ({item, index, total, isLast, onAnswered, onNext}: QuizItemViewProps) => {
  const blankCount = useMemo(
    () => (item.kind === 'cloze' ? countClozeBlanks(item.prompt) : 0),
    [item.kind, item.prompt]
  );

  const [selectedChoice, setSelectedChoice] = useState<string>(
    item.answerChoiceIndex !== null && item.answerChoiceIndex !== undefined
      ? String(item.answerChoiceIndex)
      : ''
  );
  const [clozeValues, setClozeValues] = useState<string[]>(() => {
    if (item.answerText) {
      const parts = item.answerText.split('، '); // the backend joins cloze answers with «، »
      return Array.from({length: blankCount}, (_, i) => parts[i] ?? '');
    }
    return Array.from({length: blankCount}, () => '');
  });
  const [shortText, setShortText] = useState(item.answerText ?? '');

  const answerMutation = useAnswerQuizItem({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 200) {
          onAnswered(res.data);
        }
      }
    }
  });

  const isUnanswered = item.gradingStatus === 'unanswered';
  const isPendingGrade = item.gradingStatus === 'pending';
  const isGraded = item.gradingStatus === 'graded';
  const isFailedGrade = item.gradingStatus === 'failed';

  const canSubmit = useMemo(() => {
    if (!isUnanswered || answerMutation.isPending) return false;
    if (item.kind === 'choice') return selectedChoice !== '';
    if (item.kind === 'cloze') return clozeValues.some((v) => v.trim().length > 0);
    return shortText.trim().length > 0;
  }, [answerMutation.isPending, clozeValues, isUnanswered, item.kind, selectedChoice, shortText]);

  const handleSubmit = () => {
    if (!canSubmit) return;
    let data: QuizAnswerInput;
    if (item.kind === 'choice') {
      data = {choiceIndex: Number(selectedChoice)};
    } else if (item.kind === 'cloze') {
      data = {texts: clozeValues.map((v) => v.trim())};
    } else {
      data = {text: shortText.trim()};
    }
    answerMutation.mutate({quizItemId: item.id, data});
  };

  const isPartial = isGraded && item.correct === false && (item.score ?? 0) > 0;
  const correctChoiceText =
    item.kind === 'choice' &&
    item.correctChoiceIndex !== null &&
    item.correctChoiceIndex !== undefined &&
    item.choices
      ? item.choices[item.correctChoiceIndex]
      : null;

  return (
    <div className="mx-auto flex w-full max-w-2xl flex-col gap-6 lg:max-w-3xl">
      <header className="flex flex-col gap-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <span className="text-xs font-bold text-ink-soft">
            {QUIZ_COPY.questionProgressPrefix} {toFaNumber(index + 1)} {QUIZ_COPY.of} {toFaNumber(total)}
          </span>

          <div className="flex flex-wrap items-center gap-2">
            {item.fromWeakMark && (
              <Badge variant="accent">
                <AlertTriangle className="size-3" />
                {QUIZ_COPY.weakMarkChip}
              </Badge>
            )}
            {item.conceptTitle && (
              <Badge variant="neutral">
                <BidiText>{item.conceptTitle}</BidiText>
              </Badge>
            )}
          </div>
        </div>

        <ProgressBar
          aria-label="پیشرفت آزمون"
          value={index + 1}
          maxValue={Math.max(1, total)}
          size="xs"
          tone="accent"
        />
      </header>

      <Card className="flex flex-col gap-6 p-6 sm:p-8">
        {/* Prompt + Input */}
        {item.kind === 'cloze' ? (
          <ClozePromptInput
            prompt={item.prompt}
            values={clozeValues}
            onChange={(blankIdx, value) =>
              setClozeValues((prev) => prev.map((v, i) => (i === blankIdx ? value : v)))
            }
            disabled={!isUnanswered || answerMutation.isPending}
            gradedCorrect={isGraded ? item.correct : null}
          />
        ) : (
          <div className="[&>*:first-child]:mt-0 [&>*:last-child]:mb-0">
            <MarkdownContent content={item.prompt} />
          </div>
        )}

        {item.kind === 'choice' && item.choices && (
          <RadioGroup
            aria-label="گزینه‌های پاسخ"
            value={selectedChoice}
            isDisabled={!isUnanswered || answerMutation.isPending}
            onChange={setSelectedChoice}
            className="flex flex-col gap-3"
          >
            {item.choices.map((option, choiceIdx) => {
              const isCorrectChoice = isGraded && item.correctChoiceIndex === choiceIdx;
              const isPickedWrong =
                isGraded && item.answerChoiceIndex === choiceIdx && item.correctChoiceIndex !== choiceIdx;

              return (
                <Radio
                  key={`${item.id}-${choiceIdx}`}
                  value={String(choiceIdx)}
                  className={({isSelected, isFocusVisible, isDisabled}) =>
                    cn(
                      'flex w-full items-center gap-4 rounded-card border-2 px-5 py-4 text-start transition-[transform,border-color,background-color] duration-150 ease-out outline-none',
                      isDisabled ? 'cursor-default' : 'cursor-pointer pressed:scale-[0.99]',
                      isCorrectChoice
                        ? 'border-emerald-500 bg-success-soft/60'
                        : isPickedWrong
                          ? 'motion-shake border-danger bg-danger-soft/50'
                          : isSelected
                            ? 'border-accent bg-accent-soft/60 shadow-[0_1px_0_rgba(232,89,12,0.12)]'
                            : 'border-line bg-surface hover:border-ink/30',
                      isFocusVisible && 'ring-4 ring-accent/30'
                    )
                  }
                >
                  {({isSelected}) => (
                    <>
                      <span
                        aria-hidden
                        className={cn(
                          'grid size-6 shrink-0 place-items-center rounded-full border-2 transition-colors duration-150',
                          isCorrectChoice
                            ? 'border-emerald-600 bg-emerald-600 text-white'
                            : isPickedWrong
                              ? 'border-danger bg-danger text-white'
                              : isSelected
                                ? 'border-accent bg-accent text-white'
                                : 'border-line bg-paper'
                        )}
                      >
                        {(isSelected || isCorrectChoice) && (
                          <Check className="motion-check-pop size-3.5 stroke-[3]" />
                        )}
                      </span>
                      <span className="min-w-0 flex-1 text-base leading-relaxed text-ink">
                        <BidiText>{option}</BidiText>
                      </span>
                    </>
                  )}
                </Radio>
              );
            })}
          </RadioGroup>
        )}

        {item.kind === 'short' && (
          <AriaTextField
            value={shortText}
            isDisabled={!isUnanswered || answerMutation.isPending}
            onChange={setShortText}
            className="flex flex-col gap-2"
          >
            <Label className="text-sm font-semibold text-ink-soft">{QUIZ_COPY.shortLabel}</Label>
            <TextArea
              dir="rtl"
              rows={4}
              maxLength={4000}
              placeholder={QUIZ_COPY.shortPlaceholder}
              className="w-full resize-y rounded-2xl border-2 border-line bg-paper/50 p-4 text-base leading-relaxed text-ink transition outline-none placeholder:text-ink-soft/60 focus:border-ink focus:bg-surface disabled:cursor-not-allowed disabled:opacity-80"
            />
          </AriaTextField>
        )}

        {/* Inline grading state */}
        {isPendingGrade && (
          <div className="flex items-center gap-3 rounded-2xl border border-accent/30 bg-accent-soft/40 p-4 text-sm font-semibold text-ink">
            <Loader2 className="size-4 shrink-0 animate-spin text-accent" />
            <span>{QUIZ_COPY.gradingPending}</span>
          </div>
        )}

        {isFailedGrade && (
          <div className="motion-rise flex items-center gap-2.5 rounded-2xl border border-danger/30 bg-danger-soft/50 p-4 text-sm font-semibold text-danger">
            <AlertCircle className="size-4 shrink-0" />
            <span>{QUIZ_COPY.gradingFailed}</span>
          </div>
        )}

        {isGraded && (
          <div
            className={cn(
              'motion-rise flex flex-col gap-3 rounded-2xl border p-5',
              item.correct
                ? 'border-emerald-200 bg-success-soft/60'
                : isPartial
                  ? 'border-accent/35 bg-accent-soft/40'
                  : 'border-danger/30 bg-danger-soft/50'
            )}
          >
            <div className="flex items-center gap-2 text-sm font-black">
              {item.correct ? (
                <>
                  <CheckCircle2 className="motion-check-pop size-4.5 shrink-0 text-success" />
                  <span className="text-success">{QUIZ_COPY.correctLabel}</span>
                </>
              ) : isPartial ? (
                <>
                  <AlertCircle className="size-4.5 shrink-0 text-accent" />
                  <span className="text-accent">{QUIZ_COPY.partialLabel}</span>
                </>
              ) : (
                <>
                  <XCircle className="motion-shake size-4.5 shrink-0 text-danger" />
                  <span className="text-danger">{QUIZ_COPY.wrongLabel}</span>
                </>
              )}
            </div>

            {!item.correct && (item.expectedAnswer || correctChoiceText) && (
              <div className="flex flex-wrap items-baseline gap-1.5 text-sm text-ink">
                <span className="font-bold text-ink-soft">{QUIZ_COPY.expectedAnswerLabel}</span>
                <span className="font-semibold">
                  <BidiText>{item.expectedAnswer ?? correctChoiceText ?? ''}</BidiText>
                </span>
              </div>
            )}

            {item.feedback?.trim() && (
              <div className="border-t border-black/5 pt-2.5 text-sm [&>*:first-child]:mt-0 [&>*:last-child]:mb-0">
                <MarkdownContent content={item.feedback} />
              </div>
            )}
          </div>
        )}

        {answerMutation.error && (
          <p role="alert" className="text-sm font-semibold text-danger">
            {answerMutation.error.message}
          </p>
        )}

        {/* Footer action */}
        <div className="flex items-center justify-end border-t border-line pt-4">
          {isUnanswered ? (
            <Button type="button" variant="primary" size="md" isDisabled={!canSubmit} onPress={handleSubmit}>
              <Send className="size-4" />
              {answerMutation.isPending ? QUIZ_COPY.submitting : QUIZ_COPY.submitAnswer}
            </Button>
          ) : (
            <Button type="button" variant="primary" size="md" isDisabled={isPendingGrade} onPress={onNext}>
              {isLast ? QUIZ_COPY.finishQuiz : QUIZ_COPY.nextItem}
              <ArrowLeft className="size-4" />
            </Button>
          )}
        </div>
      </Card>
    </div>
  );
};
