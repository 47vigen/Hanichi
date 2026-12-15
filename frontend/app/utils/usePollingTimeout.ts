import {useCallback, useRef, useState} from 'react';

export const DEFAULT_POLLING_TIMEOUT_MS = 2 * 60 * 1000;

/**
 * Caps TanStack Query `refetchInterval` polling to `maxMs` (default 2 minutes).
 * Once expired, `poll(...)` returns `false` and `isTimedOut` becomes `true` so
 * the UI can display a manual «بررسی وضعیت» button that triggers `checkNow(refetch)`.
 */
export function usePollingGuard(maxMs = DEFAULT_POLLING_TIMEOUT_MS) {
  const [isTimedOut, setIsTimedOut] = useState(false);
  const startedAtRef = useRef<number | null>(null);
  const keyRef = useRef<string | null>(null);

  const poll = useCallback(
    (activeKey: string | boolean | null | undefined, intervalMs: number): number | false => {
      if (!activeKey) {
        startedAtRef.current = null;
        keyRef.current = null;
        setIsTimedOut((prev) => (prev ? false : prev));
        return false;
      }
      const key = String(activeKey);
      const now = Date.now();
      if (keyRef.current !== key || startedAtRef.current === null) {
        keyRef.current = key;
        startedAtRef.current = now;
        setIsTimedOut((prev) => (prev ? false : prev));
        return intervalMs;
      }
      if (now - startedAtRef.current >= maxMs) {
        setIsTimedOut((prev) => (prev ? prev : true));
        return false;
      }
      return intervalMs;
    },
    [maxMs]
  );

  const checkNow = useCallback((refetch?: () => unknown) => {
    startedAtRef.current = Date.now();
    setIsTimedOut(false);
    if (refetch) void refetch();
  }, []);

  return {isTimedOut, poll, checkNow};
}
