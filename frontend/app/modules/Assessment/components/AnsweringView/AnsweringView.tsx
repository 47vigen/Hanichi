import {useAtom} from 'jotai';
import {AlertCircle, ArrowLeft, ArrowRight, Check, HelpCircle, Send} from 'lucide-react';
import {useMemo} from 'react';
import {
  Label,
  Radio,
  RadioGroup,
  TextArea,
  TextField as AriaTextField,
  ToggleButton
} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import {useSubmitAnswers} from '@API/Proxy/endpoints/assessment/assessment';
import type {AnswerConfidence, Assessment, AssessmentQuestion} from '@API/Proxy/types';
import {type AnswerDraftItem, getAnswersDraftAtom, INITIAL_ANSWERS_DRAFT} from '@Assessment/hooks';
import {MarkdownContent} from '@Reader/components/MarkdownContent';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Chip} from '@components/ui/Chip';
import {ProgressBar} from '@components/ui/ProgressBar';
import {toFaNumber} from '@utils/number';

const CONFIDENCE_OPTIONS: ReadonlyArray<{value: AnswerConfidence; label: string}> = [
  {value: 'sure', label: 'مطمئنم'},
  {value: 'unsure', label: 'شک دارم'},
  {value: 'guess', label: 'حدس می‌زنم'}
];

const EMPTY_ANSWER: AnswerDraftItem = {
  choiceIndex: null,
  text: null,
  dontKnow: false
};

const isQuestionAnswered = (question: AssessmentQuestion, entry?: AnswerDraftItem): boolean => {
  if (!entry) return false;
  if (entry.dontKnow) return true;
  if (question.kind === 'single_choice') {
    return entry.choiceIndex !== null && entry.choiceIndex !== undefined;
  }
  return Boolean(entry.text && entry.text.trim().length > 0);
};

export type AnsweringViewProps = {
  projectId: string;
  assessment: Assessment;
  onSubmitted: (assessment: Assessment, headers: Headers) => void;
};

