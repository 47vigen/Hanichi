import {useQueryClient} from '@tanstack/react-query';
import {AlertCircle, ExternalLink, Globe, Loader2, RefreshCw, Sparkles, ThumbsDown} from 'lucide-react';
import {useState} from 'react';
import {cn} from 'tailwind-variants';

import {
  getGetTaskExamplesQueryKey,
  useDeleteExample,
  useFindTaskExamples,
  useGetTaskExamples
} from '@API/Proxy/endpoints/learner/learner';
import {MarkdownContent} from '@Reader/components/MarkdownContent';
import {McpAwaitingNotice} from '@Settings/modules/Mcp/components/McpAwaitingNotice';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {toFaNumber} from '@utils/number';

import {LearnerErrorAlert} from './LearnerErrorAlert';

export type TaskExamplesPanelProps = {
  taskId: string;
  className?: string;
};

/** «مثال‌های واقعی» panel on the Task/Lesson page — finds verified web or AI-written examples. */
export const TaskExamplesPanel = ({taskId, className}: TaskExamplesPanelProps) => {
  const queryClient = useQueryClient();
  const [hint, setHint] = useState('');
  const [deletingId, setDeletingId] = useState<string | null>(null);

  const examplesQuery = useGetTaskExamples(taskId, {
    query: {
      retry: (count, error) => error.status !== 404 && count < 2,
      refetchInterval: (query) => {
        const res = query.state.data;
        if (res?.status !== 200) return false;
        return res.data.status === 'generating' ? 2500 : false;
      }
    }
  });

  const findMutation = useFindTaskExamples({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 202) {
          queryClient.setQueryData(getGetTaskExamplesQueryKey(taskId), {
            status: 200 as const,
            data: res.data,
            headers: res.headers
          });
          setHint('');
        }
      }
    }
  });

  const deleteMutation = useDeleteExample();

  const exampleSet = examplesQuery.data?.status === 200 ? examplesQuery.data.data : undefined;
  const items = exampleSet?.items ?? [];
  const isGenerating = exampleSet?.status === 'generating' || findMutation.isPending;

  const handleFind = (event?: React.FormEvent) => {
    event?.preventDefault();
    if (isGenerating) return;
    findMutation.reset();
    const trimmedHint = hint.trim();
    findMutation.mutate({
      taskId,
      data: trimmedHint ? {hint: trimmedHint} : undefined
    });
  };

  const handleDelete = async (exampleId: string) => {
    setDeletingId(exampleId);
    try {
      await deleteMutation.mutateAsync({exampleId});
      await queryClient.invalidateQueries({queryKey: getGetTaskExamplesQueryKey(taskId)});
    } finally {
      setDeletingId((prev) => (prev === exampleId ? null : prev));
    }
  };

  return (
    <section aria-label="مثال‌های واقعی" className={cn('flex flex-col gap-4', className)}>
      <Card className="flex flex-col gap-4 p-5 sm:p-6">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div className="flex flex-col gap-1">
            <div className="flex items-center gap-2">
              <Globe className="size-4 text-accent" aria-hidden="true" />
              <h2 className="text-base font-black text-ink">مثال‌های واقعی</h2>
              {items.length > 0 && (
                <span className="text-xs font-semibold text-ink-soft">({toFaNumber(items.length)})</span>
              )}
            </div>
            <p className="text-xs leading-relaxed text-ink-soft">
              ببین این مفهوم در پروژه‌ها و موقعیت‌های واقعی چطور استفاده می‌شود.
            </p>
          </div>
        </div>

        <form onSubmit={handleFind} className="flex flex-col gap-2.5 sm:flex-row sm:items-center">
          <input
            type="text"
            maxLength={300}
            dir="rtl"
            value={hint}
            disabled={isGenerating}
            onChange={(event) => setHint(event.target.value)}
            placeholder="دلخواه: مثلاً «مثال از یک پروژه‌ی متن‌باز» یا «مثال کوتاه با کد»"
            aria-label="راهنمایی برای پیدا کردن مثال"
            className="h-10 min-w-0 flex-1 rounded-full border-2 border-line bg-paper px-4 text-sm text-ink outline-none transition placeholder:text-ink-soft/60 focus:border-ink disabled:opacity-50"
          />
          <Button
            type="submit"
            variant={items.length > 0 ? 'outline' : 'primary'}
            size="sm"
            isDisabled={isGenerating}
            className="h-10 shrink-0"
          >
            {isGenerating ? <Loader2 className="size-4 animate-spin" /> : <Sparkles className="size-4" />}
            {isGenerating ? 'در حال پیدا کردن مثال…' : items.length > 0 ? 'مثال‌های بیشتر' : 'پیدا کردن مثال'}
          </Button>
        </form>

        {findMutation.error && <LearnerErrorAlert error={findMutation.error} />}
        {deleteMutation.error && <LearnerErrorAlert error={deleteMutation.error} />}

        {isGenerating && (
          <div className="flex flex-col gap-2.5">
            <div className="flex items-center gap-2.5 rounded-2xl border border-accent/25 bg-accent-soft/25 px-4 py-3 text-xs font-semibold text-ink">
              <Loader2 className="size-4 shrink-0 animate-spin text-accent" />
              <span>هنی در حال جست‌وجو و آماده‌سازی مثال‌های واقعی مرتبط با این کار است…</span>
            </div>
            <McpAwaitingNotice compact taskLabel="ساخت مثال‌های واقعی" />
          </div>
        )}

        {exampleSet?.status === 'failed' && !isGenerating && (
          <div
            role="alert"
            className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-danger/25 bg-danger-soft px-4 py-3 text-sm text-danger"
          >
            <div className="flex items-center gap-2">
              <AlertCircle className="size-4 shrink-0" />
              <span>
                {exampleSet.error?.trim() ? (
                  <BidiText>{exampleSet.error.trim()}</BidiText>
                ) : (
                  'پیدا کردن مثال انجام نشد. دوباره تلاش کن.'
                )}
              </span>
            </div>
            <Button type="button" variant="outline" size="sm" onPress={() => handleFind()}>
              <RefreshCw className="size-3.5" />
              تلاش دوباره
            </Button>
          </div>
        )}

        {items.length > 0 && (
          <div className="flex flex-col gap-4 pt-1">
            {items.map((example) => {
              const isWeb = example.kind === 'web';
              const isDeleting = deletingId === example.id;

              return (
                <article
                  key={example.id}
                  className="flex flex-col gap-3 rounded-2xl border border-line bg-paper/60 p-4 sm:p-5"
                >
                  <div className="flex flex-wrap items-start justify-between gap-2">
                    <div className="flex flex-wrap items-center gap-1.5">
                      <Badge variant={isWeb ? 'accent' : 'neutral'}>
                        {isWeb ? (
                          <Globe className="size-3" aria-hidden="true" />
                        ) : (
                          <Sparkles className="size-3" aria-hidden="true" />
                        )}
                        {isWeb ? 'از وب' : 'نوشته‌ی AI'}
                      </Badge>

                      {example.conceptName && (
                        <span className="rounded-full border border-line bg-surface px-2.5 py-0.5 text-[11px] font-semibold text-ink-soft">
                          <BidiText>{example.conceptName}</BidiText>
                        </span>
                      )}
                    </div>

                    <button
                      type="button"
                      disabled={isDeleting}
                      onClick={() => void handleDelete(example.id)}
                      className="inline-flex h-7 cursor-pointer items-center gap-1 rounded-full px-2.5 text-xs font-semibold text-ink-soft transition outline-none hover:bg-danger-soft hover:text-danger focus-visible:ring-2 focus-visible:ring-danger/40 disabled:opacity-40"
                    >
                      {isDeleting ? (
                        <Loader2 className="size-3 animate-spin" />
                      ) : (
                        <ThumbsDown className="size-3" />
                      )}
                      مفید نبود
                    </button>
                  </div>

                  <div className="flex flex-col gap-1.5">
                    <h3 className="text-sm font-black leading-snug text-ink sm:text-base">
                      <BidiText>{example.title}</BidiText>
                    </h3>
                    <p className="text-sm leading-relaxed text-ink-soft">
                      <BidiText>{example.summary}</BidiText>
                    </p>
                  </div>

                  {example.url && (
                    <a
                      href={example.url}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="group flex flex-wrap items-center gap-2 rounded-xl border border-line/80 bg-surface px-3.5 py-2 text-xs transition outline-none hover:border-accent/50 focus-visible:ring-2 focus-visible:ring-accent/40"
                    >
                      <ExternalLink className="size-3.5 shrink-0 text-accent" aria-hidden="true" />
                      {example.sourceName && (
                        <span className="font-bold text-ink group-hover:text-accent">
                          <BidiText>{example.sourceName}</BidiText>
                        </span>
                      )}
                      <bdi
                        dir="ltr"
                        className="min-w-0 truncate text-[11px] text-ink-soft underline-offset-2 group-hover:underline"
                      >
                        {example.url}
                      </bdi>
                    </a>
                  )}

                  {example.body?.trim() && (
                    <div className="rounded-xl border border-line/70 bg-surface px-4 py-3 text-sm [&>*:first-child]:mt-0 [&>*:last-child]:mb-0">
                      <MarkdownContent content={example.body} />
                    </div>
                  )}
                </article>
              );
            })}
          </div>
        )}
      </Card>
    </section>
  );
};
