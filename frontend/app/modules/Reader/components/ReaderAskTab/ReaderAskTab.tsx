import {useQueryClient} from '@tanstack/react-query';
import {Link} from '@tanstack/react-router';
import {AlertCircle, Loader2, RefreshCw, Send, Sparkles, Trash2, X} from 'lucide-react';
import {useEffect, useRef, useState} from 'react';
import {cn} from 'tailwind-variants';

import {
  getListDocumentQuestionsQueryKey,
  useAskDocument,
  useDeleteQuestion,
  useGetQuestion,
  useListDocumentQuestions
} from '@API/Proxy/endpoints/reader/reader';
import type {DocQuestion, QuestionCreate, TextSelector} from '@API/Proxy/types';

import {BidiText} from '@components/ui/BidiText';
import {ApiError} from '@libs/Http';

import {QUESTION_MODE_META} from '../../constants';
import {MarkdownContent} from '../MarkdownContent';

type QuestionsCache = {
  status: 200;
  data: DocQuestion[];
  headers: Headers;
};

/** Polls a single pending question every 2 seconds and updates the list cache once settled. */
function PendingQuestionPoller({documentId, questionId}: {documentId: string; questionId: string}) {
  const queryClient = useQueryClient();
  const query = useGetQuestion(questionId, {
    query: {
      refetchInterval: (q) => {
        const res = q.state.data;
        if (res?.status !== 200) return 2000;
        return res.data.status === 'pending' ? 2000 : false;
      }
    }
  });

  const polled = query.data?.status === 200 ? query.data.data : undefined;

  useEffect(() => {
    if (!polled || polled.status === 'pending') return;
    const listKey = getListDocumentQuestionsQueryKey(documentId);
    queryClient.setQueryData<QuestionsCache>(listKey, (prev) => {
      if (!prev || prev.status !== 200) return prev;
      return {
        ...prev,
        data: prev.data.map((item) => (item.id === polled.id ? polled : item))
      };
    });
  }, [documentId, polled, queryClient]);

  return null;
}

export type ReaderAskTabProps = {
  documentId: string;
  draftPassage: TextSelector | null;
  focusCounter: number;
  onClearDraftPassage: () => void;
  externalError?: string | null;
  onClearExternalError?: () => void;
};

/**
 * «پرسش‌ها» tab: free document-level or passage-scoped AI Q&A, newest first,
 * with automatic 2s polling for pending answers and retry for failed ones.
 */
