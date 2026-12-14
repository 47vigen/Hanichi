import {AlertTriangle, Bookmark, CheckCircle2, Info, StickyNote, Trash2} from 'lucide-react';
import {useMemo, useState} from 'react';
import {cn} from 'tailwind-variants';

import type {Annotation, AnnotationKind, AnnotationUpdate} from '@API/Proxy/types';

import {BidiText} from '@components/ui/BidiText';
import {toFaNumber} from '@utils/number';

import {ANNOTATION_KIND_META, EMPTY_NOTEBOOK_TEXT} from '../../constants';
import {HIGHLIGHT_DOT_COLORS} from '../../utils/themes';

type FilterValue = 'all' | AnnotationKind;

const FILTER_OPTIONS: {value: FilterValue; label: string}[] = [
  {value: 'all', label: 'همه'},
  {value: 'highlight', label: ANNOTATION_KIND_META.highlight.label || 'هایلایت'},
  {value: 'note', label: ANNOTATION_KIND_META.note.label || 'یادداشت'},
  {value: 'weak', label: ANNOTATION_KIND_META.weak.label || 'خوب یاد نگرفتم'},
  {value: 'reread', label: ANNOTATION_KIND_META.reread.label || 'بعداً دوباره بخوان'}
];

export type ReaderNotesTabProps = {
  annotations: Annotation[];
  isPending: boolean;
  isTranslatedView?: boolean;
  onSwitchToOriginal?: () => void;
  onJumpTo: (annotationId: string) => void;
  onUpdate: (annotationId: string, data: AnnotationUpdate) => void;
  onDelete: (annotationId: string) => void;
};