export const AnsweringView = ({projectId, assessment, onSubmitted}: AnsweringViewProps) => {
  const draftAtom = useMemo(() => getAnswersDraftAtom(assessment.id), [assessment.id]);
  const [draft, setDraft] = useAtom(draftAtom);

  const sortedQuestions = useMemo(
    () => [...assessment.questions].sort((a, b) => a.position - b.position),
    [assessment.questions]
  );

  const conceptTitleById = useMemo(() => {
    const map = new Map<string, string>();
    for (const concept of assessment.concepts) {
      map.set(concept.id, concept.title);
    }
    return map;
  }, [assessment.concepts]);

  const totalQuestions = sortedQuestions.length;
  const step = Math.max(0, Math.min(draft.step, totalQuestions));
  const isReview = step >= totalQuestions;
  const currentQuestion = isReview ? null : sortedQuestions[step];

  const submitMutation = useSubmitAnswers({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 202) {
          setDraft(INITIAL_ANSWERS_DRAFT);
          onSubmitted(res.data, res.headers);
        }
      }
    }
  });

  const setStep = (nextStep: number) => {
    setDraft((prev) => ({
      ...prev,
      step: Math.max(0, Math.min(nextStep, totalQuestions))
    }));
  };

  const updateAnswer = (questionId: string, updater: (prev: AnswerDraftItem) => AnswerDraftItem) => {
    setDraft((prev) => ({
      ...prev,
      answers: {
        ...prev.answers,
        [questionId]: updater(prev.answers[questionId] ?? EMPTY_ANSWER)
      }
    }));
  };

  const unansweredQuestions = useMemo(
    () => sortedQuestions.filter((q) => !isQuestionAnswered(q, draft.answers[q.id])),
    [draft.answers, sortedQuestions]
  );

  const handleSubmit = () => {
    const answers = sortedQuestions.map((question) => {
      const entry = draft.answers[question.id];
      if (!entry) {
        return {
          questionId: question.id,
          dontKnow: false,
          skipped: true,
          choiceIndex: null,
          text: null,
          confidence: null
        };
      }
      if (entry.dontKnow) {
        return {
          questionId: question.id,
          dontKnow: true,
          skipped: false,
          choiceIndex: null,
          text: null,
          confidence: null
        };
      }
      if (question.kind === 'single_choice') {
        if (entry.choiceIndex === null || entry.choiceIndex === undefined) {
          return {
            questionId: question.id,
            dontKnow: false,
            skipped: true,
            choiceIndex: null,
            text: null,
            confidence: null
          };
        }
        return {
          questionId: question.id,
          dontKnow: false,
          skipped: false,
          choiceIndex: entry.choiceIndex,
          text: null,
          confidence: entry.confidence ?? 'sure'
        };
      }
      const trimmed = entry.text?.trim() ?? '';
      if (!trimmed) {
        return {
          questionId: question.id,
          dontKnow: false,
          skipped: true,
          choiceIndex: null,
          text: null,
          confidence: null
        };
      }
      return {
        questionId: question.id,
        dontKnow: false,
        skipped: false,
        choiceIndex: null,
        text: trimmed,
        confidence: entry.confidence ?? 'sure'
      };
    });

    submitMutation.mutate({projectId, data: {answers}});
  };

  const progressValue = isReview ? totalQuestions : step + 1;
  const progressText = isReview
    ? 'مرور نهایی'
    : `سؤال ${toFaNumber(step + 1)} از ${toFaNumber(totalQuestions)}`;

  return (
    <div className="mx-auto flex w-full max-w-2xl flex-col lg:max-w-3xl gap-6">
      <header className="flex flex-col gap-3">
        <div className="flex items-center justify-between gap-3">
          <span className="text-xs font-bold text-ink-soft">{progressText}</span>
          {currentQuestion && conceptTitleById.get(currentQuestion.conceptId) && (
            <Badge variant="neutral">
              <BidiText>{conceptTitleById.get(currentQuestion.conceptId)}</BidiText>
            </Badge>
          )}
        </div>

        <ProgressBar
          aria-label="پیشرفت پاسخ‌گویی"
          value={progressValue}
          maxValue={Math.max(1, totalQuestions)}
          size="xs"
          tone="accent"
        />
      </header>

      {currentQuestion ? (
        (() => {
          const entry = draft.answers[currentQuestion.id] ?? EMPTY_ANSWER;
          const isDontKnow = entry.dontKnow;

          return (
            <Card className="flex flex-col gap-6 p-6 sm:p-8">
              <div className="[&>*:first-child]:mt-0 [&>*:last-child]:mb-0">
                <MarkdownContent content={currentQuestion.prompt} />
              </div>

              {currentQuestion.kind === 'single_choice' ? (
                <RadioGroup
                  aria-label="گزینه‌های پاسخ"
                  value={
                    !isDontKnow && entry.choiceIndex !== null && entry.choiceIndex !== undefined
                      ? String(entry.choiceIndex)
                      : ''
                  }
                  isDisabled={isDontKnow}
                  onChange={(value) =>
                    updateAnswer(currentQuestion.id, (prev) => ({
                      choiceIndex: Number(value),
                      text: null,
                      dontKnow: false,
                      confidence: prev.confidence ?? 'sure'
                    }))
                  }
                  className={cn('flex flex-col gap-3 transition-opacity', isDontKnow && 'opacity-50')}
                >
                  {currentQuestion.options.map((option, index) => (
                    <Radio
                      key={`${currentQuestion.id}-${index}`}
                      value={String(index)}
                      className={({isSelected, isFocusVisible, isDisabled}) =>
                        cn(
                          'flex w-full items-center gap-4 rounded-card border-2 px-5 py-4 text-start transition outline-none',
                          isDisabled ? 'cursor-not-allowed' : 'cursor-pointer pressed:scale-[0.99]',
                          isSelected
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
                              'grid size-6 shrink-0 place-items-center rounded-full border-2 transition',
                              isSelected ? 'border-accent bg-accent text-white' : 'border-line bg-paper'
                            )}
                          >
                            {isSelected && <Check className="size-3.5 stroke-[3]" />}
                          </span>
                          <span className="min-w-0 flex-1 text-base leading-relaxed text-ink">
                            <BidiText>{option}</BidiText>
                          </span>
                        </>
                      )}
                    </Radio>
                  ))}
                </RadioGroup>
              ) : (
                <AriaTextField
                  value={isDontKnow ? '' : (entry.text ?? '')}
                  isDisabled={isDontKnow}
                  onChange={(value) =>
                    updateAnswer(currentQuestion.id, (prev) => ({
                      choiceIndex: null,
                      text: value,
                      dontKnow: false,
                      confidence: prev.confidence ?? 'sure'
                    }))
                  }
                  className={cn('flex flex-col gap-2 transition-opacity', isDontKnow && 'opacity-50')}
                >
                  <Label className="text-sm font-semibold text-ink-soft">پاسخ کوتاه تو</Label>
                  <TextArea
                    dir="rtl"
                    rows={5}
                    maxLength={4000}
                    placeholder="پاسخت را اینجا بنویس… (لازم نیست رسمی یا طولانی باشد)"
                    className="w-full resize-y rounded-2xl border-2 border-line bg-paper/50 p-4 text-base leading-relaxed text-ink outline-none transition placeholder:text-ink-soft/60 focus:border-ink focus:bg-surface disabled:cursor-not-allowed"
                  />
                </AriaTextField>
              )}

              {!isDontKnow && isQuestionAnswered(currentQuestion, entry) && (
                <div className="flex flex-wrap items-center justify-between gap-2 rounded-2xl border border-line bg-paper/55 px-4 py-3">
                  <span className="text-xs font-semibold text-ink-soft">
                    چقدر از پاسخت مطمئنی؟ (اگر حدس زدی بگو تا این مبحث اشتباهی از برنامه‌ات حذف نشود)
                  </span>
                  <div className="flex flex-wrap gap-1.5">
                    {CONFIDENCE_OPTIONS.map((opt) => (
                      <Chip
                        key={opt.value}
                        variant={(entry.confidence ?? 'sure') === opt.value ? 'selected' : 'subtle'}
                        onPress={() =>
                          updateAnswer(currentQuestion.id, (prev) => ({
                            ...prev,
                            confidence: opt.value
                          }))
                        }
                      >
                        {opt.label}
                      </Chip>
                    ))}
                  </div>
                </div>
              )}

              <div className="flex flex-wrap items-center justify-between gap-3 border-t border-line pt-4">
                <ToggleButton
                  isSelected={isDontKnow}
                  onChange={(selected) =>
                    updateAnswer(currentQuestion.id, (prev) =>
                      selected ? {choiceIndex: null, text: null, dontKnow: true} : {...prev, dontKnow: false}
                    )
                  }
                  className={({isSelected, isFocusVisible}) =>
                    cn(
                      'inline-flex h-10 cursor-pointer items-center gap-2 rounded-full border-2 px-4 text-sm font-bold transition outline-none',
                      isSelected
                        ? 'border-ink bg-ink text-paper'
                        : 'border-line bg-paper text-ink-soft hover:border-ink/40 hover:text-ink',
                      isFocusVisible && 'ring-4 ring-accent/30'
                    )
                  }
                >
                  <HelpCircle className="size-4" />
                  نمی‌دونم
                </ToggleButton>

                <div className="flex items-center gap-2">
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    isDisabled={step === 0}
                    onPress={() => setStep(step - 1)}
                  >
                    <ArrowRight className="size-4" />
                    قبلی
                  </Button>
                  <Button type="button" variant="primary" size="sm" onPress={() => setStep(step + 1)}>
                    {step === totalQuestions - 1 ? 'مرور و ارسال' : 'بعدی'}
                    <ArrowLeft className="size-4" />
                  </Button>
                </div>
              </div>
            </Card>
          );
        })()
      ) : (
        <Card className="flex flex-col gap-6 p-6 sm:p-8">
          <div className="flex flex-col gap-1.5">
            <h1 className="text-2xl font-black tracking-tight text-ink">مرور نهایی پیش از ارسال</h1>
            <p className="text-sm leading-relaxed text-ink-soft">
              به {toFaNumber(totalQuestions - unansweredQuestions.length)} از {toFaNumber(totalQuestions)}{' '}
              سؤال پاسخ داده‌ای.
            </p>
          </div>

          {unansweredQuestions.length > 0 ? (
            <div className="flex flex-col gap-3 rounded-2xl border border-accent/35 bg-accent-soft/30 p-4">
              <div className="flex items-center gap-2 text-sm font-bold text-ink">
                <AlertCircle className="size-4 shrink-0 text-accent" />
                <span>
                  {toFaNumber(unansweredQuestions.length)} سؤال هنوز پاسخ داده نشده است (به‌عنوان «رد شده» ثبت
                  می‌شوند و امتیاز منفی ندارند):
                </span>
              </div>
              <ul className="flex flex-col gap-2">
                {unansweredQuestions.map((question) => {
                  const questionIndex = sortedQuestions.findIndex((q) => q.id === question.id);
                  const conceptTitle = conceptTitleById.get(question.conceptId);
                  return (
                    <li
                      key={question.id}
                      className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-line bg-surface px-3.5 py-2.5 text-sm"
                    >
                      <div className="flex items-center gap-2">
                        <span className="font-bold text-ink">سؤال {toFaNumber(questionIndex + 1)}</span>
                        {conceptTitle && (
                          <span className="text-xs text-ink-soft">
                            — <BidiText>{conceptTitle}</BidiText>
                          </span>
                        )}
                      </div>
                      <Button type="button" variant="ghost" size="sm" onPress={() => setStep(questionIndex)}>
                        پاسخ دادن
                      </Button>
                    </li>
                  );
                })}
              </ul>
            </div>
          ) : (
            <div className="flex items-center gap-2.5 rounded-2xl border border-emerald-200 bg-emerald-50/70 p-4 text-sm font-semibold text-emerald-900">
              <Check className="size-4 shrink-0 text-emerald-700" />
              <span>همه‌ی سؤال‌ها وضعیت مشخصی دارند و آماده‌ی ارسال هستند.</span>
            </div>
          )}

          <div className="flex flex-wrap gap-2">
            {sortedQuestions.map((question, index) => {
              const entry = draft.answers[question.id];
              const answered = isQuestionAnswered(question, entry);
              return (
                <Button
                  key={question.id}
                  type="button"
                  variant="ghost"
                  size="sm"
                  onPress={() => setStep(index)}
                  className={cn(
                    'h-9 border px-3 text-xs',
                    answered
                      ? entry?.dontKnow
                        ? 'border-line bg-paper text-ink-soft'
                        : 'border-ink/20 bg-surface text-ink'
                      : 'border-accent/50 bg-accent-soft/40 text-accent'
                  )}
                >
                  سؤال {toFaNumber(index + 1)}
                </Button>
              );
            })}
          </div>

          {submitMutation.error && (
            <div className="flex items-start gap-2.5 rounded-2xl border border-danger/30 bg-red-50/60 p-4 text-sm text-danger">
              <AlertCircle className="mt-0.5 size-4 shrink-0" />
              <p>
                {submitMutation.error.status === 429
                  ? 'سهمیه‌ی رایگان امروزت تمام شده است. لطفاً فردا امتحان کن یا کلید شخصی خودت را وارد کن.'
                  : submitMutation.error.message}
              </p>
            </div>
          )}

          <div className="flex flex-wrap items-center justify-between gap-3 border-t border-line pt-4">
            <Button
              type="button"
              variant="ghost"
              size="md"
              isDisabled={submitMutation.isPending}
              onPress={() => setStep(totalQuestions - 1)}
            >
              <ArrowRight className="size-4" />
              بازگشت به سؤال آخر
            </Button>

            <Button
              type="button"
              variant="primary"
              size="md"
              isDisabled={submitMutation.isPending}
              onPress={handleSubmit}
            >
              <Send className="size-4" />
              {submitMutation.isPending ? 'در حال ارسال…' : 'ارسال پاسخ‌ها'}
            </Button>
          </div>
        </Card>
      )}
    </div>
  );
};
