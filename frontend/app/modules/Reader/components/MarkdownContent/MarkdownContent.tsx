import {memo} from 'react';
import type {Components} from 'react-markdown';
import Markdown from 'react-markdown';
import remarkGfm from 'remark-gfm';
import {cn} from 'tailwind-variants';

import {rehypeBidi} from '../../utils/rehypeBidi';
import {rehypeClozeHidden, rehypeClozeRevealed} from '../../utils/rehypeCloze';

function createMarkdownComponents(readerMode: boolean): Components {
  const textColor = readerMode ? 'text-[var(--reader-text)]' : 'text-ink';
  const mutedColor = readerMode ? 'text-[var(--reader-muted)]' : 'text-ink-soft';
  const surfaceBg = readerMode ? 'bg-[var(--reader-surface)]' : 'bg-surface';
  const lineBorder = readerMode ? 'border-[var(--reader-line)]' : 'border-line';
  const accentText = readerMode ? 'text-[var(--reader-accent)]' : 'text-accent';
  const accentBorder = readerMode ? 'border-[var(--reader-accent)]/60' : 'border-accent/60';
  const bodySize = readerMode
    ? 'text-[length:var(--reader-font-size)] leading-[var(--reader-line-height)]'
    : 'text-[1.05rem] leading-[1.9]';
  const listLeading = readerMode ? 'leading-[var(--reader-line-height)]' : 'leading-[1.9]';

  return {
    h1: ({children, dir}) => (
      <h1 dir={dir} className={cn('mt-10 mb-4 text-2xl font-black tracking-tight sm:text-3xl', textColor)}>
        {children}
      </h1>
    ),
    h2: ({children, dir}) => (
      <h2 dir={dir} className={cn('mt-9 mb-3.5 text-xl font-bold tracking-tight sm:text-2xl', textColor)}>
        {children}
      </h2>
    ),
    h3: ({children, dir}) => (
      <h3 dir={dir} className={cn('mt-7 mb-3 text-lg font-bold sm:text-xl', textColor)}>
        {children}
      </h3>
    ),
    h4: ({children, dir}) => (
      <h4 dir={dir} className={cn('mt-6 mb-2.5 text-base font-bold', textColor)}>
        {children}
      </h4>
    ),
    h5: ({children, dir}) => (
      <h5 dir={dir} className={cn('mt-5 mb-2 text-sm font-bold', textColor)}>
        {children}
      </h5>
    ),
    h6: ({children, dir}) => (
      <h6 dir={dir} className={cn('mt-5 mb-2 text-sm font-semibold', mutedColor)}>
        {children}
      </h6>
    ),
    p: ({children, dir}) => (
      <p dir={dir} className={cn('my-5', bodySize, textColor)}>
        {children}
      </p>
    ),
    ul: ({children, dir}) => (
      <ul dir={dir} className={cn('my-5 list-disc space-y-2 ps-6', bodySize, textColor)}>
        {children}
      </ul>
    ),
    ol: ({children, dir}) => (
      <ol dir={dir} className={cn('my-5 list-decimal space-y-2 ps-6', bodySize, textColor)}>
        {children}
      </ol>
    ),
    li: ({children, dir}) => (
      <li dir={dir} className={listLeading}>
        {children}
      </li>
    ),
    blockquote: ({children, dir}) => (
      <blockquote
        dir={dir}
        className={cn(
          'my-6 border-s-4 py-2 ps-4 pe-3 italic [&>p]:my-2',
          accentBorder,
          surfaceBg,
          mutedColor
        )}
      >
        {children}
      </blockquote>
    ),
    pre: ({children}) => (
      <pre
        dir="ltr"
        className={cn(
          'my-6 overflow-x-auto rounded-2xl border p-4 text-left font-mono text-sm leading-relaxed [&>code]:bg-transparent [&>code]:p-0 [&>code]:text-inherit',
          lineBorder,
          surfaceBg,
          textColor
        )}
      >
        {children}
      </pre>
    ),
    code: ({children, className}) => (
      <code
        dir="ltr"
        className={
          className
            ? `font-mono text-sm ${className}`
            : cn(
                'rounded-md px-1.5 py-0.5 font-mono text-[0.9em]',
                readerMode ? 'bg-[var(--reader-line)]/60' : 'bg-line/60',
                textColor
              )
        }
      >
        {children}
      </code>
    ),
    a: ({href, children}) => (
      <a
        href={href}
        target="_blank"
        rel="noopener noreferrer"
        className={cn('font-medium underline underline-offset-4 transition hover:opacity-80', accentText)}
      >
        {children}
      </a>
    ),
    hr: () => <hr className={cn('my-8', lineBorder)} />,
    table: ({children, dir}) => (
      <div className={cn('my-6 overflow-x-auto rounded-2xl border', lineBorder, surfaceBg)}>
        <table dir={dir} className="w-full border-collapse text-sm">
          {children}
        </table>
      </div>
    ),
    thead: ({children}) => (
      <thead className={cn('border-b', lineBorder, readerMode ? 'bg-[var(--reader-bg)]/70' : 'bg-paper/70')}>
        {children}
      </thead>
    ),
    tr: ({children}) => (
      <tr
        className={cn(
          'border-b last:border-b-0',
          readerMode ? 'border-[var(--reader-line)]/60' : 'border-line/60'
        )}
      >
        {children}
      </tr>
    ),
    th: ({children, dir}) => (
      <th dir={dir} className={cn('px-4 py-2.5 text-start font-bold', textColor)}>
        {children}
      </th>
    ),
    td: ({children, dir}) => (
      <td dir={dir} className={cn('px-4 py-2.5 leading-relaxed', textColor)}>
        {children}
      </td>
    ),
    img: ({src, alt}) => (
      <img
        src={src}
        alt={alt ?? ''}
        loading="lazy"
        className={cn('my-6 max-w-full rounded-2xl border', lineBorder)}
      />
    )
  };
}

