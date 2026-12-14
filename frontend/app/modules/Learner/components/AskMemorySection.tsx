import {useQueryClient} from '@tanstack/react-query';
import {Link} from '@tanstack/react-router';
import {
  Activity,
  AlertCircle,
  BookOpenCheck,
  Brain,
  Code2,
  ExternalLink,
  HelpCircle,
  Layers,
  Loader2,
  MessageSquareText,
  Send,
  Sparkles,
  Target,
  Trash2
} from 'lucide-react';
import {type ComponentType, type FormEvent, useEffect, useMemo, useState} from 'react';
import {cn} from 'tailwind-variants';

import {
  getListMemoryQuestionsQueryKey,
  useAskMemory,
  useDeleteMemoryQuestion,
  useGetMemoryQuestion,
  useListMemoryQuestions
} from '@API/Proxy/endpoints/learner/learner';
import type {MemoryEvidence, MemoryEvidenceKind, MemoryQuestion} from '@API/Proxy/types';
import {MarkdownContent} from '@Reader/components/MarkdownContent';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Chip} from '@components/ui/Chip';
import {formatRelativeTimeFa} from '@utils/date';
import {toFaNumber} from '@utils/number';

import {LearnerErrorAlert} from './LearnerErrorAlert';

const MIN_QUESTION_LENGTH = 3;
const MAX_QUESTION_LENGTH = 300;
const POLL_INTERVAL_MS = 3000;

const SUGGESTED_QUESTIONS: readonly string[] = [
  'کجا بیشتر اشتباه می‌کنم؟',
  'کدام مفهوم را باید مرور کنم؟',
  'بهترین زمان مطالعه‌ام کی است؟',
  'این هفته چقدر پیشرفت کردم؟'
];

const EVIDENCE_KIND_META: Record<
  MemoryEvidenceKind,
  {label: string; icon: ComponentType<{className?: string}>}
> = {
  memory_item: {label: 'حافظه', icon: Brain},
  activity: {label: 'فعالیت', icon: Activity},
  quiz: {label: 'آزمون', icon: HelpCircle},
  cards: {label: 'فلش‌کارت', icon: Layers},
  exercise: {label: 'تمرین', icon: Code2},
  reflection: {label: 'بازتاب', icon: MessageSquareText},
  assessment: {label: 'تعیین سطح', icon: Target}
};

type MemoryQuestionCardProps = {
  question: MemoryQuestion;
  isDeleting: boolean;
  onDelete: (questionId: string) => void;
};

