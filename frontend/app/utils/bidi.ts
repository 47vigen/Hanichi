/**
 * Bidi helpers for mixed Persian/English text.
 *
 * The UI is RTL. Text that contains any Persian stays RTL, and every Latin run inside it
 * (product names, code identifiers, `useQuery()`, «React 18») is isolated as LTR, so the
 * neutral characters next to it (spaces, brackets, punctuation) cannot jump around.
 * Text with no Persian at all is shown as one LTR island inside the RTL layout.
 */

const RTL_CHAR = /[֐-ࣿיִ-﷿ﹰ-﻿]/;
const RTL_CHARS = '\\u0590-\\u08FF\\uFB1D-\\uFDFF\\uFE70-\\uFEFF';
/** A Latin run starts with a Latin letter and continues until a Persian letter or a line break. */
const LATIN_RUN = new RegExp(`[A-Za-z\\u00C0-\\u024F][^${RTL_CHARS}\\n]*`, 'g');
const TRAILING_SENTENCE = /[\s.,;:!?…]$/;
const PAIRS: Record<string, string> = {')': '(', ']': '[', '}': '{', '>': '<'};

export type BidiSegment = {text: string; ltr: boolean};

/** True when the text contains any Persian/Arabic/Hebrew letter. */
export const hasRtl = (text: string): boolean => RTL_CHAR.test(text);

/** The direction a block of text should use: RTL whenever it contains Persian. */
export const textDir = (text: string): 'rtl' | 'ltr' =>
  hasRtl(text) || !/[A-Za-z]/.test(text) ? 'rtl' : 'ltr';

const count = (text: string, ch: string) => text.split(ch).length - 1;

/** Drops trailing spaces, sentence punctuation and unbalanced closing brackets/quotes from a Latin run. */
const trimRun = (run: string): string => {
  let out = run;
  for (;;) {
    const last = out.at(-1);
    if (!last) return out;
    if (TRAILING_SENTENCE.test(last)) {
      out = out.slice(0, -1);
      continue;
    }
    const open = PAIRS[last];
    if (open && count(out, last) > count(out, open)) {
      out = out.slice(0, -1);
      continue;
    }
    if ((last === '"' || last === "'" || last === '`') && count(out, last) % 2 === 1) {
      out = out.slice(0, -1);
      continue;
    }
    return out;
  }
};

/**
 * Splits text into RTL and LTR segments. Text without Persian becomes a single LTR segment;
 * otherwise every Latin run becomes its own LTR segment.
 */
export const splitBidi = (text: string): BidiSegment[] => {
  if (!text) return [];
  if (!hasRtl(text)) return /[A-Za-z]/.test(text) ? [{text, ltr: true}] : [{text, ltr: false}];

  const segments: BidiSegment[] = [];
  let cursor = 0;
  for (const match of text.matchAll(LATIN_RUN)) {
    const run = trimRun(match[0]);
    if (!run) continue;
    const start = match.index;
    if (start > cursor) segments.push({text: text.slice(cursor, start), ltr: false});
    segments.push({text: run, ltr: true});
    cursor = start + run.length;
  }
  if (cursor < text.length) segments.push({text: text.slice(cursor), ltr: false});
  return segments;
};