export const ReaderAskTab = ({
  documentId,
  draftPassage,
  focusCounter,
  onClearDraftPassage,
  externalError,
  onClearExternalError
}: ReaderAskTabProps) => {
  const queryClient = useQueryClient();
  const inputRef = useRef<HTMLTextAreaElement>(null);

  const [questionText, setQuestionText] = useState('');
  const [submitError, setSubmitError] = useState<{message: string; needsSettings: boolean} | null>(null);

  const listQuery = useListDocumentQuestions(documentId);
  const askMutation = useAskDocument();
  const deleteMutation = useDeleteQuestion();

  const questions = listQuery.data?.status === 200 ? listQuery.data.data : [];

  useEffect(() => {
    if (focusCounter > 0) {
      inputRef.current?.focus();
    }
  }, [focusCounter]);

  const submitQuestion = async (payload: QuestionCreate) => {
    setSubmitError(null);
    onClearExternalError?.();
    const listKey = getListDocumentQuestionsQueryKey(documentId);

    try {
      const res = await askMutation.mutateAsync({documentId, data: payload});
      if (res.status === 202) {
        queryClient.setQueryData<QuestionsCache>(listKey, (prev) => {
          if (!prev || prev.status !== 200) {
            return {status: 200, data: [res.data], headers: res.headers};
          }
          return {...prev, data: [res.data, ...prev.data]};
        });
      }
      await queryClient.invalidateQueries({queryKey: listKey});
      return true;
    } catch (err) {
      if (err instanceof ApiError) {
        setSubmitError({
          message: err.message,
          needsSettings: err.status === 409 || err.status === 429
        });
      } else {
        setSubmitError({message: 'ارسال پرسش انجام نشد. دوباره تلاش کن.', needsSettings: false});
      }
      return false;
    }
  };

  const handleFormSubmit = async (event: React.FormEvent) => {
    event.preventDefault();
    const trimmed = questionText.trim();
    if (!trimmed || askMutation.isPending) return;

    const ok = await submitQuestion({
      mode: 'ask',
      question: trimmed,
      selector: draftPassage
    });
    if (ok) {
      setQuestionText('');
      onClearDraftPassage();
    }
  };

  const handleRetry = async (q: DocQuestion) => {
    await submitQuestion({
      mode: q.mode,
      question: q.question,
      selector: q.selector
    });
  };

  const handleDelete = async (questionId: string) => {
    const listKey = getListDocumentQuestionsQueryKey(documentId);
    const prev = queryClient.getQueryData<QuestionsCache>(listKey);
    if (prev?.status === 200) {
      queryClient.setQueryData<QuestionsCache>(listKey, {
        ...prev,
        data: prev.data.filter((q) => q.id !== questionId)
      });
    }
    try {
      await deleteMutation.mutateAsync({questionId});
      await queryClient.invalidateQueries({queryKey: listKey});
    } catch {
      if (prev) queryClient.setQueryData(listKey, prev);
    }
  };

  const displayError = submitError?.message ?? externalError;

  return (
    <div className="flex flex-col gap-4">
      {/* Free question composer */}
      <form onSubmit={(e) => void handleFormSubmit(e)} className="flex flex-col gap-2.5">
        {draftPassage && (
          <div className="flex items-start justify-between gap-2 rounded-xl border border-[var(--reader-accent)]/35 bg-[var(--reader-accent-soft)]/50 px-3 py-2">
            <p className="line-clamp-2 min-w-0 flex-1 text-xs leading-relaxed text-[var(--reader-text)]">
              «<BidiText>{draftPassage.exact}</BidiText>»
            </p>
            <button
              type="button"
              onClick={onClearDraftPassage}
              aria-label="حذف بخش انتخاب‌شده"
              className="grid size-6 shrink-0 cursor-pointer place-items-center rounded-full text-[var(--reader-muted)] transition hover:bg-black/10 hover:text-[var(--reader-text)]"
            >
              <X className="size-3.5" />
            </button>
          </div>
        )}

        <div className="relative flex flex-col gap-2 rounded-2xl border border-[var(--reader-line)] bg-[var(--reader-bg)]/70 p-2.5 focus-within:border-[var(--reader-accent)]">
          <textarea
            ref={inputRef}
            rows={2}
            dir="rtl"
            value={questionText}
            onChange={(e) => setQuestionText(e.target.value)}
            onKeyDown={(e) => {
              if ((e.metaKey || e.ctrlKey) && e.key === 'Enter') {
                e.preventDefault();
                void handleFormSubmit(e);
              }
            }}
            placeholder={
              draftPassage
                ? QUESTION_MODE_META.ask.placeholder || 'درباره‌ی این بخش چی می‌خوای بدونی؟'
                : 'سؤال درباره‌ی کل متن…'
            }
            className="w-full resize-none bg-transparent px-1 text-sm leading-relaxed text-[var(--reader-text)] outline-none placeholder:text-[var(--reader-muted)]/70"
          />
          <div className="flex items-center justify-between gap-2">
            <span className="text-[11px] text-[var(--reader-muted)]">
              {draftPassage ? 'پاسخ بر اساس بخش انتخاب‌شده' : 'پاسخ بر اساس کل متن'}
            </span>
            <button
              type="submit"
              disabled={!questionText.trim() || askMutation.isPending}
              className="inline-flex h-8 cursor-pointer items-center gap-1.5 rounded-full bg-[var(--reader-accent)] px-3.5 text-xs font-bold text-white transition hover:opacity-90 disabled:cursor-not-allowed disabled:opacity-40"
            >
              {askMutation.isPending ? (
                <Loader2 className="size-3.5 animate-spin" />
              ) : (
                <Send className="size-3.5" />
              )}
              {QUESTION_MODE_META.ask.label || 'بپرس'}
            </button>
          </div>
        </div>
      </form>

      {displayError && (
        <div
          role="alert"
          className="flex flex-col gap-2 rounded-2xl border border-danger/30 bg-red-50/90 px-3.5 py-2.5 text-xs text-danger"
        >
          <div className="flex items-start gap-2">
            <AlertCircle className="mt-0.5 size-4 shrink-0" />
            <span>{displayError}</span>
          </div>
          {submitError?.needsSettings && (
            <Link
              to="/settings/models"
              className="self-start font-bold underline underline-offset-4 hover:opacity-80"
            >
              تنظیمات مدل‌های هوش مصنوعی
            </Link>
          )}
        </div>
      )}

      {/* Pending pollers */}
      {questions
        .filter((q) => q.status === 'pending')
        .map((q) => (
          <PendingQuestionPoller key={q.id} documentId={documentId} questionId={q.id} />
        ))}

      {/* Questions list */}
      {listQuery.isPending ? (
        <div className="flex flex-col gap-3">
          <div className="h-24 w-full animate-pulse rounded-2xl bg-[var(--reader-line)]/40" />
          <div className="h-24 w-full animate-pulse rounded-2xl bg-[var(--reader-line)]/40" />
        </div>
      ) : questions.length === 0 ? (
        <div className="rounded-2xl border border-dashed border-[var(--reader-line)] px-4 py-8 text-center">
          <Sparkles className="mx-auto mb-2 size-5 text-[var(--reader-muted)]/60" />
          <p className="text-xs leading-relaxed text-[var(--reader-muted)]">
            هنوز پرسشی نپرسیده‌ای. بخشی از متن را انتخاب کن یا همین بالا درباره‌ی کل متن بپرس.
          </p>
        </div>
      ) : (
        <ul className="flex flex-col gap-3">
          {questions.map((q) => {
            const meta = QUESTION_MODE_META[q.mode];
            const modeLabel = meta?.label || q.mode;
            const pendingLabel = meta?.pendingLabel || 'در حال آماده‌سازی پاسخ…';

            return (
              <li
                key={q.id}
                className="flex flex-col gap-2.5 rounded-2xl border border-[var(--reader-line)] bg-[var(--reader-bg)]/55 p-3.5"
              >
                <div className="flex items-start justify-between gap-2">
                  <span className="inline-flex items-center gap-1 rounded-full bg-[var(--reader-accent-soft)] px-2.5 py-0.5 text-[11px] font-bold text-[var(--reader-accent)]">
                    <Sparkles className="size-3" />
                    {modeLabel}
                  </span>

                  <button
                    type="button"
                    aria-label="حذف پرسش"
                    onClick={() => void handleDelete(q.id)}
                    className="grid size-6.5 cursor-pointer place-items-center rounded-full text-[var(--reader-muted)] opacity-60 transition hover:bg-red-500/10 hover:text-danger hover:opacity-100"
                  >
                    <Trash2 className="size-3.5" />
                  </button>
                </div>

                {q.selector?.exact && (
                  <p className="line-clamp-3 border-s-2 border-[var(--reader-line)] ps-2.5 text-xs leading-relaxed text-[var(--reader-muted)]">
                    <BidiText>{q.selector.exact}</BidiText>
                  </p>
                )}

                {q.question && (
                  <p className="text-sm font-bold leading-snug text-[var(--reader-text)]">
                    <BidiText>{q.question}</BidiText>
                  </p>
                )}

                {q.status === 'pending' && (
                  <div className="flex items-center gap-2 py-1 text-xs font-medium text-[var(--reader-muted)]">
                    <Loader2 className="size-3.5 shrink-0 animate-spin text-[var(--reader-accent)]" />
                    <span>{pendingLabel}</span>
                  </div>
                )}

                {q.status === 'failed' && (
                  <div className="flex flex-col items-start gap-2 rounded-xl border border-danger/25 bg-red-50/80 p-3 text-xs text-danger">
                    <p>
                      {q.error?.trim() ? (
                        <BidiText>{q.error.trim()}</BidiText>
                      ) : (
                        'پاسخ‌دهی انجام نشد. دوباره تلاش کن.'
                      )}
                    </p>
                    <button
                      type="button"
                      disabled={askMutation.isPending}
                      onClick={() => void handleRetry(q)}
                      className="inline-flex h-7.5 cursor-pointer items-center gap-1.5 rounded-full border border-danger/30 bg-white px-3 text-xs font-bold text-danger transition hover:bg-red-50 disabled:opacity-50"
                    >
                      <RefreshCw className={cn('size-3', askMutation.isPending && 'animate-spin')} />
                      تلاش دوباره
                    </button>
                  </div>
                )}

                {q.status === 'ready' && q.answer && (
                  <div className="border-t border-[var(--reader-line)]/80 pt-2.5 text-sm [&>*:first-child]:mt-0 [&>*:last-child]:mb-0 [&_li]:text-sm [&_p]:my-2 [&_p]:text-sm [&_p]:leading-relaxed">
                    <MarkdownContent content={q.answer} readerMode />
                  </div>
                )}
              </li>
            );
          })}
        </ul>
      )}
    </div>
  );
};
