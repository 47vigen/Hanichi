import type {ShareReadiness} from '@API/Proxy/types';

export const SHARE_READINESS_POLL_INTERVAL_MS = 4000;

export const hasGeneratingContent = (readiness?: ShareReadiness | null): boolean => {
  if (!readiness) return false;
  return (
    readiness.lessons.generating > 0 ||
    readiness.exercises.generating > 0 ||
    readiness.missing.some((item) => item.state === 'generating')
  );
};

export const hasFailedContent = (readiness?: ShareReadiness | null): boolean => {
  if (!readiness) return false;
  return (
    readiness.lessons.failed > 0 ||
    readiness.exercises.failed > 0 ||
    readiness.missing.some((item) => item.state === 'failed')
  );
};

export const getShareReadinessCounts = (readiness: ShareReadiness): {ready: number; total: number} => ({
  ready: readiness.lessons.ready + readiness.exercises.ready,
  total: readiness.lessons.total + readiness.exercises.total
});
