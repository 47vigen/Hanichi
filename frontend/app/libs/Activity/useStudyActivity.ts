import {useEffect, useRef} from 'react';

import {postHeartbeat} from '@API/Proxy/endpoints/progress/progress';
import type {ActivityKind, HeartbeatInput} from '@API/Proxy/types';

import {getUserTimeZone} from '@utils/date';

const IDLE_TIMEOUT_MS = 60_000;
const FLUSH_INTERVAL_SECONDS = 30;
const MAX_HEARTBEAT_SECONDS = 60;
const TICK_MS = 1_000;

/** Module-level guard so nested or simultaneously mounted study views never double-count active time. */
let activeOwner: symbol | null = null;

export type StudyActivityOptions = {
  kind: ActivityKind;
  projectId?: string | null;
  documentId?: string | null;
  taskId?: string | null;
  /** Set to false while the study target is still loading. Defaults to true. */
  enabled?: boolean;
};

/**
 * Tracks active study time on a study page and sends heartbeats every ~30 active seconds.
 * Active = tab visible AND user input (pointer, key, scroll/wheel, touch, or typing) within the last 60 s.
 * Flushes remaining seconds on tab hide, pagehide, and unmount using keepalive. Errors are silently ignored.
 */
export function useStudyActivity({
  kind,
  projectId,
  documentId,
  taskId,
  enabled = true
}: StudyActivityOptions): void {
  const optionsRef = useRef({kind, projectId, documentId, taskId});

  useEffect(() => {
    optionsRef.current = {kind, projectId, documentId, taskId};
  }, [kind, projectId, documentId, taskId]);

  useEffect(() => {
    if (!enabled) return;
    if (activeOwner !== null) return;

    const owner = Symbol('study-activity');
    activeOwner = owner;

    let lastInputAt = Date.now();
    let accumulatedSeconds = 0;

    const markInput = () => {
      lastInputAt = Date.now();
    };

    const isActive = () =>
      document.visibilityState === 'visible' && Date.now() - lastInputAt <= IDLE_TIMEOUT_MS;

    const flush = (keepalive: boolean) => {
      const seconds = Math.min(MAX_HEARTBEAT_SECONDS, Math.round(accumulatedSeconds));
      if (seconds < 1) return;
      accumulatedSeconds = 0;

      const current = optionsRef.current;
      const payload: HeartbeatInput = {
        kind: current.kind,
        seconds,
        ...(current.projectId ? {projectId: current.projectId} : {}),
        ...(current.documentId ? {documentId: current.documentId} : {}),
        ...(current.taskId ? {taskId: current.taskId} : {}),
        tz: getUserTimeZone()
      };

      void postHeartbeat(payload, keepalive ? {keepalive: true} : undefined).catch(() => {
        // Silently ignore heartbeat errors; never interrupt studying.
      });
    };

    const handleVisibilityChange = () => {
      if (document.visibilityState === 'hidden') {
        flush(true);
      } else {
        lastInputAt = Date.now();
      }
    };

    const handlePageHide = () => {
      flush(true);
    };

    const passiveOptions: AddEventListenerOptions = {passive: true};
    const capturePassiveOptions: AddEventListenerOptions = {passive: true, capture: true};

    window.addEventListener('pointerdown', markInput, passiveOptions);
    window.addEventListener('pointermove', markInput, passiveOptions);
    window.addEventListener('keydown', markInput, passiveOptions);
    window.addEventListener('wheel', markInput, passiveOptions);
    window.addEventListener('scroll', markInput, capturePassiveOptions);
    window.addEventListener('touchstart', markInput, passiveOptions);
    window.addEventListener('input', markInput, capturePassiveOptions);
    document.addEventListener('visibilitychange', handleVisibilityChange);
    window.addEventListener('pagehide', handlePageHide);

    const intervalId = window.setInterval(() => {
      if (!isActive()) return;
      accumulatedSeconds += 1;
      if (accumulatedSeconds >= FLUSH_INTERVAL_SECONDS) {
        flush(false);
      }
    }, TICK_MS);

    return () => {
      window.clearInterval(intervalId);
      window.removeEventListener('pointerdown', markInput, passiveOptions);
      window.removeEventListener('pointermove', markInput, passiveOptions);
      window.removeEventListener('keydown', markInput, passiveOptions);
      window.removeEventListener('wheel', markInput, passiveOptions);
      window.removeEventListener('scroll', markInput, capturePassiveOptions);
      window.removeEventListener('touchstart', markInput, passiveOptions);
      window.removeEventListener('input', markInput, capturePassiveOptions);
      document.removeEventListener('visibilitychange', handleVisibilityChange);
      window.removeEventListener('pagehide', handlePageHide);

      flush(true);
      if (activeOwner === owner) {
        activeOwner = null;
      }
    };
  }, [enabled]);
}