/** Lists this document's annotations in text order with kind filter chips and jump-to-mark. */
export const ReaderNotesTab = ({
  annotations,
  isPending,
  isTranslatedView = false,
  onSwitchToOriginal,
  onJumpTo,
  onUpdate,
  onDelete
}: ReaderNotesTabProps) => {
  const [filter, setFilter] = useState<FilterValue>('all');

  const ordered = useMemo(() => {
    const sorted = [...annotations].sort((a, b) => a.selector.start - b.selector.start);
    if (filter === 'all') return sorted;
    return sorted.filter((ann) => ann.kind === filter);
  }, [annotations, filter]);

  if (isPending) {
    return (
      <div className="flex flex-col gap-3">
        <div className="h-7 w-2/3 animate-pulse rounded-full bg-[var(--reader-line)]/60" />
        <div className="h-20 w-full animate-pulse rounded-2xl bg-[var(--reader-line)]/40" />
        <div className="h-20 w-full animate-pulse rounded-2xl bg-[var(--reader-line)]/40" />
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-4">
      {isTranslatedView && (
        <div className="flex items-start gap-2 rounded-2xl border border-[var(--reader-line)] bg-[var(--reader-bg)]/70 px-3 py-2.5 text-xs leading-relaxed text-[var(--reader-muted)]">
          <Info className="mt-0.5 size-3.5 shrink-0 text-[var(--reader-accent)]" />
          <div className="flex flex-col items-start gap-1">
            <span>یادداشت‌ها و هایلایت‌ها به متن اصلی متصل هستند.</span>
            {onSwitchToOriginal && (
              <button
                type="button"
                onClick={onSwitchToOriginal}
                className="cursor-pointer font-bold text-[var(--reader-accent)] underline underline-offset-4 hover:opacity-80"
              >
                مشاهده‌ی متن اصلی
              </button>
            )}
          </div>
        </div>
      )}

      {annotations.length > 0 && (
        <div className="flex flex-wrap gap-1.5" role="group" aria-label="فیلتر نوع یادداشت">
          {FILTER_OPTIONS.map((option) => {
            const count =
              option.value === 'all'
                ? annotations.length
                : annotations.filter((a) => a.kind === option.value).length;
            if (option.value !== 'all' && count === 0) return null;

            const active = filter === option.value;
            return (
              <button
                key={option.value}
                type="button"
                onClick={() => setFilter(option.value)}
                className={cn(
                  'inline-flex h-7.5 cursor-pointer items-center gap-1 rounded-full border px-2.5 text-xs font-semibold transition outline-none focus-visible:ring-2 focus-visible:ring-[var(--reader-accent)]/40',
                  active
                    ? 'border-[var(--reader-accent)] bg-[var(--reader-accent-soft)] text-[var(--reader-accent)]'
                    : 'border-[var(--reader-line)] bg-[var(--reader-bg)]/60 text-[var(--reader-muted)] hover:text-[var(--reader-text)]'
                )}
              >
                <span>{option.label}</span>
                <span className="text-[10px] opacity-75">{toFaNumber(count)}</span>
              </button>
            );
          })}
        </div>
      )}

      {ordered.length === 0 ? (
        <div className="rounded-2xl border border-dashed border-[var(--reader-line)] px-4 py-8 text-center">
          <p className="text-xs leading-relaxed text-[var(--reader-muted)]">
            {annotations.length === 0
              ? EMPTY_NOTEBOOK_TEXT ||
                'هنوز یادداشتی ثبت نکرده‌ای. بخشی از متن را انتخاب کن تا هایلایت یا یادداشت بگذاری.'
              : 'موردی در این دسته وجود ندارد.'}
          </p>
        </div>
      ) : (
        <ul className="flex flex-col gap-2.5">
          {ordered.map((ann) => {
            const kindLabel = ANNOTATION_KIND_META[ann.kind].label || ann.kind;
            const isResolved = Boolean(ann.resolvedAt);
            const dotColor = ann.color ? HIGHLIGHT_DOT_COLORS[ann.color] : HIGHLIGHT_DOT_COLORS.yellow;

            return (
              <li
                key={ann.id}
                className={cn(
                  'group rounded-2xl border border-[var(--reader-line)] bg-[var(--reader-bg)]/55 p-3.5 transition hover:border-[var(--reader-text)]/30',
                  isResolved && 'opacity-70'
                )}
              >
                <div className="flex items-start justify-between gap-2">
                  <button
                    type="button"
                    onClick={() => onJumpTo(ann.id)}
                    className="flex min-w-0 flex-1 cursor-pointer flex-col gap-2 text-start outline-none"
                  >
                    <div className="flex flex-wrap items-center gap-1.5 text-[11px] font-bold text-[var(--reader-muted)]">
                      {ann.kind === 'highlight' && (
                        <span
                          className="size-2.5 shrink-0 rounded-full"
                          style={{backgroundColor: dotColor}}
                        />
                      )}
                      {ann.kind === 'note' && <StickyNote className="size-3.5 text-amber-500" />}
                      {ann.kind === 'weak' && <AlertTriangle className="size-3.5 text-rose-500" />}
                      {ann.kind === 'reread' && <Bookmark className="size-3.5 text-sky-500" />}
                      <span>{kindLabel}</span>
                      {isResolved && (
                        <span className="inline-flex items-center gap-0.5 text-emerald-600">
                          · <CheckCircle2 className="size-3" />
                          {ann.kind === 'reread' ? 'خوانده شد' : 'یاد گرفته شد'}
                        </span>
                      )}
                    </div>

                    <p className="line-clamp-3 border-s-2 border-[var(--reader-line)] ps-2.5 text-xs leading-relaxed text-[var(--reader-muted)]">
                      <BidiText>{ann.selector.exact}</BidiText>
                    </p>

                    {ann.body && (
                      <p className="text-sm leading-relaxed text-[var(--reader-text)]">
                        <BidiText>{ann.body}</BidiText>
                      </p>
                    )}
                  </button>

                  <div className="flex shrink-0 items-center gap-0.5">
                    {(ann.kind === 'weak' || ann.kind === 'reread') && !isResolved && (
                      <button
                        type="button"
                        title={ann.kind === 'reread' ? 'خوندم' : 'یاد گرفتم'}
                        aria-label={ann.kind === 'reread' ? 'خوندم' : 'یاد گرفتم'}
                        onClick={() => onUpdate(ann.id, {resolved: true})}
                        className="grid size-7 cursor-pointer place-items-center rounded-full text-[var(--reader-muted)] transition hover:bg-emerald-500/15 hover:text-emerald-600"
                      >
                        <CheckCircle2 className="size-3.5" />
                      </button>
                    )}
                    <button
                      type="button"
                      aria-label="حذف"
                      onClick={() => onDelete(ann.id)}
                      className="grid size-7 cursor-pointer place-items-center rounded-full text-[var(--reader-muted)] opacity-60 transition hover:bg-red-500/10 hover:text-danger hover:opacity-100"
                    >
                      <Trash2 className="size-3.5" />
                    </button>
                  </div>
                </div>
              </li>
            );
          })}
        </ul>
      )}
    </div>
  );
};
