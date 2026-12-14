import {AlertTriangle, Bookmark, Check, CheckCircle2, Layers, Pencil, StickyNote, Trash2} from 'lucide-react';
import {useMemo, useState} from 'react';
import {cn} from 'tailwind-variants';

import type {Annotation, AnnotationKind, AnnotationUpdate} from '@API/Proxy/types';
import {ENTRY_COPY} from '@Practice/constants';

import {BidiText} from '@components/ui/BidiText';
import {toFaNumber} from '@utils/number';

import {ANNOTATION_KIND_META, EMPTY_NOTEBOOK_TEXT} from '../../constants';
import {sortAnnotations} from '../../hooks/useAnnotations';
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
  onCreateFreeNote: (body: string) => void;
  onJumpTo: (annotation: Annotation) => void;
  onUpdate: (annotationId: string, data: AnnotationUpdate) => void;
  onDelete: (annotationId: string) => void;
  onGenerateCards?: (annotationId: string) => void;
};

/**
 * Lists this document's or lesson's annotations (both original and translated views, plus free notes)
 * with an always-available free-note composer, kind filter chips, inline edit, and jump-to-mark.
 */
export const ReaderNotesTab = ({
  annotations,
  isPending,
  onCreateFreeNote,
  onJumpTo,
  onUpdate,
  onDelete,
  onGenerateCards
}: ReaderNotesTabProps) => {
  const [filter, setFilter] = useState<FilterValue>('all');
  const [freeNoteText, setFreeNoteText] = useState('');
  const [editingId, setEditingId] = useState<string | null>(null);
  const [editingBody, setEditingBody] = useState('');

  const ordered = useMemo(() => {
    const sorted = sortAnnotations(annotations);
    if (filter === 'all') return sorted;
    return sorted.filter((ann) => ann.kind === filter);
  }, [annotations, filter]);

  const handleSaveFreeNote = (event?: React.FormEvent) => {
    event?.preventDefault();
    const trimmed = freeNoteText.trim();
    if (!trimmed) return;
    onCreateFreeNote(trimmed);
    setFreeNoteText('');
  };

  const startEdit = (ann: Annotation) => {
    setEditingId(ann.id);
    setEditingBody(ann.body ?? '');
  };

  const cancelEdit = () => {
    setEditingId(null);
    setEditingBody('');
  };

  const commitEdit = (ann: Annotation) => {
    const trimmed = editingBody.trim();
    if (!ann.selector && !trimmed) return;
    onUpdate(ann.id, {body: trimmed || null});
    cancelEdit();
  };

  if (isPending) {
    return (
      <div className="flex flex-col gap-3">
        <div className="h-20 w-full animate-pulse rounded-2xl bg-[var(--reader-line)]/40" />
        <div className="h-7 w-2/3 animate-pulse rounded-full bg-[var(--reader-line)]/60" />
        <div className="h-20 w-full animate-pulse rounded-2xl bg-[var(--reader-line)]/40" />
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-4">
      {/* Always-available free note composer */}
      <form
        onSubmit={handleSaveFreeNote}
        className="flex flex-col gap-2 rounded-2xl border border-[var(--reader-line)] bg-[var(--reader-bg)]/70 p-2.5 focus-within:border-[var(--reader-accent)]"
      >
        <textarea
          rows={2}
          dir="rtl"
          value={freeNoteText}
          onChange={(e) => setFreeNoteText(e.target.value)}
          onKeyDown={(e) => {
            if ((e.metaKey || e.ctrlKey) && e.key === 'Enter') {
              e.preventDefault();
              handleSaveFreeNote();
            }
          }}
          placeholder="یادداشت آزاد…"
          className="w-full resize-none bg-transparent px-1 text-sm leading-relaxed text-[var(--reader-text)] outline-none placeholder:text-[var(--reader-muted)]/70"
        />
        <div className="flex items-center justify-end">
          <button
            type="submit"
            disabled={!freeNoteText.trim()}
            className="inline-flex h-8 cursor-pointer items-center gap-1.5 rounded-full bg-[var(--reader-accent)] px-3.5 text-xs font-bold text-white transition hover:opacity-90 disabled:cursor-not-allowed disabled:opacity-40"
          >
            <Check className="size-3.5" />
            ذخیره
          </button>
        </div>
      </form>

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
            {annotations.length === 0 ? EMPTY_NOTEBOOK_TEXT : 'موردی در این دسته وجود ندارد.'}
          </p>
        </div>
      ) : (
        <ul className="flex flex-col gap-2.5">
          {ordered.map((ann) => {
            const kindLabel = ANNOTATION_KIND_META[ann.kind].label || ann.kind;
            const isFreeNote = ann.selector === null;
            const isResolved = Boolean(ann.resolvedAt);
            const isEditing = editingId === ann.id;
            const dotColor = ann.color ? HIGHLIGHT_DOT_COLORS[ann.color] : HIGHLIGHT_DOT_COLORS.yellow;

            const metaRow = (
              <div className="flex flex-wrap items-center gap-1.5 text-[11px] font-bold text-[var(--reader-muted)]">
                {ann.kind === 'highlight' && (
                  <span className="size-2.5 shrink-0 rounded-full" style={{backgroundColor: dotColor}} />
                )}
                {ann.kind === 'note' && <StickyNote className="size-3.5 text-amber-500" />}
                {ann.kind === 'weak' && <AlertTriangle className="size-3.5 text-rose-500" />}
                {ann.kind === 'reread' && <Bookmark className="size-3.5 text-sky-500" />}
                <span>{isFreeNote ? 'یادداشت آزاد' : kindLabel}</span>
                {ann.translationLang && (
                  <span className="rounded-full bg-[var(--reader-accent-soft)] px-2 py-0.5 text-[10px] font-bold text-[var(--reader-accent)]">
                    ترجمه
                  </span>
                )}
                {isResolved && (
                  <span className="inline-flex items-center gap-0.5 text-emerald-600">
                    · <CheckCircle2 className="size-3" />
                    {ann.kind === 'reread' ? 'خوانده شد' : 'یاد گرفته شد'}
                  </span>
                )}
              </div>
            );

            return (
              <li
                key={ann.id}
                className={cn(
                  'group rounded-2xl border border-[var(--reader-line)] bg-[var(--reader-bg)]/55 p-3.5 transition hover:border-[var(--reader-text)]/30',
                  isResolved && 'opacity-70'
                )}
              >
                {isEditing ? (
                  <div className="flex flex-col gap-2">
                    {metaRow}
                    <textarea
                      rows={3}
                      dir="rtl"
                      autoFocus
                      value={editingBody}
                      onChange={(e) => setEditingBody(e.target.value)}
                      onKeyDown={(e) => {
                        if ((e.metaKey || e.ctrlKey) && e.key === 'Enter') {
                          e.preventDefault();
                          commitEdit(ann);
                        } else if (e.key === 'Escape') {
                          e.preventDefault();
                          cancelEdit();
                        }
                      }}
                      className="w-full resize-none rounded-xl border border-[var(--reader-line)] bg-[var(--reader-surface)] px-3 py-2 text-sm leading-relaxed text-[var(--reader-text)] outline-none focus:border-[var(--reader-accent)]"
                    />
                    <div className="flex items-center justify-end gap-1.5">
                      <button
                        type="button"
                        onClick={cancelEdit}
                        className="h-7.5 cursor-pointer rounded-full px-3 text-xs font-semibold text-[var(--reader-muted)] transition hover:text-[var(--reader-text)]"
                      >
                        انصراف
                      </button>
                      <button
                        type="button"
                        disabled={isFreeNote && !editingBody.trim()}
                        onClick={() => commitEdit(ann)}
                        className="inline-flex h-7.5 cursor-pointer items-center gap-1 rounded-full bg-[var(--reader-accent)] px-3 text-xs font-bold text-white transition hover:opacity-90 disabled:cursor-not-allowed disabled:opacity-40"
                      >
                        <Check className="size-3" />
                        ذخیره
                      </button>
                    </div>
                  </div>
                ) : (
                  <div className="flex items-start justify-between gap-2">
                    {ann.selector ? (
                      <button
                        type="button"
                        onClick={() => onJumpTo(ann)}
                        className="flex min-w-0 flex-1 cursor-pointer flex-col gap-2 text-start outline-none"
                      >
                        {metaRow}
                        <p className="line-clamp-3 border-s-2 border-[var(--reader-line)] ps-2.5 text-xs leading-relaxed text-[var(--reader-muted)]">
                          <BidiText>{ann.selector.exact}</BidiText>
                        </p>
                        {ann.body && (
                          <p className="text-sm leading-relaxed text-[var(--reader-text)]">
                            <BidiText>{ann.body}</BidiText>
                          </p>
                        )}
                      </button>
                    ) : (
                      <div className="flex min-w-0 flex-1 flex-col gap-2 text-start">
                        {metaRow}
                        {ann.body && (
                          <p className="whitespace-pre-wrap text-sm leading-relaxed text-[var(--reader-text)]">
                            <BidiText>{ann.body}</BidiText>
                          </p>
                        )}
                      </div>
                    )}

                    <div className="flex shrink-0 items-center gap-0.5">
                      {onGenerateCards && (
                        <button
                          type="button"
                          title={ENTRY_COPY.readerMakeFlashcard}
                          aria-label={ENTRY_COPY.readerMakeFlashcard}
                          onClick={() => onGenerateCards(ann.id)}
                          className="grid size-7 cursor-pointer place-items-center rounded-full text-[var(--reader-muted)] opacity-60 transition hover:bg-black/5 hover:text-[var(--reader-accent)] hover:opacity-100"
                        >
                          <Layers className="size-3.5" />
                        </button>
                      )}
                      {(isFreeNote || ann.kind === 'note') && (
                        <button
                          type="button"
                          title="ویرایش"
                          aria-label="ویرایش"
                          onClick={() => startEdit(ann)}
                          className="grid size-7 cursor-pointer place-items-center rounded-full text-[var(--reader-muted)] opacity-60 transition hover:bg-black/5 hover:text-[var(--reader-text)] hover:opacity-100"
                        >
                          <Pencil className="size-3.5" />
                        </button>
                      )}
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
                )}
              </li>
            );
          })}
        </ul>
      )}
    </div>
  );
};