const MemoryQuestionCard = ({question, isDeleting, onDelete}: MemoryQuestionCardProps) => {
  const queryClient = useQueryClient();
  const shouldPoll = question.status === 'updating';

  const pollQuery = useGetMemoryQuestion(question.id, {
    query: {
      enabled: shouldPoll,
      refetchInterval: (query) => {
        const res = query.state.data;
        if (res?.status === 200 && res.data.status !== 'updating') {
          return false;
        }
        return POLL_INTERVAL_MS;
      }
    }
  });

  const polledQuestion = pollQuery.data?.status === 200 ? pollQuery.data.data : undefined;
  const current = polledQuestion ?? question;

  useEffect(() => {
    if (shouldPoll && polledQuestion && polledQuestion.status !== 'updating') {
      void queryClient.invalidateQueries({queryKey: getListMemoryQuestionsQueryKey()});
    }
  }, [shouldPoll, polledQuestion, queryClient]);

  const createdRelative = formatRelativeTimeFa(current.createdAt);

  return (
    <article className="motion-fade flex flex-col gap-3 rounded-2xl border border-line/70 bg-paper/45 p-4 sm:p-5">
      <div className="flex items-start justify-between gap-3">
        <div className="flex min-w-0 flex-1 flex-col gap-1">
          <p className="text-sm font-black leading-relaxed text-ink">
            <BidiText>{current.question}</BidiText>
          </p>
          <span className="text-[11px] font-medium text-ink-soft">{createdRelative}</span>
        </div>

        <button
          type="button"
          disabled={isDeleting}
          onClick={() => onDelete(current.id)}
          aria-label="حذف پرسش"
          title="حذف پرسش"
          className="grid size-8 shrink-0 cursor-pointer place-items-center rounded-full text-ink-soft transition outline-none hover:bg-danger-soft hover:text-danger focus-visible:ring-2 focus-visible:ring-danger/40 disabled:opacity-40"
        >
          {isDeleting ? (
            <Loader2 className="size-3.5 animate-spin motion-reduce:animate-none" aria-hidden="true" />
          ) : (
            <Trash2 className="size-3.5" aria-hidden="true" />
          )}
        </button>
      </div>

      {current.status === 'updating' && (
        <div className="flex flex-col gap-2.5 rounded-xl border border-accent/25 bg-accent-soft/20 p-3.5">
          <div className="flex items-center gap-2 text-xs font-semibold text-accent">
            <Loader2 className="size-3.5 animate-spin motion-reduce:animate-none" aria-hidden="true" />
            <span>هنی در حال بررسی حافظه و فعالیت‌های اخیر توست…</span>
          </div>
          <div className="flex flex-col gap-2" aria-hidden="true">
            <div className="h-3 w-11/12 animate-pulse rounded-full bg-line/70 motion-reduce:animate-none" />
            <div className="h-3 w-4/5 animate-pulse rounded-full bg-line/70 motion-reduce:animate-none" />
            <div className="h-3 w-2/3 animate-pulse rounded-full bg-line/70 motion-reduce:animate-none" />
          </div>
        </div>
      )}

      {current.status === 'failed' && (
        <div
          role="alert"
          className="flex items-start gap-2 rounded-xl border border-danger/25 bg-danger-soft/60 px-3.5 py-2.5 text-xs text-danger"
        >
          <AlertCircle className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
          <span>
            {current.error?.trim() ? (
              <BidiText>{current.error.trim()}</BidiText>
            ) : (
              'پاسخ‌دهی به این پرسش با خطا روبه‌رو شد.'
            )}
          </span>
        </div>
      )}

      {current.status === 'ready' && current.answer?.trim() && (
        <div className="text-sm leading-relaxed text-ink [&>*:first-child]:mt-0 [&>*:last-child]:mb-0">
          <MarkdownContent content={current.answer} />
        </div>
      )}

      {current.status === 'ready' && current.evidence.length > 0 && (
        <div className="flex flex-col gap-1.5 border-t border-line/60 pt-3">
          <span className="text-xs font-bold text-ink-soft">بر اساس:</span>
          <ul className="flex flex-col gap-1.5">
            {current.evidence.map((ev: MemoryEvidence, idx: number) => {
              const meta = EVIDENCE_KIND_META[ev.kind] ?? {label: ev.kind, icon: BookOpenCheck};
              const Icon = meta.icon;
              return (
                <li key={`${ev.kind}-${idx}`} className="flex items-start gap-2 text-xs text-ink-soft">
                  <Icon className="mt-0.5 size-3.5 shrink-0 text-accent" aria-hidden="true" />
                  <span className="min-w-0 flex-1 leading-relaxed">
                    <BidiText>{ev.text}</BidiText>
                  </span>
                  {ev.projectId && (
                    <Link
                      to="/projects/$projectId"
                      params={{projectId: ev.projectId}}
                      className="inline-flex shrink-0 items-center gap-1 rounded-full border border-line bg-surface px-2 py-0.5 text-[11px] font-semibold text-ink transition hover:border-ink/40"
                    >
                      پروژه
                      <ExternalLink className="size-2.5" aria-hidden="true" />
                    </Link>
                  )}
                </li>
              );
            })}
          </ul>
        </div>
      )}
    </article>
  );
};

