import {splitBidi, textDir} from '@utils/bidi';

/** Minimal hast shapes; enough for this plugin without depending on @types/hast directly. */
type HastText = {type: 'text'; value: string};
type HastElement = {
  type: 'element';
  tagName: string;
  properties?: Record<string, unknown>;
  children: HastNode[];
};
type HastNode = HastText | HastElement | {type: string; children?: HastNode[]};
type HastRoot = {type: 'root'; children: HastNode[]};

const BLOCKS = new Set([
  'p',
  'li',
  'h1',
  'h2',
  'h3',
  'h4',
  'h5',
  'h6',
  'td',
  'th',
  'blockquote',
  'ul',
  'ol',
  'table',
  'dd',
  'dt'
]);
const CODE = new Set(['pre', 'code', 'kbd', 'samp']);

const isElement = (node: HastNode): node is HastElement => node.type === 'element';

const textOf = (node: HastNode): string => {
  if (node.type === 'text') return (node as HastText).value;
  return (node as {children?: HastNode[]}).children?.map(textOf).join('') ?? '';
};

/** In an RTL block, replaces each Latin run in text nodes with `<bdi dir="ltr">`. Code stays untouched. */
const isolateLatin = (parent: HastElement) => {
  const next: HastNode[] = [];
  for (const child of parent.children) {
    if (child.type === 'text') {
      for (const segment of splitBidi((child as HastText).value)) {
        next.push(
          segment.ltr
            ? {
                type: 'element',
                tagName: 'bdi',
                properties: {dir: 'ltr'},
                children: [{type: 'text', value: segment.text}]
              }
            : {type: 'text', value: segment.text}
        );
      }
      continue;
    }
    if (isElement(child) && !CODE.has(child.tagName) && !BLOCKS.has(child.tagName)) isolateLatin(child);
    next.push(child);
  }
  parent.children = next;
};

const visit = (node: HastNode) => {
  if (isElement(node)) {
    if (CODE.has(node.tagName)) return;
    if (BLOCKS.has(node.tagName)) {
      const dir = textDir(textOf(node));
      node.properties = {...node.properties, dir};
      if (dir === 'rtl') isolateLatin(node);
    }
  }
  for (const child of (node as {children?: HastNode[]}).children ?? []) visit(child);
};

/**
 * Rehype plugin: every block containing Persian is RTL with its English runs isolated;
 * blocks with only English (e.g. an English source document) stay LTR.
 * Text content is unchanged, so reader highlight offsets stay valid.
 */
export const rehypeBidi = () => (tree: HastRoot) => {
  visit(tree);
};
