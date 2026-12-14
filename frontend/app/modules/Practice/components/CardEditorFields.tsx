import {cn} from 'tailwind-variants';

import type {CardKind} from '@API/Proxy/types';
import {CARD_KIND_META, CARDS_COPY, REVIEW_COPY} from '@Practice/constants';

export type CardEditorFieldsProps = {
  kind: CardKind;
  onKindChange?: (kind: CardKind) => void;
  front: string;
  onFrontChange: (value: string) => void;
  back: string;
  onBackChange: (value: string) => void;
  showKindPicker?: boolean;
};

/** Shared form inputs for creating or editing a basic/cloze flashcard. */
export const CardEditorFields = ({
  kind,
  onKindChange,
  front,
  onFrontChange,
  back,
  onBackChange,
  showKindPicker = false
}: CardEditorFieldsProps) => (
  <div className="flex flex-col gap-4">
    {showKindPicker && onKindChange && (
      <div className="flex flex-col gap-1.5">
        <span className="text-xs font-bold text-ink-soft">{CARDS_COPY.kindLabel}</span>
        <div className="grid grid-cols-2 gap-2" role="radiogroup" aria-label={CARDS_COPY.kindLabel}>
          {(['basic', 'cloze'] as const).map((option) => {
            const active = kind === option;
            const meta = CARD_KIND_META[option];
            return (
              <button
                key={option}
                type="button"
                role="radio"
                aria-checked={active}
                onClick={() => onKindChange(option)}
                className={cn(
                  'flex cursor-pointer flex-col items-start gap-0.5 rounded-2xl border-2 px-3.5 py-2.5 text-start transition outline-none focus-visible:ring-4 focus-visible:ring-accent/30',
                  active
                    ? 'border-accent bg-accent-soft/50 text-ink'
                    : 'border-line bg-paper/50 text-ink-soft hover:border-ink/30 hover:text-ink'
                )}
              >
                <span className="text-sm font-bold text-ink">{meta.label}</span>
                <span className="text-[11px] text-ink-soft">{meta.description}</span>
              </button>
            );
          })}
        </div>
      </div>
    )}

    <label className="flex flex-col gap-1.5">
      <span className="text-xs font-bold text-ink-soft">{REVIEW_COPY.frontLabel}</span>
      <textarea
        dir="rtl"
        rows={3}
        maxLength={4000}
        value={front}
        onChange={(e) => onFrontChange(e.target.value)}
        placeholder={kind === 'cloze' ? CARDS_COPY.frontPlaceholderCloze : CARDS_COPY.frontPlaceholderBasic}
        className="w-full resize-y rounded-2xl border-2 border-line bg-paper/50 px-3.5 py-2.5 text-sm leading-relaxed text-ink transition outline-none placeholder:text-ink-soft/60 focus:border-ink focus:bg-surface"
      />
      {kind === 'cloze' && <span className="text-xs text-ink-soft">{CARDS_COPY.clozeSyntaxHelp}</span>}
    </label>

    <label className="flex flex-col gap-1.5">
      <span className="text-xs font-bold text-ink-soft">
        {kind === 'cloze' ? REVIEW_COPY.clozeBackOptional : REVIEW_COPY.backLabel}
      </span>
      <textarea
        dir="rtl"
        rows={3}
        maxLength={8000}
        value={back}
        onChange={(e) => onBackChange(e.target.value)}
        placeholder={CARDS_COPY.backPlaceholder}
        className="w-full resize-y rounded-2xl border-2 border-line bg-paper/50 px-3.5 py-2.5 text-sm leading-relaxed text-ink transition outline-none placeholder:text-ink-soft/60 focus:border-ink focus:bg-surface"
      />
    </label>
  </div>
);