/** Interactive "Ask my memory" section with suggested chips, polling answers, evidence, and history. */
export const AskMemorySection = () => {
  const queryClient = useQueryClient();
  const [questionText, setQuestionText] = useState('');
  const [deletingId, setDeletingId] = useState<string | null>(null);

  const questionsQuery = useListMemoryQuestions();
  const questions = useMemo(
    () => (questionsQuery.data?.status === 200 ? questionsQuery.data.data : []),
    [questionsQuery.data]
  );

  const askMutation = useAskMemory({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 202) {
          setQuestionText('');
          queryClient.setQueryData(getListMemoryQuestionsQueryKey(), (old) => {
            if (!old || old.status !== 200) {
              return {status: 200 as const, data: [res.data], headers: res.headers};
            }
            const filtered = old.data.filter((item) => item.id !== res.data.id);
            return {...old, data: [res.data, ...filtered]};
          });
        }
      }
    }
  });

  const deleteMutation = useDeleteMemoryQuestion();

  const trimmed = questionText.trim();
  const canSubmit =
    trimmed.length >= MIN_QUESTION_LENGTH && trimmed.length <= MAX_QUESTION_LENGTH && !askMutation.isPending;

  const submitQuestion = (text: string) => {
    const clean = text.trim();
    if (clean.length < MIN_QUESTION_LENGTH || clean.length > MAX_QUESTION_LENGTH || askMutation.isPending) {
      return;
    }
    askMutation.reset();
    askMutation.mutate({data: {question: clean}});
  };

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    submitQuestion(questionText);
  };

  const handleDelete = async (questionId: string) => {
    setDeletingId(questionId);
    try {
      await deleteMutation.mutateAsync({questionId});
      queryClient.setQueryData(getListMemoryQuestionsQueryKey(), (old) => {
        if (!old || old.status !== 200) return old;
        return {...old, data: old.data.filter((item) => item.id !== questionId)};
      });
    } finally {
      setDeletingId((prev) => (prev === questionId ? null : prev));
    }
  };

  return (
    <Card className="flex flex-col gap-5 p-5 sm:p-6">
      <div className="flex flex-col gap-1">
        <div className="flex items-center gap-2">
          <Sparkles className="size-4 text-accent" aria-hidden="true" />
          <h2 className="text-base font-black text-ink">از حافظه‌ی من بپرس</h2>
        </div>
        <p className="text-xs text-ink-soft">
          درباره‌ی روند یادگیری، اشتباه‌های پرتکرار و بهترین زمان مطالعه‌ات بپرس تا هنی بر اساس حافظه و فعالیت‌های
          واقعی‌ات پاسخ دهد.
        </p>
      </div>

      <form onSubmit={handleSubmit} className="flex flex-col gap-3">
        <div className="flex flex-col gap-1.5">
          <label htmlFor="ask-memory-input" className="sr-only">
            سؤال از حافظه
          </label>
          <textarea
            id="ask-memory-input"
            rows={2}
            dir="rtl"
            minLength={MIN_QUESTION_LENGTH}
            maxLength={MAX_QUESTION_LENGTH}
            value={questionText}
            disabled={askMutation.isPending}
            onChange={(event) => {
              setQuestionText(event.target.value);
              if (askMutation.error) askMutation.reset();
            }}
            placeholder="مثلاً: این هفته روی کدام مبحث بیشتر گیر کردم؟"
            className="w-full resize-y rounded-2xl border-2 border-line bg-paper px-4 py-3 text-sm leading-relaxed text-ink transition outline-none placeholder:text-ink-soft/60 focus:border-ink disabled:opacity-50"
          />

          <div className="flex flex-wrap items-center justify-between gap-2">
            <span
              className={cn(
                'text-[11px] font-medium',
                trimmed.length > 0 && trimmed.length < MIN_QUESTION_LENGTH ? 'text-danger' : 'text-ink-soft'
              )}
            >
              {toFaNumber(questionText.length)}/{toFaNumber(MAX_QUESTION_LENGTH)}
              {trimmed.length > 0 && trimmed.length < MIN_QUESTION_LENGTH && ' — حداقل ۳ کاراکتر بنویس'}
            </span>

            <Button type="submit" variant="primary" size="sm" isDisabled={!canSubmit}>
              {askMutation.isPending ? (
                <Loader2 className="size-3.5 animate-spin motion-reduce:animate-none" aria-hidden="true" />
              ) : (
                <Send className="size-3.5" aria-hidden="true" />
              )}
              {askMutation.isPending ? 'در حال ارسال…' : 'بپرس'}
            </Button>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          {SUGGESTED_QUESTIONS.map((suggestion) => (
            <Chip
              key={suggestion}
              variant="subtle"
              isDisabled={askMutation.isPending}
              onPress={() => {
                setQuestionText(suggestion);
                submitQuestion(suggestion);
              }}
              className="text-xs"
            >
              {suggestion}
            </Chip>
          ))}
        </div>
      </form>

      {askMutation.error && <LearnerErrorAlert error={askMutation.error} />}
      {deleteMutation.error && <LearnerErrorAlert error={deleteMutation.error} />}

      {questionsQuery.isPending ? (
        <div className="flex flex-col gap-3">
          <div className="h-24 animate-pulse rounded-2xl bg-paper/70 motion-reduce:animate-none" />
        </div>
      ) : questions.length > 0 ? (
        <div className="flex flex-col gap-3">
          {questions.map((item) => (
            <MemoryQuestionCard
              key={item.id}
              question={item}
              isDeleting={deletingId === item.id}
              onDelete={(id) => void handleDelete(id)}
            />
          ))}
        </div>
      ) : null}
    </Card>
  );
};
