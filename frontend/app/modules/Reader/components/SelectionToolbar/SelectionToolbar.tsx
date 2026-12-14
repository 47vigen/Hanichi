import {
  AlertTriangle,
  Bookmark,
  Check,
  Languages,
  MessageSquare,
  Sparkles,
  StickyNote,
  Wand2,
  X
} from 'lucide-react';
import {useEffect, useLayoutEffect, useRef, useState} from 'react';
import {cn} from 'tailwind-variants';

import type {HighlightColor, QuestionMode, TextSelector} from '@API/Proxy/types';

import {BidiText} from '@components/ui/BidiText';

import {ANNOTATION_KIND_META, HIGHLIGHT_COLOR_META, QUESTION_MODE_META, SELECTION_TIP} from '../../constants';
import {HIGHLIGHT_COLORS, HIGHLIGHT_DOT_COLORS} from '../../utils/themes';

const TIP_SEEN_KEY = 'hanichishi:reader-selection-tip-seen';

export type SelectionAnchor = {
  selector: TextSelector;
  rect: DOMRect;
};

export type SelectionToolbarProps = {
  anchor: SelectionAnchor;
  annotationsDisabled?: boolean;
  onHighlight: (color: HighlightColor) => void;
  onCreateNote: (body: string, color: HighlightColor) => void;
  onMarkWeak: () => void;
  onMarkReread: () => void;
  onAsk: (mode: QuestionMode, selector: TextSelector) => void;
  onClose: () => void;
};

const AI_MODES: {mode: QuestionMode; icon: typeof MessageSquare}[] = [
  {mode: 'ask', icon: MessageSquare},
  {mode: 'explain', icon: Sparkles},
  {mode: 'simplify', icon: Wand2},
  {mode: 'translate', icon: Languages}
];

function computeFloatingPosition(
  anchorRect: DOMRect,
  popupWidth: number,
  popupHeight: number
): {top: number; left: number} {
  const margin = 12;
  const gap = 10;

  let left = anchorRect.left + anchorRect.width / 2 - popupWidth / 2;
  left = Math.max(margin, Math.min(window.innerWidth - popupWidth - margin, left));

  let top = anchorRect.top - popupHeight - gap;
  if (top < margin) {
    top = Math.min(window.innerHeight - popupHeight - margin, anchorRect.bottom + gap);
  }

  return {top: Math.max(margin, top), left};
}

/**
 * Floating toolbar shown over selected text inside the Reader article.
 * Offers highlight dots, inline note creation, weak/reread marks, and AI passage actions.
 */
