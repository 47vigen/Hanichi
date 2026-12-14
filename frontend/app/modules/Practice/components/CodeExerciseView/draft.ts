const DRAFT_KEY_PREFIX = 'hn:code-exercise-draft:';

export function loadCodeDraft(exerciseId: string): string | null {
  try {
    return window.localStorage.getItem(`${DRAFT_KEY_PREFIX}${exerciseId}`);
  } catch {
    return null;
  }
}

export function saveCodeDraft(exerciseId: string, code: string): void {
  try {
    window.localStorage.setItem(`${DRAFT_KEY_PREFIX}${exerciseId}`, code);
  } catch {
    // Ignore storage quota or private-mode failures.
  }
}

export function clearCodeDraft(exerciseId: string): void {
  try {
    window.localStorage.removeItem(`${DRAFT_KEY_PREFIX}${exerciseId}`);
  } catch {
    // Ignore storage failures.
  }
}
