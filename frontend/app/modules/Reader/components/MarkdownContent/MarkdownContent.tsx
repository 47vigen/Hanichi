import type {Components} from 'react-markdown';
import Markdown from 'react-markdown';
import remarkGfm from 'remark-gfm';

const markdownComponents: Components = {
  h1: ({children}) => (
    <h1 dir="auto" className="mt-10 mb-4 text-2xl font-black tracking-tight text-ink sm:text-3xl">
      {children}
    </h1>
  ),
  h2: ({children}) => (
    <h2 dir="auto" className="mt-9 mb-3.5 text-xl font-bold tracking-tight text-ink sm:text-2xl">
      {children}
    </h2>
  ),
  h3: ({children}) => (
    <h3 dir="auto" className="mt-7 mb-3 text-lg font-bold text-ink sm:text-xl">
      {children}
    </h3>
  ),
  h4: ({children}) => (
    <h4 dir="auto" className="mt-6 mb-2.5 text-base font-bold text-ink">
      {children}
    </h4>
  ),
  h5: ({children}) => (
    <h5 dir="auto" className="mt-5 mb-2 text-sm font-bold text-ink">
      {children}
    </h5>
  ),
  h6: ({children}) => (
    <h6 dir="auto" className="mt-5 mb-2 text-sm font-semibold text-ink-soft">
      {children}
    </h6>
  ),
  p: ({children}) => (
    <p dir="auto" className="my-5 text-[1.05rem] leading-[1.9] text-ink">
      {children}
    </p>
  ),
  ul: ({children}) => (
    <ul dir="auto" className="my-5 list-disc space-y-2 ps-6 text-[1.05rem] leading-[1.9] text-ink">
      {children}
    </ul>
  ),
  ol: ({children}) => (
    <ol dir="auto" className="my-5 list-decimal space-y-2 ps-6 text-[1.05rem] leading-[1.9] text-ink">
      {children}
    </ol>
  ),
  li: ({children}) => (
    <li dir="auto" className="leading-[1.9]">
      {children}
    </li>
  ),
  blockquote: ({children}) => (
    <blockquote
      dir="auto"
      className="my-6 border-s-4 border-accent/60 bg-surface/70 py-2 ps-4 pe-3 text-ink-soft italic [&>p]:my-2"
    >
      {children}
    </blockquote>
  ),
  pre: ({children}) => (
    <pre
      dir="ltr"
      className="my-6 overflow-x-auto rounded-2xl border border-line bg-surface p-4 text-left font-mono text-sm leading-relaxed text-ink [&>code]:bg-transparent [&>code]:p-0 [&>code]:text-inherit"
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
          : 'rounded-md bg-line/60 px-1.5 py-0.5 font-mono text-[0.9em] text-ink'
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
      className="font-medium text-accent underline decoration-accent/40 underline-offset-4 transition hover:decoration-accent"
    >
      {children}
    </a>
  ),
  hr: () => <hr className="my-8 border-line" />,
  table: ({children}) => (
    <div className="my-6 overflow-x-auto rounded-2xl border border-line bg-surface">
      <table className="w-full border-collapse text-sm">{children}</table>
    </div>
  ),
  thead: ({children}) => <thead className="border-b border-line bg-paper/70">{children}</thead>,
  tr: ({children}) => <tr className="border-b border-line/60 last:border-b-0">{children}</tr>,
  th: ({children}) => (
    <th dir="auto" className="px-4 py-2.5 text-start font-bold text-ink">
      {children}
    </th>
  ),
  td: ({children}) => (
    <td dir="auto" className="px-4 py-2.5 leading-relaxed text-ink">
      {children}
    </td>
  ),
  img: ({src, alt}) => (
    <img
      src={src}
      alt={alt ?? ''}
      loading="lazy"
      className="my-6 max-w-full rounded-2xl border border-line"
    />
  )
};

export type MarkdownContentProps = {
  content: string;
};

/** Renders sanitized Markdown (no raw HTML) with per-block bidi and comfortable reading typography. */
export const MarkdownContent = ({content}: MarkdownContentProps) => (
  <div className="break-words">
    <Markdown remarkPlugins={[remarkGfm]} components={markdownComponents}>
      {content}
    </Markdown>
  </div>
);
