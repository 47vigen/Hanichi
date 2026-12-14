import type {Annotation, TextSelector} from '@API/Proxy/types';

const CONTEXT_LENGTH = 32;
const MAX_EXACT_LENGTH = 4000;

export type TextSpan = {
  start: number;
  end: number;
};

export type ResolvedAnnotationSpan = TextSpan & {
  annotation: Annotation;
};

export type MarkSegment = TextSpan & {
  annotation: Annotation;
};

/** Counts matching characters from the end of `before` against the end of `prefix`. */
function scorePrefix(before: string, prefix: string): number {
  if (!prefix || !before) return 0;
  let score = 0;
  let i = before.length - 1;
  let j = prefix.length - 1;
  while (i >= 0 && j >= 0 && before[i] === prefix[j]) {
    score++;
    i--;
    j--;
  }
  return score;
}

/** Counts matching characters from the start of `after` against the start of `suffix`. */
function scoreSuffix(after: string, suffix: string): number {
  if (!suffix || !after) return 0;
  let score = 0;
  const max = Math.min(after.length, suffix.length);
  while (score < max && after[score] === suffix[score]) {
    score++;
  }
  return score;
}

/**
 * Pure text-anchoring resolver.
 * Tries the stored UTF-16 `start`/`end` offsets first; if the text drifted, searches all
 * occurrences of `exact` and picks the one whose surrounding `prefix`/`suffix` match best.
 */
export function findSelectorOffsets(fullText: string, selector: TextSelector): TextSpan | null {
  const {exact, start, end, prefix = '', suffix = ''} = selector;
  if (!exact) return null;

  if (start >= 0 && end <= fullText.length && end > start && fullText.slice(start, end) === exact) {
    return {start, end};
  }

  let bestIdx = -1;
  let bestScore = -1;
  let bestDistance = Number.POSITIVE_INFINITY;

  let searchFrom = 0;
  while (searchFrom <= fullText.length - exact.length) {
    const idx = fullText.indexOf(exact, searchFrom);
    if (idx === -1) break;

    const before = fullText.slice(Math.max(0, idx - prefix.length), idx);
    const after = fullText.slice(idx + exact.length, idx + exact.length + suffix.length);
    const score = scorePrefix(before, prefix) + scoreSuffix(after, suffix);
    const distance = Math.abs(idx - start);

    if (score > bestScore || (score === bestScore && distance < bestDistance)) {
      bestScore = score;
      bestDistance = distance;
      bestIdx = idx;
    }

    searchFrom = idx + 1;
  }

  if (bestIdx === -1) return null;
  return {start: bestIdx, end: bestIdx + exact.length};
}

const KIND_PRIORITY: Record<Annotation['kind'], number> = {
  highlight: 1,
  note: 2,
  reread: 3,
  weak: 4
};

/**
 * Splits potentially overlapping annotation spans into atomic non-overlapping segments,
 * choosing the highest-priority (or most recently created) annotation for each segment.
 */
export function segmentAnnotationSpans(spans: ResolvedAnnotationSpan[]): MarkSegment[] {
  if (spans.length === 0) return [];

  const points = new Set<number>();
  for (const span of spans) {
    if (span.end > span.start) {
      points.add(span.start);
      points.add(span.end);
    }
  }

  const sortedPoints = Array.from(points).sort((a, b) => a - b);
  const segments: MarkSegment[] = [];

  for (let i = 0; i < sortedPoints.length - 1; i++) {
    const segStart = sortedPoints[i];
    const segEnd = sortedPoints[i + 1];

    let winner: Annotation | null = null;
    for (const span of spans) {
      if (span.start <= segStart && span.end >= segEnd) {
        if (!winner) {
          winner = span.annotation;
        } else {
          const aPrio = KIND_PRIORITY[span.annotation.kind];
          const bPrio = KIND_PRIORITY[winner.kind];
          if (aPrio > bPrio || (aPrio === bPrio && span.annotation.createdAt >= winner.createdAt)) {
            winner = span.annotation;
          }
        }
      }
    }

    if (winner) {
      const prev = segments[segments.length - 1];
      if (prev && prev.end === segStart && prev.annotation.id === winner.id) {
        prev.end = segEnd;
      } else {
        segments.push({start: segStart, end: segEnd, annotation: winner});
      }
    }
  }

  return segments;
}

