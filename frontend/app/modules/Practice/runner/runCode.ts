import type {CodeRunResult} from '@API/Proxy/types';

import {
  JS_TIMEOUT_MS,
  PYTHON_TIMEOUT_MS,
  type RunCodeOptions,
  type WorkerMessage,
  type WorkerRequest
} from './types';

const TIMEOUT_ERROR_FA = 'زمان اجرا تمام شد';

/**
 * Executes learner code and tests inside a fresh, sandboxed Web Worker.
 * Never evaluates learner code on the main thread; enforces a hard timeout
 * and always terminates the worker when finished or cancelled.
 */
export function runCode({
  code,
  language,
  tests,
  onPhaseChange,
  signal
}: RunCodeOptions): Promise<CodeRunResult> {
  const startedAt = performance.now();
  const timeoutMs = language === 'python' ? PYTHON_TIMEOUT_MS : JS_TIMEOUT_MS;

  return new Promise<CodeRunResult>((resolve) => {
    let settled = false;

    const worker =
      language === 'python'
        ? new Worker(new URL('./pythonWorker.ts', import.meta.url), {type: 'module'})
        : new Worker(new URL('./jsWorker.ts', import.meta.url), {type: 'module'});

    let timerId: ReturnType<typeof setTimeout> | null = null;

    const finish = (result: CodeRunResult) => {
      if (settled) return;
      settled = true;
      if (timerId !== null) clearTimeout(timerId);
      signal?.removeEventListener('abort', handleAbort);
      worker.terminate();
      onPhaseChange?.('idle');
      resolve(result);
    };

    const handleAbort = () => {
      finish({
        total: tests.length,
        passed: 0,
        results: [],
        error: 'اجرا متوقف شد.',
        durationMs: Math.max(0, Math.round(performance.now() - startedAt))
      });
    };

    if (signal?.aborted) {
      handleAbort();
      return;
    }
    signal?.addEventListener('abort', handleAbort, {once: true});

    timerId = setTimeout(() => {
      finish({
        total: tests.length,
        passed: 0,
        results: [],
        error: TIMEOUT_ERROR_FA,
        durationMs: timeoutMs
      });
    }, timeoutMs);

    worker.onmessage = (event: MessageEvent<WorkerMessage>) => {
      const msg = event.data;
      if (msg.type === 'status') {
        onPhaseChange?.(msg.phase);
        return;
      }
      if (msg.type === 'result') {
        finish(msg.result);
      }
    };

    worker.onerror = (event) => {
      finish({
        total: tests.length,
        passed: 0,
        results: [],
        error: event.message || 'اجرای کد با خطای غیرمنتظره متوقف شد.',
        durationMs: Math.max(0, Math.round(performance.now() - startedAt))
      });
    };

    worker.onmessageerror = () => {
      finish({
        total: tests.length,
        passed: 0,
        results: [],
        error: 'خواندن نتیجه‌ی اجرا انجام نشد.',
        durationMs: Math.max(0, Math.round(performance.now() - startedAt))
      });
    };

    onPhaseChange?.(language === 'python' ? 'preparing_python' : 'running');

    const payload: WorkerRequest = {code, language, tests};
    worker.postMessage(payload);
  });
}
