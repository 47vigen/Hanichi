import {transform} from 'sucrase';

import type {CodeRunResult, CodeTestResult} from '@API/Proxy/types';

import {
  MAX_ERROR_CHARS,
  MAX_STDOUT_CHARS,
  MAX_TEST_MESSAGE_CHARS,
  MAX_TEST_RESULTS,
  type WorkerMessage,
  type WorkerRequest
} from './types';

const NETWORK_BLOCKED_ERROR = 'دسترسی به شبکه در محیط تمرین مجاز نیست.';

function blockNetwork(): void {
  const blocked = () => {
    throw new Error(NETWORK_BLOCKED_ERROR);
  };
  const g = globalThis as Record<string, unknown>;
  g.fetch = blocked;
  g.XMLHttpRequest = function BlockedXMLHttpRequest() {
    throw new Error(NETWORK_BLOCKED_ERROR);
  };
  g.WebSocket = function BlockedWebSocket() {
    throw new Error(NETWORK_BLOCKED_ERROR);
  };
  g.importScripts = blocked;
  // Also close the other ways out: nested workers get a fresh global with a working fetch,
  // and EventSource/WebTransport/BroadcastChannel could reach the API or other tabs.
  for (const name of ['Worker', 'SharedWorker', 'EventSource', 'WebTransport', 'BroadcastChannel']) {
    g[name] = function Blocked() {
      throw new Error(NETWORK_BLOCKED_ERROR);
    };
  }
}

blockNetwork();

function clip(text: string, max: number): string {
  return text.length > max ? `${text.slice(0, max - 1)}…` : text;
}

function formatValue(value: unknown, seen = new WeakSet<object>()): string {
  if (value === null) return 'null';
  if (value === undefined) return 'undefined';
  if (typeof value === 'string') return value;
  if (typeof value === 'number' || typeof value === 'boolean' || typeof value === 'bigint') {
    return String(value);
  }
  if (typeof value === 'symbol') return value.toString();
  if (typeof value === 'function') return `[Function${value.name ? `: ${value.name}` : ''}]`;
  if (value instanceof Error) return value.message ? `${value.name}: ${value.message}` : value.name;
  if (typeof value === 'object') {
    if (seen.has(value)) return '[Circular]';
    seen.add(value);
    try {
      return JSON.stringify(value);
    } catch {
      return Object.prototype.toString.call(value);
    }
  }
  return String(value);
}

function formatError(err: unknown): string {
  if (err instanceof Error) {
    return err.message ? `${err.name}: ${err.message}` : err.name;
  }
  return formatValue(err);
}

function deepEqual(a: unknown, b: unknown, seen = new WeakMap<object, object>()): boolean {
  if (Object.is(a, b)) return true;
  if (typeof a !== 'object' || typeof b !== 'object' || a === null || b === null) {
    return false;
  }

  if (a instanceof Date && b instanceof Date) {
    return Object.is(a.getTime(), b.getTime());
  }
  if (a instanceof RegExp && b instanceof RegExp) {
    return a.source === b.source && a.flags === b.flags;
  }

  if (seen.get(a) === b) return true;
  seen.set(a, b);

  if (Array.isArray(a) || Array.isArray(b)) {
    if (!Array.isArray(a) || !Array.isArray(b) || a.length !== b.length) return false;
    for (let i = 0; i < a.length; i += 1) {
      if (!deepEqual(a[i], b[i], seen)) return false;
    }
    return true;
  }

  if (a instanceof Map && b instanceof Map) {
    if (a.size !== b.size) return false;
    for (const [k, v] of a.entries()) {
      if (!b.has(k) || !deepEqual(v, b.get(k), seen)) return false;
    }
    return true;
  }

  if (a instanceof Set && b instanceof Set) {
    if (a.size !== b.size) return false;
    for (const v of a.values()) {
      if (!b.has(v)) return false;
    }
    return true;
  }

  if (Object.getPrototypeOf(a) !== Object.getPrototypeOf(b)) return false;

  const keysA = Object.keys(a as Record<string, unknown>);
  const keysB = Object.keys(b as Record<string, unknown>);
  if (keysA.length !== keysB.length) return false;

  for (const key of keysA) {
    if (!Object.prototype.hasOwnProperty.call(b, key)) return false;
    if (!deepEqual((a as Record<string, unknown>)[key], (b as Record<string, unknown>)[key], seen)) {
      return false;
    }
  }
  return true;
}

