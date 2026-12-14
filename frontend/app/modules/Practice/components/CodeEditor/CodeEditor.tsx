import {lazy, Suspense} from 'react';
import {cn} from 'tailwind-variants';

import type {CodeEditorProps} from './CodeEditorInner';

const LazyCodeEditorInner = lazy(() => import('./CodeEditorInner'));

export type {CodeEditorProps};

/**
 * Self-hosted, lazy-loaded CodeMirror 6 editor.
 * Renders LTR inside the RTL app and follows `html[data-theme]` tokens.
 */
export const CodeEditor = (props: CodeEditorProps) => (
  <Suspense
    fallback={
      <div
        dir="ltr"
        style={{minHeight: props.minHeight ?? '320px'}}
        className={cn('w-full animate-pulse rounded-2xl border border-line bg-surface/70', props.className)}
      />
    }
  >
    <LazyCodeEditorInner {...props} />
  </Suspense>
);
