import {Check, CheckCircle2, Layers, RotateCcw, Trash2, X} from 'lucide-react';
import {useEffect, useLayoutEffect, useRef, useState} from 'react';
import {cn} from 'tailwind-variants';

import type {Annotation, AnnotationUpdate} from '@API/Proxy/types';
import {ENTRY_COPY} from '@Practice/constants';

import {BidiText} from '@components/ui/BidiText';

import {ANNOTATION_KIND_META, HIGHLIGHT_COLOR_META} from '../../constants';
import {HIGHLIGHT_COLORS, HIGHLIGHT_DOT_COLORS} from '../../utils/themes';

export type MarkAnchor = {
  annotation: Annotation;
  rect: DOMRect;
};

export type AnnotationPopoverProps = {
  anchor: MarkAnchor;
  onUpdate: (annotationId: string, data: AnnotationUpdate) => void;
  onDelete: (annotationId: string) => void;
  onGenerateCards?: (annotationId: string) => void;
  onClose: () => void;
};

function computePopoverCoords(rect: DOMRect, width: number, height: number): {top: number; left: number} {
  const margin = 12;
  const gap = 8;

  let left = rect.left + rect.width / 2 - width / 2;
  left = Math.max(margin, Math.min(window.innerWidth - width - margin, left));

  let top = rect.bottom + gap;
  if (top + height > window.innerHeight - margin) {
    top = Math.max(margin, rect.top - height - gap);
  }

  return {top, left};
}

/**
 * Small popover anchored to an existing highlight/note/weak/reread mark in the article.
 * Lets the learner recolour, edit note text, resolve/unresolve, or delete.
 */