function assert(cond: unknown, message?: string): void {
  if (!cond) {
    throw new Error(message || 'شرط تست برقرار نبود');
  }
}

function assertEqual(actual: unknown, expected: unknown, message?: string): void {
  if (!deepEqual(actual, expected)) {
    const detail = `انتظار ${formatValue(expected)} بود، ولی ${formatValue(actual)} برگشت`;
    throw new Error(message ? `${message} (${detail})` : detail);
  }
}

function transpileIfNeeded(source: string, isTypeScript: boolean): string {
  if (!isTypeScript) return source;
  return transform(source, {transforms: ['typescript']}).code;
}

const AsyncFunction = Object.getPrototypeOf(async function () {}).constructor as new (
  ...args: string[]
) => (...fnArgs: unknown[]) => Promise<CodeTestResult[]>;

self.onmessage = async (event: MessageEvent<WorkerRequest>) => {
  const {code, language, tests} = event.data;
  const startedAt = performance.now();
  const isTypeScript = language === 'typescript';
  const boundedTests = tests.slice(0, MAX_TEST_RESULTS);

  let stdout = '';
  const appendStdout = (prefix: string, args: unknown[]) => {
    if (stdout.length >= MAX_STDOUT_CHARS) return;
    const line = `${prefix}${args.map((arg) => formatValue(arg)).join(' ')}\n`;
    stdout = clip(stdout + line, MAX_STDOUT_CHARS);
  };

  const capturedConsole = {
    log: (...args: unknown[]) => appendStdout('', args),
    info: (...args: unknown[]) => appendStdout('', args),
    warn: (...args: unknown[]) => appendStdout('[warn] ', args),
    error: (...args: unknown[]) => appendStdout('[error] ', args)
  };

  const postResult = (result: CodeRunResult) => {
    const msg: WorkerMessage = {type: 'result', result};
    self.postMessage(msg);
  };

  self.postMessage({type: 'status', phase: 'running'} satisfies WorkerMessage);

  try {
    const transpiledCode = transpileIfNeeded(code, isTypeScript);
    const transpiledTests = boundedTests.map((t) => transpileIfNeeded(t.code, isTypeScript));

    const testBlocks = transpiledTests
      .map(
        (testCode, index) => `
try {
  {
${testCode}
  }
  __results.push({ name: __testNames[${index}], passed: true });
} catch (__testErr) {
  __results.push({ name: __testNames[${index}], passed: false, message: __clip(__formatError(__testErr), ${MAX_TEST_MESSAGE_CHARS}) });
}`
      )
      .join('\n');

    const body = `"use strict";
const __results = [];
${transpiledCode}
;
${testBlocks}
return __results;
`;

    const runner = new AsyncFunction(
      'assert',
      'assertEqual',
      'console',
      '__testNames',
      '__formatError',
      '__clip',
      body
    );

    const results = await runner(
      assert,
      assertEqual,
      capturedConsole,
      boundedTests.map((t) => t.name),
      formatError,
      clip
    );

    const passed = results.filter((r) => r.passed).length;
    postResult({
      total: boundedTests.length,
      passed,
      results,
      stdout: stdout || undefined,
      durationMs: Math.max(0, Math.round(performance.now() - startedAt))
    });
  } catch (err) {
    postResult({
      total: boundedTests.length,
      passed: 0,
      results: [],
      stdout: stdout || undefined,
      error: clip(formatError(err), MAX_ERROR_CHARS),
      durationMs: Math.max(0, Math.round(performance.now() - startedAt))
    });
  }
};
