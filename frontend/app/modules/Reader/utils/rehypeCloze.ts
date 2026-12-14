/** Minimal hast shapes matching rehypeBidi.ts without extra type dependencies. */
type HastText = {type: 'text'; value: string};
type HastElement = {
  type: 'element';
  tagName: string;
  properties?: Record<string, unknown>;
  children: HastNode[];
};
type HastNode = HastText | HastElement | {type: string; children?: HastNode[]};
type HastRoot = {type: 'root'; children: HastNode[]};

const CODE = new Set(['pre', 'code', 'kbd', 'samp']);
const CLOZE_RE = /\[\[([^\]]+)\]\]/g;

const isElement = (node: HastNode): node is HastElement => node.type === 'element';

const transformChildren = (parent: {children: HastNode[]}, revealed: boolean) => {
  const next: HastNode[] = [];
  for (const child of parent.children) {
    if (child.type === 'text') {
      const value = (child as HastText).value;
      if (!value.includes('[[')) {
        next.push(child);
        continue;
      }

      CLOZE_RE.lastIndex = 0;
      let lastIndex = 0;
      let match: RegExpExecArray | null = CLOZE_RE.exec(value);
      while (match !== null) {
        if (match.index > lastIndex) {
          next.push({type: 'text', value: value.slice(lastIndex, match.index)});
        }

        const answer = match[1];
        if (revealed) {
          next.push({
            type: 'element',
            tagName: 'span',
            properties: {
              'data-cloze': 'revealed',
              className: [
                'mx-1',
                'inline-block',
                'rounded-lg',
                'border-b-2',
                'border-[var(--reader-accent,var(--color-accent))]',
                'bg-[var(--reader-accent-soft,var(--color-accent-soft))]',
                'px-2',
                'py-0.5',
                'font-bold',
                'text-[var(--reader-accent,var(--color-accent))]'
              ]
            },
            children: [{type: 'text', value: answer}]
          });
        } else {
          next.push({
            type: 'element',
            tagName: 'span',
            properties: {
              'data-cloze': 'hidden',
              'aria-label': 'جای خالی',
              className: [
                'mx-1',
                'inline-block',
                'min-w-20',
                'border-b-2',
                'border-[var(--reader-accent,var(--color-accent))]',
                'px-3',
                'align-baseline',
                'select-none',
                'text-transparent'
              ]
            },
            children: [{type: 'text', value: '\u00A0\u00A0\u00A0\u00A0'}]
          });
        }

        lastIndex = match.index + match[0].length;
        match = CLOZE_RE.exec(value);
      }

      if (lastIndex < value.length) {
        next.push({type: 'text', value: value.slice(lastIndex)});
      }
      continue;
    }

    if (isElement(child) && !CODE.has(child.tagName)) {
      transformChildren(child, revealed);
    }
    next.push(child);
  }
  parent.children = next;
};

/**
 * Rehype plugin for cloze flashcards: turns `[[answer]]` into underlined blanks
 * when hidden and highlighted answers when revealed. Runs before rehypeBidi so
 * Latin inside revealed answers still gets bidi isolation.
 */
export const createRehypeCloze = (revealed: boolean) => () => (tree: HastRoot) => {
  transformChildren(tree, revealed);
};

export const rehypeClozeHidden = createRehypeCloze(false);
export const rehypeClozeRevealed = createRehypeCloze(true);
