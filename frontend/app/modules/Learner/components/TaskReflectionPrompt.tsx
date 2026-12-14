import {useQueryClient} from '@tanstack/react-query';
import {Link} from '@tanstack/react-router';
import {ArrowLeft, BookHeart, Check, CheckCircle2, Loader2, X} from 'lucide-react';
import {useMemo, useState} from 'react';

import {getListReflectionsQueryKey, useSaveReflection} from '@API/Proxy/endpoints/learner/learner';

import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {getUserTimeZone} from '@utils/date';

import {LearnerErrorAlert} from './LearnerErrorAlert';

export type TaskReflectionPromptProps = {
  projectId: string;
  nextTaskId?: string | null;
  onDismiss: () => void;
};

/** Lightweight, dismissible inline reflection prompt offered right after marking a task done. */
export const TaskReflectionPrompt = ({projectId, nextTaskId, onDismiss}: TaskReflectionPromptProps) => {
  const queryClient = useQueryClient();
  const tz = useMemo(() => getUserTimeZone(), []);
  const [text, setText] = useState('');
  const [saved, setSaved] = useState(false);

  const saveMutation = useSaveReflection({
    mutation: {
      onSuccess: async () => {
        await queryClient.invalidateQueries({queryKey: getListReflectionsQueryKey()});
        setSaved(true);
      }
    }
  });

  const handleSubmit = (event: React.FormEvent) => {
    event.preventDefault();
    const trimmed = text.trim();
    if (!trimmed || saveMutation.isPending) return;
    saveMutation.mutate({
      data: {
        text: trimmed,
        projectId,
        tz
      }
    });
  };

  return (
    <Card className="flex flex-col gap-3.5 border-emerald-200/80 bg-emerald-50/40 p-5">
      <div className="flex items-start justify-between gap-3">
        <div className="flex items-center gap-2">
          <BookHeart className="size-4 shrink-0 text-accent" aria-hidden="true" />
          <div className="flex flex-col gap-0.5">
            <h3 className="text-sm font-black text-ink">امروز چی یاد گرفتم؟</h3>
            <p className="text-xs text-ink-soft">
              آفرین! کار انجام شد. اگر نکته‌ای برایت جا افتاد در یک جمله بنویس (اختیاری).
            </p>
          </div>
        </div>

        <button
          type="button"
          onClick={onDismiss}
          aria-label="بستن"
          className="grid size-7 shrink-0 cursor-pointer place-items-center rounded-full text-ink-soft transition outline-none hover:bg-ink/5 hover:text-ink focus-visible:ring-2 focus-visible:ring-accent/40"
        >
          <X className="size-4" />
        </button>
      </div>

      {saved ? (
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-emerald-200 bg-surface px-4 py-3">
          <span className="inline-flex items-center gap-1.5 text-sm font-bold text-success">
            <CheckCircle2 className="size-4" />
            بازتابت ثبت شد و به حافظه‌ی هنی اضافه می‌شود.
          </span>

          {nextTaskId ? (
            <Link
              to="/tasks/$taskId"
              params={{taskId: nextTaskId}}
              className="inline-flex h-9 items-center gap-1.5 rounded-full bg-ink px-4 text-xs font-bold text-paper transition hover:bg-ink/90"
            >
              کار بعدی
              <ArrowLeft className="size-3.5" />
            </Link>
          ) : (
            <Link
              to="/"
              className="inline-flex h-9 items-center gap-1.5 rounded-full bg-ink px-4 text-xs font-bold text-paper transition hover:bg-ink/90"
            >
              بازگشت به امروز
              <ArrowLeft className="size-3.5" />
            </Link>
          )}
        </div>
      ) : (
        <form onSubmit={handleSubmit} className="flex flex-col gap-3">
          <textarea
            rows={2}
            maxLength={1000}
            dir="rtl"
            value={text}
            disabled={saveMutation.isPending}
            onChange={(event) => setText(event.target.value)}
            placeholder="مثلاً: بالاخره تفاوت closure و scope را کامل فهمیدم…"
            aria-label="امروز چی یاد گرفتم؟"
            className="w-full resize-none rounded-2xl border-2 border-line bg-surface px-3.5 py-2.5 text-sm leading-relaxed text-ink outline-none transition placeholder:text-ink-soft/60 focus:border-ink disabled:opacity-50"
          />

          {saveMutation.error && <LearnerErrorAlert error={saveMutation.error} />}

          <div className="flex flex-wrap items-center justify-between gap-2">
            {nextTaskId ? (
              <Link
                to="/tasks/$taskId"
                params={{taskId: nextTaskId}}
                className="inline-flex h-9 items-center gap-1.5 rounded-full border border-line bg-surface px-4 text-xs font-bold text-ink transition hover:border-ink/40"
              >
                رد کردن و رفتن به کار بعدی
                <ArrowLeft className="size-3.5" />
              </Link>
            ) : (
              <Link
                to="/"
                className="inline-flex h-9 items-center gap-1.5 rounded-full border border-line bg-surface px-4 text-xs font-bold text-ink transition hover:border-ink/40"
              >
                بازگشت به امروز
                <ArrowLeft className="size-3.5" />
              </Link>
            )}

            <Button
              type="submit"
              variant="primary"
              size="sm"
              isDisabled={saveMutation.isPending || text.trim().length === 0}
            >
              {saveMutation.isPending ? (
                <Loader2 className="size-3.5 animate-spin" />
              ) : (
                <Check className="size-3.5" />
              )}
              ذخیره
            </Button>
          </div>
        </form>
      )}
    </Card>
  );
};