const defaultComponents = createMarkdownComponents(false);
const readerComponents = createMarkdownComponents(true);

const defaultPlugins = [rehypeBidi];
const clozeHiddenPlugins = [rehypeClozeHidden, rehypeBidi];
const clozeRevealedPlugins = [rehypeClozeRevealed, rehypeBidi];

export type MarkdownContentProps = {
  content: string;
  /** When true, adopts `--reader-*` CSS variables for theme, font size, and line height. */
  readerMode?: boolean;
  /** Renders `[[answer]]` cloze blanks as underlined gaps (`hidden`) or highlighted answers (`revealed`). */
  clozeMode?: 'hidden' | 'revealed';
};

function normalizeMarkdownContent(raw: string): string {
  let text = raw;
  for (let i = 0; i < 2; i++) {
    const trimmed = text.trim();
    if (trimmed.length < 2 || !trimmed.startsWith('"') || !trimmed.endsWith('"')) break;
    if (!trimmed.includes('\\n') && !trimmed.includes('\\"')) break;
    try {
      const parsed: unknown = JSON.parse(trimmed);
      if (typeof parsed === 'string' && parsed.trim() !== '') {
        text = parsed;
        continue;
      }
    } catch {
      break;
    }
    break;
  }
  if (!text.includes('\n') && (text.match(/\\n/g)?.length ?? 0) >= 2) {
    let trimmed = text.trim();
    if (trimmed.length >= 2 && trimmed.startsWith('"') && trimmed.endsWith('"')) {
      trimmed = trimmed.slice(1, -1);
    }
    text = trimmed.replace(/\\r\\n|\\n|\\t|\\"/g, (m) => {
      if (m === '\\t') return '\t';
      if (m === '\\"') return '"';
      return '\n';
    });
  }
  return text;
}

/**
 * Renders sanitized Markdown (no raw HTML) with per-block bidi and comfortable reading typography.
 * Memoized so DOM highlight marks injected into the article container stay intact across parent renders.
 */
export const MarkdownContent = memo(({content, readerMode = false, clozeMode}: MarkdownContentProps) => {
  const normalized = normalizeMarkdownContent(content);
  const rehypePlugins =
    clozeMode === 'hidden'
      ? clozeHiddenPlugins
      : clozeMode === 'revealed'
        ? clozeRevealedPlugins
        : defaultPlugins;

  return (
    <div className={cn('break-words', readerMode && 'reader-ruled')}>
      <Markdown
        remarkPlugins={[remarkGfm]}
        rehypePlugins={rehypePlugins}
        components={readerMode ? readerComponents : defaultComponents}
      >
        {normalized}
      </Markdown>
    </div>
  );
});