/** Computes the UTF-16 offset of a DOM boundary `(container, offset)` within `root.textContent`. */
function getUtf16Offset(root: HTMLElement, container: Node, offset: number): number | null {
  if (!root.contains(container)) return null;
  const preRange = root.ownerDocument.createRange();
  preRange.selectNodeContents(root);
  try {
    preRange.setEnd(container, offset);
  } catch {
    return null;
  }
  return preRange.toString().length;
}

/**
 * Builds a W3C-style `TextSelector` from a DOM `Range` inside the rendered Markdown `root`.
 * Trims leading/trailing whitespace while keeping `start`/`end` aligned with `root.textContent`.
 */
export function selectorFromRange(root: HTMLElement, range: Range): TextSelector | null {
  if (range.collapsed) return null;
  if (!root.contains(range.startContainer) || !root.contains(range.endContainer)) return null;

  const rawStart = getUtf16Offset(root, range.startContainer, range.startOffset);
  const rawEnd = getUtf16Offset(root, range.endContainer, range.endOffset);
  if (rawStart === null || rawEnd === null || rawEnd <= rawStart) return null;

  const fullText = root.textContent ?? '';
  let start = rawStart;
  let end = Math.min(rawEnd, fullText.length);

  while (start < end && /\s/.test(fullText[start])) start++;
  while (end > start && /\s/.test(fullText[end - 1])) end--;

  if (end <= start) return null;

  if (end - start > MAX_EXACT_LENGTH) {
    end = start + MAX_EXACT_LENGTH;
  }

  const exact = fullText.slice(start, end);
  if (!exact) return null;

  const prefix = fullText.slice(Math.max(0, start - CONTEXT_LENGTH), start);
  const suffix = fullText.slice(end, Math.min(fullText.length, end + CONTEXT_LENGTH));

  return {
    exact,
    prefix: prefix || undefined,
    suffix: suffix || undefined,
    start,
    end
  };
}

/** Resolves a `TextSelector` back to a DOM `Range` inside `root`, or `null` if not found. */
export function rangeFromSelector(root: HTMLElement, selector: TextSelector): Range | null {
  const fullText = root.textContent ?? '';
  const span = findSelectorOffsets(fullText, selector);
  if (!span) return null;

  const doc = root.ownerDocument;
  const walker = doc.createTreeWalker(root, NodeFilter.SHOW_TEXT);

  let startNode: Text | null = null;
  let startOffset = 0;
  let endNode: Text | null = null;
  let endOffset = 0;
  let pos = 0;

  let current = walker.nextNode() as Text | null;
  while (current) {
    const len = current.data.length;
    const nodeEnd = pos + len;

    if (!startNode && span.start >= pos && span.start < nodeEnd) {
      startNode = current;
      startOffset = span.start - pos;
    }

    if (span.end > pos && span.end <= nodeEnd) {
      endNode = current;
      endOffset = span.end - pos;
      break;
    }

    pos = nodeEnd;
    current = walker.nextNode() as Text | null;
  }

  if (!startNode || !endNode) return null;

  const range = doc.createRange();
  range.setStart(startNode, startOffset);
  range.setEnd(endNode, endOffset);
  return range;
}

/** Removes all injected `<mark data-annotation-id>` wrappers and normalizes text nodes. */
export function clearAnnotationMarks(root: HTMLElement): void {
  const marks = root.querySelectorAll('mark[data-annotation-id]');
  if (marks.length === 0) return;

  for (const mark of marks) {
    const parent = mark.parentNode;
    if (!parent) continue;
    while (mark.firstChild) {
      parent.insertBefore(mark.firstChild, mark);
    }
    parent.removeChild(mark);
  }
  root.normalize();
}

