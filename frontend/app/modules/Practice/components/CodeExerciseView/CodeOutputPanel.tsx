import {AlertCircle, CheckCircle2, Clock, Loader2, Terminal, XCircle} from 'lucide-react';
import {cn} from 'tailwind-variants';

import type {CodeRunResult} from '@API/Proxy/types';
import {CODE_EXERCISE_COPY} from '@Practice/constants';
import type {RunnerPhase} from '@Practice/runner';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {toFaNumber} from '@utils/number';

export type CodeOutputPanelProps = {
  phase: RunnerPhase;
  runResult: CodeRunResult | null;
};

/** Output panel below the editor showing test pass/fail chips, errors, and captured stdout. */
export const CodeOutputPanel = ({phase, runResult}: CodeOutputPanelProps) => {
  const isBusy = phase !== 'idle';
  const allPassed = Boolean(
    runResult && !runResult.error && runResult.total > 0 && runResult.passed === runResult.total
  );

  return (
    <section
      aria-label={CODE_EXERCISE_COPY.outputTitle}
      className="flex flex-col gap-3.5 rounded-2xl border border-line bg-surface p-4 sm:p-5"
    >
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <Terminal className="size-4 text-ink-soft" />
          <h3 className="text-xs font-bold text-ink">{CODE_EXERCISE_COPY.outputTitle}</h3>
        </div>

        {isBusy && (
          <span
            aria-live="polite"
            className="inline-flex items-center gap-1.5 text-xs font-semibold text-accent"
          >
            <Loader2 className="size-3.5 animate-spin" />
            {phase === 'preparing_python'
              ? CODE_EXERCISE_COPY.preparingPython
              : CODE_EXERCISE_COPY.runningAction}
          </span>
        )}

        {!isBusy && runResult && (
          <div className="flex flex-wrap items-center gap-2">
            {runResult.total > 0 && !runResult.error && (
              <Badge variant={allPassed ? 'success' : 'danger'}>
                {allPassed ? (
                  <>
                    <CheckCircle2 className="size-3.5" />
                    {CODE_EXERCISE_COPY.allTestsPassed}
                  </>
                ) : (
                  <>
                    <XCircle className="size-3.5" />
                    {toFaNumber(runResult.passed)} {CODE_EXERCISE_COPY.passedOf} {toFaNumber(runResult.total)}{' '}
                    {CODE_EXERCISE_COPY.passedSuffix}
                  </>
                )}
              </Badge>
            )}
            <span className="inline-flex items-center gap-1 text-xs text-ink-soft">
              <Clock className="size-3" />
              {toFaNumber(runResult.durationMs)} {CODE_EXERCISE_COPY.durationMsSuffix}
            </span>
          </div>
        )}
      </div>

      {!isBusy && !runResult && (
        <p className="text-xs leading-relaxed text-ink-soft">{CODE_EXERCISE_COPY.outputEmpty}</p>
      )}

      {!isBusy && runResult?.error && (
        <div
          role="alert"
          className="flex items-start gap-2 rounded-xl border border-danger/25 bg-danger-soft/60 px-3.5 py-2.5 text-xs text-danger"
        >
          <AlertCircle className="mt-0.5 size-4 shrink-0" />
          <div className="min-w-0 flex-1 leading-relaxed">
            <span className="font-bold">{CODE_EXERCISE_COPY.errorLabel}: </span>
            <BidiText>{runResult.error}</BidiText>
          </div>
        </div>
      )}

      {!isBusy && runResult && runResult.results.length > 0 && (
        <div className="flex flex-col gap-2">
          <div className="flex flex-wrap gap-1.5">
            {runResult.results.map((item, idx) => (
              <span
                key={`${item.name}-${idx}`}
                className={cn(
                  'inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-semibold',
                  item.passed
                    ? 'border-emerald-500/25 bg-success-soft/70 text-success'
                    : 'border-danger/25 bg-danger-soft/70 text-danger'
                )}
              >
                {item.passed ? (
                  <CheckCircle2 className="size-3.5 shrink-0" />
                ) : (
                  <XCircle className="size-3.5 shrink-0" />
                )}
                <BidiText>{item.name}</BidiText>
              </span>
            ))}
          </div>

          {runResult.results.some((item) => !item.passed && item.message) && (
            <ul className="flex flex-col gap-1.5 pt-1">
              {runResult.results
                .filter((item) => !item.passed && item.message)
                .map((item, idx) => (
                  <li
                    key={`msg-${item.name}-${idx}`}
                    className="rounded-xl border border-danger/20 bg-danger-soft/35 px-3 py-2 text-xs leading-relaxed text-ink"
                  >
                    <span className="font-bold text-danger">
                      <BidiText>{item.name}</BidiText>:
                    </span>{' '}
                    <span className="text-ink-soft">
                      <BidiText>{item.message ?? ''}</BidiText>
                    </span>
                  </li>
                ))}
            </ul>
          )}
        </div>
      )}

      {!isBusy && runResult?.stdout && (
        <div className="flex flex-col gap-1.5">
          <span className="text-xs font-semibold text-ink-soft">{CODE_EXERCISE_COPY.stdoutLabel}</span>
          <pre
            dir="ltr"
            className="max-h-48 overflow-auto rounded-xl border border-line bg-paper px-3.5 py-2.5 font-mono text-xs leading-relaxed text-ink"
          >
            {runResult.stdout}
          </pre>
        </div>
      )}
    </section>
  );
};
