import {Fragment, useMemo} from 'react';
import {cn} from 'tailwind-variants';

import {QUIZ_COPY} from '@Practice/constants';

import {BidiText} from '@components/ui/BidiText';
import {toFaNumber} from '@utils/number';

const BLANK_SPLIT_RE = /(_{3,})/g;

export type ClozePromptInputProps = {
  prompt: string;
  values: string[];
  onChange: (index: number, value: string) => void;
  disabled?: boolean;
  gradedCorrect?: boolean | null;
};

/**
 * Renders a quiz cloze prompt with inline RTL inputs in place of each `____` blank.
 * Inputs use `dir="rtl"` (never `dir="auto"`) and accept Persian or Latin answers.
 */
export const ClozePromptInput = ({
  prompt,
  values,
  onChange,
  disabled = false,
  gradedCorrect
}: ClozePromptInputProps) => {
  const segments = useMemo(() => {
    const parts = prompt.split(BLANK_SPLIT_RE);
    let blankIdx = 0;
    const result: Array<{type: 'text'; text: string} | {type: 'blank'; index: number}> = [];
    for (const part of parts) {
      if (/^_{3,}$/.test(part)) {
        result.push({type: 'blank', index: blankIdx});
        blankIdx += 1;
      } else if (part.length > 0) {
        result.push({type: 'text', text: part});
      }
    }
    return {items: result, hasInlineBlanks: blankIdx > 0};
  }, [prompt]);

  const inputTone =
    gradedCorrect === true
      ? 'border-emerald-500 bg-success-soft/50 text-ink'
      : gradedCorrect === false
        ? 'border-danger bg-danger-soft/40 text-ink'
        : 'border-line bg-paper/70 text-ink focus:border-accent focus:bg-surface';

  if (!segments.hasInlineBlanks) {
    return (
      <div className="flex flex-col gap-4">
        <p className="whitespace-pre-wrap text-base leading-[2] text-ink sm:text-lg">
          <BidiText>{prompt}</BidiText>
        </p>
        <input
          type="text"
          dir="rtl"
          disabled={disabled}
          value={values[0] ?? ''}
          onChange={(e) => onChange(0, e.target.value)}
          placeholder={QUIZ_COPY.clozeBlankPlaceholder}
          aria-label="پاسخ جای خالی"
          className={cn(
            'h-11 w-full max-w-md rounded-xl border-2 px-3.5 text-base font-semibold transition outline-none placeholder:text-ink-soft/50 disabled:cursor-not-allowed disabled:opacity-80',
            inputTone
          )}
        />
      </div>
    );
  }

  return (
    <div className="whitespace-pre-wrap text-base leading-[2.4] text-ink sm:text-lg">
      {segments.items.map((seg, idx) =>
        seg.type === 'text' ? (
          <Fragment key={`t-${idx}`}>
            <BidiText>{seg.text}</BidiText>
          </Fragment>
        ) : (
          <input
            key={`b-${seg.index}`}
            type="text"
            dir="rtl"
            disabled={disabled}
            value={values[seg.index] ?? ''}
            onChange={(e) => onChange(seg.index, e.target.value)}
            placeholder={QUIZ_COPY.clozeBlankPlaceholder}
            aria-label={`جای خالی ${toFaNumber(seg.index + 1)}`}
            className={cn(
              'mx-1.5 inline-block h-9 w-36 rounded-xl border-b-2 border-x border-t px-2.5 align-baseline text-center text-sm font-bold transition outline-none placeholder:font-normal placeholder:text-ink-soft/50 disabled:cursor-not-allowed disabled:opacity-85 sm:w-44 sm:text-base',
              inputTone
            )}
          />
        )
      )}
    </div>
  );
};
