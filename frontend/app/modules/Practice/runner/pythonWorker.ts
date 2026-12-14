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

type PyodideInterface = {
  globals: {
    set: (key: string, value: unknown) => void;
    delete: (key: string) => void;
  };
  runPythonAsync: (code: string) => Promise<unknown>;
};

type PyodideModule = {
  loadPyodide: (options: {indexURL: string}) => Promise<PyodideInterface>;
};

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

function clip(text: string, max: number): string {
  return text.length > max ? `${text.slice(0, max - 1)}…` : text;
}

const PYTHON_HARNESS = `
import io
import json
import sys
import traceback

def __hn_run(learner_code, tests_json, max_stdout, max_error, max_msg):
    tests = json.loads(tests_json)
    buf = io.StringIO()
    old_stdout, old_stderr = sys.stdout, sys.stderr
    sys.stdout = buf
    sys.stderr = buf
    ns = {}
    results = []
    fatal_error = None
    try:
        exec(compile(learner_code, "<exercise>", "exec"), ns)
    except Exception as exc:
        fatal_error = "".join(traceback.format_exception_only(type(exc), exc)).strip()
    else:
        for test in tests:
            name = test["name"]
            code = test["code"]
            try:
                exec(compile(code, "<test>", "exec"), ns)
                results.append({"name": name, "passed": True})
            except AssertionError as exc:
                msg = str(exc).strip() or "شرط assert برقرار نبود"
                results.append({"name": name, "passed": False, "message": msg[:max_msg]})
            except Exception as exc:
                msg = "".join(traceback.format_exception_only(type(exc), exc)).strip()
                results.append({"name": name, "passed": False, "message": msg[:max_msg]})
    finally:
        sys.stdout = old_stdout
        sys.stderr = old_stderr

    stdout_text = buf.getvalue()
    if len(stdout_text) > max_stdout:
        stdout_text = stdout_text[: max_stdout - 1] + "…"
    if fatal_error and len(fatal_error) > max_error:
        fatal_error = fatal_error[: max_error - 1] + "…"

    return json.dumps({
        "results": results,
        "stdout": stdout_text,
        "error": fatal_error
    })
`;

self.onmessage = async (event: MessageEvent<WorkerRequest>) => {
  const {code, tests} = event.data;
  const startedAt = performance.now();
  const boundedTests = tests.slice(0, MAX_TEST_RESULTS);

  const postResult = (result: CodeRunResult) => {
    self.postMessage({type: 'result', result} satisfies WorkerMessage);
  };

  try {
    self.postMessage({type: 'status', phase: 'preparing_python'} satisfies WorkerMessage);

    const indexURL = new URL('/pyodide/', self.location.origin).href;
    const pyodideModule = (await import(/* @vite-ignore */ `${indexURL}pyodide.mjs`)) as PyodideModule;
    const pyodide = await pyodideModule.loadPyodide({indexURL});

    // Block network access after Pyodide has loaded its local runtime assets.
    blockNetwork();

    self.postMessage({type: 'status', phase: 'running'} satisfies WorkerMessage);

    await pyodide.runPythonAsync(PYTHON_HARNESS);
    pyodide.globals.set('__hn_code', code);
    pyodide.globals.set('__hn_tests_json', JSON.stringify(boundedTests));

    const rawJson = (await pyodide.runPythonAsync(
      `__hn_run(__hn_code, __hn_tests_json, ${MAX_STDOUT_CHARS}, ${MAX_ERROR_CHARS}, ${MAX_TEST_MESSAGE_CHARS})`
    )) as string;

    const parsed = JSON.parse(rawJson) as {
      results: CodeTestResult[];
      stdout: string;
      error: string | null;
    };

    const results = parsed.results ?? [];
    const passed = results.filter((r) => r.passed).length;

    postResult({
      total: boundedTests.length,
      passed,
      results,
      stdout: parsed.stdout || undefined,
      error: parsed.error || undefined,
      durationMs: Math.max(0, Math.round(performance.now() - startedAt))
    });
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err);
    postResult({
      total: boundedTests.length,
      passed: 0,
      results: [],
      error: clip(message || 'اجرای کد پایتون با خطا روبه‌رو شد.', MAX_ERROR_CHARS),
      durationMs: Math.max(0, Math.round(performance.now() - startedAt))
    });
  }
};