export const AnnotationPopover = ({
  anchor,
  onUpdate,
  onDelete,
  onGenerateCards,
  onClose
}: AnnotationPopoverProps) => {
  const {annotation} = anchor;
  const containerRef = useRef<HTMLDivElement>(null);

  const [body, setBody] = useState(annotation.body ?? '');
  const [editingNote, setEditingNote] = useState(annotation.kind === 'note' && !annotation.body);
  const [coords, setCoords] = useState(() => computePopoverCoords(anchor.rect, 320, 180));

  useLayoutEffect(() => {
    const el = containerRef.current;
    if (!el) return;
    const {width, height} = el.getBoundingClientRect();
    setCoords(computePopoverCoords(anchor.rect, width, height));
  }, [anchor.rect, editingNote]);

  useEffect(() => {
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        event.preventDefault();
        onClose();
      }
    };
    const handlePointerDown = (event: PointerEvent) => {
      if (containerRef.current && !containerRef.current.contains(event.target as Node)) {
        onClose();
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    document.addEventListener('pointerdown', handlePointerDown);
    return () => {
      window.removeEventListener('keydown', handleKeyDown);
      document.removeEventListener('pointerdown', handlePointerDown);
    };
  }, [onClose]);

  const showColors = annotation.kind === 'highlight' || annotation.kind === 'note';
  const showResolve = annotation.kind === 'weak' || annotation.kind === 'reread';
  const isResolved = Boolean(annotation.resolvedAt);
  const kindLabel = ANNOTATION_KIND_META[annotation.kind].label || annotation.kind;

  const handleSaveNote = () => {
    const trimmed = body.trim();
    onUpdate(annotation.id, {body: trimmed || null});
    setEditingNote(false);
  };

  return (
    <div
      ref={containerRef}
      role="dialog"
      aria-label="ویرایش نشان‌گذاری"
      style={{top: `${coords.top}px`, left: `${coords.left}px`}}
      className="fixed z-40 flex w-[min(20.5rem,calc(100vw-1.5rem))] flex-col gap-3 rounded-2xl border border-line bg-surface p-4 text-ink shadow-2xl"
    >
      <div className="flex items-center justify-between gap-2">
        <span className="text-xs font-bold text-ink-soft">{kindLabel}</span>

        <div className="flex items-center gap-1">
          <button
            type="button"
            onClick={() => {
              onDelete(annotation.id);
              onClose();
            }}
            aria-label="حذف"
            className="grid size-7 cursor-pointer place-items-center rounded-full text-ink-soft transition hover:bg-danger-soft hover:text-danger"
          >
            <Trash2 className="size-3.5" />
          </button>
          <button
            type="button"
            onClick={onClose}
            aria-label="بستن"
            className="grid size-7 cursor-pointer place-items-center rounded-full text-ink-soft transition hover:bg-ink/5 hover:text-ink"
          >
            <X className="size-3.5" />
          </button>
        </div>
      </div>

      {showColors && (
        <div className="flex items-center gap-2" role="group" aria-label="تغییر رنگ">
          {HIGHLIGHT_COLORS.map((color) => {
            const isSelected = (annotation.color ?? 'yellow') === color;
            return (
              <button
                key={color}
                type="button"
                aria-label={HIGHLIGHT_COLOR_META[color].label || color}
                onClick={() => onUpdate(annotation.id, {color})}
                className={cn(
                  'grid size-6.5 cursor-pointer place-items-center rounded-full transition outline-none',
                  isSelected && 'ring-2 ring-ink/70 ring-offset-1'
                )}
              >
                <span
                  className="size-4.5 rounded-full"
                  style={{backgroundColor: HIGHLIGHT_DOT_COLORS[color]}}
                />
              </button>
            );
          })}
        </div>
      )}

      {editingNote ? (
        <div className="flex flex-col gap-2">
          <textarea
            rows={3}
            dir="rtl"
            autoFocus
            value={body}
            onChange={(e) => setBody(e.target.value)}
            placeholder="یادداشتت را بنویس…"
            className="w-full resize-none rounded-xl border border-line bg-paper/60 px-3 py-2 text-sm leading-relaxed text-ink outline-none focus:border-ink"
          />
          <div className="flex justify-end gap-2">
            <button
              type="button"
              onClick={() => {
                setBody(annotation.body ?? '');
                setEditingNote(false);
              }}
              className="h-8 cursor-pointer rounded-full px-3 text-xs font-semibold text-ink-soft hover:bg-ink/5 hover:text-ink"
            >
              انصراف
            </button>
            <button
              type="button"
              onClick={handleSaveNote}
              className="inline-flex h-8 cursor-pointer items-center gap-1 rounded-full bg-ink px-3.5 text-xs font-bold text-paper hover:bg-ink/90"
            >
              <Check className="size-3.5" />
              ذخیره
            </button>
          </div>
        </div>
      ) : (
        <div className="flex flex-col gap-2">
          {annotation.body && (
            <p className="rounded-xl bg-paper/70 px-3 py-2 text-sm leading-relaxed text-ink">
              <BidiText>{annotation.body}</BidiText>
            </p>
          )}
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex flex-wrap items-center gap-3">
              <button
                type="button"
                onClick={() => setEditingNote(true)}
                className="cursor-pointer text-xs font-bold text-accent transition hover:underline"
              >
                {annotation.body ? 'ویرایش یادداشت' : 'افزودن یادداشت'}
              </button>

              {onGenerateCards && (
                <button
                  type="button"
                  onClick={() => {
                    onGenerateCards(annotation.id);
                    onClose();
                  }}
                  className="inline-flex cursor-pointer items-center gap-1 text-xs font-bold text-ink-soft transition hover:text-ink"
                >
                  <Layers className="size-3.5 text-accent" />
                  {ENTRY_COPY.readerMakeFlashcard}
                </button>
              )}
            </div>

            {showResolve && (
              <button
                type="button"
                onClick={() => {
                  onUpdate(annotation.id, {resolved: !isResolved});
                  onClose();
                }}
                className={cn(
                  'inline-flex h-8 cursor-pointer items-center gap-1.5 rounded-full px-3 text-xs font-bold transition',
                  isResolved
                    ? 'border border-line bg-paper text-ink-soft hover:text-ink'
                    : 'bg-emerald-600 text-white hover:bg-emerald-700'
                )}
              >
                {isResolved ? (
                  <>
                    <RotateCcw className="size-3.5" />
                    برگرداندن
                  </>
                ) : (
                  <>
                    <CheckCircle2 className="size-3.5" />
                    {annotation.kind === 'reread' ? 'خوندم' : 'یاد گرفتم'}
                  </>
                )}
              </button>
            )}
          </div>
        </div>
      )}
    </div>
  );
};