function createMarkElement(doc: Document, annotation: Annotation): HTMLElement {
  const mark = doc.createElement('mark');
  mark.dataset.annotationId = annotation.id;
  mark.dataset.annotationKind = annotation.kind;
  if (annotation.color) {
    mark.dataset.annotationColor = annotation.color;
  } else if (annotation.kind === 'highlight' || annotation.kind === 'note') {
    mark.dataset.annotationColor = 'yellow';
  }
  if (annotation.resolvedAt) {
    mark.dataset.annotationResolved = 'true';
  }
  return mark;
}

/**
 * Wraps resolved annotation ranges in `<mark data-annotation-id>` elements across text nodes.
 * Idempotent: unwraps existing marks first so it can safely re-run whenever annotations or content change.
 */
export function applyAnnotationMarks(root: HTMLElement, annotations: Annotation[]): void {
  clearAnnotationMarks(root);
  if (annotations.length === 0) return;

  const fullText = root.textContent ?? '';
  if (!fullText) return;

  const resolved: ResolvedAnnotationSpan[] = [];
  for (const annotation of annotations) {
    if (!annotation.selector) continue;
    const span = findSelectorOffsets(fullText, annotation.selector);
    if (span) {
      resolved.push({...span, annotation});
    }
  }

  const segments = segmentAnnotationSpans(resolved);
  if (segments.length === 0) return;

  const doc = root.ownerDocument;
  const textNodes: {node: Text; start: number; end: number}[] = [];
  const walker = doc.createTreeWalker(root, NodeFilter.SHOW_TEXT);

  let pos = 0;
  let current = walker.nextNode() as Text | null;
  while (current) {
    const len = current.data.length;
    if (len > 0) {
      textNodes.push({node: current, start: pos, end: pos + len});
    }
    pos += len;
    current = walker.nextNode() as Text | null;
  }

  // Process text nodes and slice each one according to overlapping segments.
  let segIdx = 0;
  for (const entry of textNodes) {
    while (segIdx < segments.length && segments[segIdx].end <= entry.start) {
      segIdx++;
    }
    if (segIdx >= segments.length) break;
    if (segments[segIdx].start >= entry.end) continue;

    const parent = entry.node.parentNode;
    if (!parent) continue;

    const frag = doc.createDocumentFragment();
    const text = entry.node.data;
    let cursor = entry.start;
    let localIdx = segIdx;

    while (localIdx < segments.length && segments[localIdx].start < entry.end) {
      const seg = segments[localIdx];
      const sliceStart = Math.max(cursor, seg.start);
      const sliceEnd = Math.min(entry.end, seg.end);

      if (sliceStart > cursor) {
        frag.appendChild(doc.createTextNode(text.slice(cursor - entry.start, sliceStart - entry.start)));
      }

      if (sliceEnd > sliceStart) {
        const mark = createMarkElement(doc, seg.annotation);
        mark.textContent = text.slice(sliceStart - entry.start, sliceEnd - entry.start);
        frag.appendChild(mark);
        cursor = sliceEnd;
      }

      if (seg.end <= entry.end) {
        localIdx++;
      } else {
        break;
      }
    }

    if (cursor < entry.end) {
      frag.appendChild(doc.createTextNode(text.slice(cursor - entry.start)));
    }

    parent.replaceChild(frag, entry.node);
  }
}

/** Scrolls the first mark for `annotationId` into view and briefly flashes all of its segments. */
export function scrollToAnnotation(root: HTMLElement, annotationId: string): boolean {
  const escaped = typeof CSS !== 'undefined' && CSS.escape ? CSS.escape(annotationId) : annotationId;
  const marks = root.querySelectorAll<HTMLElement>(`mark[data-annotation-id="${escaped}"]`);
  if (marks.length === 0) return false;

  marks[0].scrollIntoView({behavior: 'smooth', block: 'center'});

  for (const mark of marks) {
    delete mark.dataset.annotationFlash;
    // Force reflow so consecutive clicks re-trigger the animation.
    void mark.offsetWidth;
    mark.dataset.annotationFlash = 'true';
  }

  window.setTimeout(() => {
    for (const mark of marks) {
      if (mark.isConnected) {
        delete mark.dataset.annotationFlash;
      }
    }
  }, 1500);

  return true;
}