export const SelectionToolbar = ({
  anchor,
  annotationsDisabled = false,
  onHighlight,
  onCreateNote,
  onMarkWeak,
  onMarkReread,
  onAsk,
  onClose
}: SelectionToolbarProps) => {
  const containerRef = useRef<HTMLDivElement>(null);
  const textareaRef = useRef<HTMLTextAreaElement>(null);

  const [mode, setMode] = useState<'toolbar' | 'note'>('toolbar');
  const [noteBody, setNoteBody] = useState('');
  const [noteColor, setNoteColor] = useState<HighlightColor>('yellow');
  const [coords, setCoords] = useState<{top: number; left: number}>(() =>
    computeFloatingPosition(anchor.rect, 340, 96)
  );
  const [showTip] = useState(() => {
    if (!SELECTION_TIP.trim()) return false;
    try {
      const seen = window.localStorage.getItem(TIP_SEEN_KEY);
      if (!seen) {
        window.localStorage.setItem(TIP_SEEN_KEY, '1');
        return true;
      }
      return false;
    } catch {
      return false;
    }
  });

  useLayoutEffect(() => {
    const el = containerRef.current;
    if (!el) return;
    const {width, height} = el.getBoundingClientRect();
    setCoords(computeFloatingPosition(anchor.rect, width, height));
  }, [anchor.rect, mode]);

  useEffect(() => {
    if (mode === 'note') {
      textareaRef.current?.focus();
    }
  }, [mode]);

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

  const handleSaveNote = () => {
    const trimmed = noteBody.trim();
    if (!trimmed) return;
    onCreateNote(trimmed, noteColor);
  };

  return (
    <div
      ref={containerRef}
      role="dialog"
      aria-label={mode === 'note' ? 'نوشتن یادداشت' : 'ابزارهای متن انتخاب‌شده'}
      style={{top: `${coords.top}px`, left: `${coords.left}px`}}
      className="fixed z-40 max-w-[calc(100vw-1.5rem)]"
    >
      {mode === 'toolbar' ? (
        <div className="flex flex-col items-center gap-1.5">
          <div className="flex flex-col gap-1.5 rounded-2xl border border-white/10 bg-[#1c1b22] p-2 text-[#faf8f5] shadow-2xl">
            {/* Row 1: highlight dots + note + weak + reread */}
            <div
              className={cn('flex flex-wrap items-center gap-1', annotationsDisabled && 'opacity-40')}
              title={annotationsDisabled ? 'یادداشت و هایلایت فقط روی متن اصلی فعال است' : undefined}
            >
              <div className="flex items-center gap-1.5 px-1.5" role="group" aria-label="رنگ هایلایت">
                {HIGHLIGHT_COLORS.map((color) => {
                  const meta = HIGHLIGHT_COLOR_META[color];
                  return (
                    <button
                      key={color}
                      type="button"
                      disabled={annotationsDisabled}
                      title={
                        annotationsDisabled
                          ? 'یادداشت و هایلایت فقط روی متن اصلی فعال است'
                          : meta.label || color
                      }
                      aria-label={`هایلایت ${meta.label || color}`}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => onHighlight(color)}
                      className="grid size-6 cursor-pointer place-items-center rounded-full transition hover:scale-115 focus-visible:ring-2 focus-visible:ring-white/70 focus-visible:outline-none disabled:cursor-not-allowed disabled:hover:scale-100"
                    >
                      <span
                        className="size-4 rounded-full ring-1 ring-white/30"
                        style={{backgroundColor: HIGHLIGHT_DOT_COLORS[color]}}
                      />
                    </button>
                  );
                })}
              </div>

              <span aria-hidden="true" className="mx-0.5 h-5 w-px bg-white/15" />

              <button
                type="button"
                disabled={annotationsDisabled}
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => setMode('note')}
                className="inline-flex h-8 cursor-pointer items-center gap-1.5 rounded-xl px-2.5 text-xs font-semibold text-white/90 transition hover:bg-white/12 focus-visible:ring-2 focus-visible:ring-white/60 focus-visible:outline-none disabled:cursor-not-allowed disabled:hover:bg-transparent"
              >
                <StickyNote className="size-3.5 text-amber-300" />
                {ANNOTATION_KIND_META.note.label || 'یادداشت'}
              </button>

              <button
                type="button"
                disabled={annotationsDisabled}
                onMouseDown={(e) => e.preventDefault()}
                onClick={onMarkWeak}
                title={
                  annotationsDisabled
                    ? 'یادداشت و هایلایت فقط روی متن اصلی فعال است'
                    : ANNOTATION_KIND_META.weak.description || undefined
                }
                className="inline-flex h-8 cursor-pointer items-center gap-1.5 rounded-xl px-2.5 text-xs font-semibold text-white/90 transition hover:bg-white/12 focus-visible:ring-2 focus-visible:ring-white/60 focus-visible:outline-none disabled:cursor-not-allowed disabled:hover:bg-transparent"
              >
                <AlertTriangle className="size-3.5 text-rose-400" />
                {ANNOTATION_KIND_META.weak.label || 'خوب یاد نگرفتم'}
              </button>

              <button
                type="button"
                disabled={annotationsDisabled}
                onMouseDown={(e) => e.preventDefault()}
                onClick={onMarkReread}
                title={
                  annotationsDisabled
                    ? 'یادداشت و هایلایت فقط روی متن اصلی فعال است'
                    : ANNOTATION_KIND_META.reread.description || undefined
                }
                className="inline-flex h-8 cursor-pointer items-center gap-1.5 rounded-xl px-2.5 text-xs font-semibold text-white/90 transition hover:bg-white/12 focus-visible:ring-2 focus-visible:ring-white/60 focus-visible:outline-none disabled:cursor-not-allowed disabled:hover:bg-transparent"
              >
                <Bookmark className="size-3.5 text-sky-400" />
                {ANNOTATION_KIND_META.reread.label || 'بعداً دوباره بخوان'}
              </button>
            </div>

            {/* Row 2: AI passage actions */}
            <div className="flex flex-wrap items-center gap-1 border-t border-white/10 pt-1.5">
              {AI_MODES.map(({mode: qMode, icon: Icon}) => {
                const meta = QUESTION_MODE_META[qMode];
                return (
                  <button
                    key={qMode}
                    type="button"
                    onMouseDown={(e) => e.preventDefault()}
                    onClick={() => onAsk(qMode, anchor.selector)}
                    className="inline-flex h-7.5 cursor-pointer items-center gap-1.5 rounded-xl px-2.5 text-xs font-semibold text-white/85 transition hover:bg-white/12 hover:text-white focus-visible:ring-2 focus-visible:ring-white/60 focus-visible:outline-none"
                  >
                    <Icon className="size-3.5 text-orange-300" />
                    {meta.label || qMode}
                  </button>
                );
              })}
            </div>
          </div>

          {showTip && (
            <p className="rounded-full bg-[#1c1b22]/90 px-3 py-1 text-[11px] text-white/80 shadow-md">
              {SELECTION_TIP}
            </p>
          )}
        </div>
      ) : (
        <div className="flex w-[min(22rem,calc(100vw-1.5rem))] flex-col gap-3 rounded-2xl border border-line bg-surface p-4 text-ink shadow-2xl">
          <div className="flex items-center justify-between gap-2">
            <div className="flex items-center gap-1.5">
              {HIGHLIGHT_COLORS.map((color) => (
                <button
                  key={color}
                  type="button"
                  aria-label={`رنگ ${HIGHLIGHT_COLOR_META[color].label || color}`}
                  onClick={() => setNoteColor(color)}
                  className={cn(
                    'grid size-6 cursor-pointer place-items-center rounded-full transition outline-none',
                    noteColor === color && 'ring-2 ring-ink/60 ring-offset-1'
                  )}
                >
                  <span
                    className="size-4 rounded-full"
                    style={{backgroundColor: HIGHLIGHT_DOT_COLORS[color]}}
                  />
                </button>
              ))}
            </div>

            <button
              type="button"
              onClick={onClose}
              aria-label="بستن"
              className="grid size-7 cursor-pointer place-items-center rounded-full text-ink-soft transition hover:bg-ink/5 hover:text-ink"
            >
              <X className="size-4" />
            </button>
          </div>

          <p className="line-clamp-2 border-s-2 border-accent/60 ps-2.5 text-xs leading-relaxed text-ink-soft">
            <BidiText>{anchor.selector.exact}</BidiText>
          </p>

          <textarea
            ref={textareaRef}
            rows={3}
            dir="rtl"
            value={noteBody}
            onChange={(e) => setNoteBody(e.target.value)}
            onKeyDown={(e) => {
              if ((e.metaKey || e.ctrlKey) && e.key === 'Enter') {
                e.preventDefault();
                handleSaveNote();
              }
            }}
            placeholder="یادداشتت را اینجا بنویس…"
            className="w-full resize-none rounded-xl border border-line bg-paper/60 px-3 py-2 text-sm leading-relaxed text-ink outline-none transition placeholder:text-ink-soft/60 focus:border-ink"
          />

          <div className="flex items-center justify-end gap-2">
            <button
              type="button"
              onClick={onClose}
              className="h-8 cursor-pointer rounded-full px-3 text-xs font-semibold text-ink-soft transition hover:bg-ink/5 hover:text-ink"
            >
              انصراف
            </button>
            <button
              type="button"
              disabled={!noteBody.trim()}
              onClick={handleSaveNote}
              className="inline-flex h-8 cursor-pointer items-center gap-1.5 rounded-full bg-ink px-4 text-xs font-bold text-paper transition hover:bg-ink/90 disabled:cursor-not-allowed disabled:opacity-40"
            >
              <Check className="size-3.5" />
              ذخیره
            </button>
          </div>
        </div>
      )}
    </div>
  );
};
