import type {CodeLanguage, CodeRunResult, CodeTest} from '@API/Proxy/types';

export type RunnerPhase = 'idle' | 'preparing_python' | 'running';

export type WorkerRequest = {
  code: string;
  language: CodeLanguage;
  tests: CodeTest[];
};

export type WorkerMessage =
  | {type: 'status'; phase: Exclude<RunnerPhase, 'idle'>}
  | {type: 'result'; result: CodeRunResult};

export type RunCodeOptions = {
  code: string;
  language: CodeLanguage;
  tests: CodeTest[];
  onPhaseChange?: (phase: RunnerPhase) => void;
  signal?: AbortSignal;
};

export const JS_TIMEOUT_MS = 5_000;
export const PYTHON_TIMEOUT_MS = 20_000;
export const MAX_STDOUT_CHARS = 20_000;
export const MAX_ERROR_CHARS = 4_000;
export const MAX_TEST_MESSAGE_CHARS = 2_000;
export const MAX_TEST_RESULTS = 50;
