import {useEffect, useState} from 'react';

type BeforeInstallPromptEvent = Event & {
  prompt: () => Promise<void>;
  userChoice: Promise<{outcome: 'accepted' | 'dismissed'}>;
};

const isStandalone = () =>
  window.matchMedia('(display-mode: standalone)').matches ||
  (navigator as Navigator & {standalone?: boolean}).standalone === true;

const isIos = () => /iphone|ipad|ipod/i.test(navigator.userAgent);

let deferred: BeforeInstallPromptEvent | null = null;
const listeners = new Set<() => void>();
if (typeof window !== 'undefined') {
  window.addEventListener('beforeinstallprompt', (event) => {
    event.preventDefault();
    deferred = event as BeforeInstallPromptEvent;
    listeners.forEach((listener) => listener());
  });
  window.addEventListener('appinstalled', () => {
    deferred = null;
    listeners.forEach((listener) => listener());
  });
}

/** Chrome/Edge/Android install prompt; on iOS only instructions are possible. */
export function useInstallPrompt() {
  const [, rerender] = useState(0);
  useEffect(() => {
    const listener = () => rerender((n) => n + 1);
    listeners.add(listener);
    return () => {
      listeners.delete(listener);
    };
  }, []);

  const installed = isStandalone();
  return {
    installed,
    canPrompt: !installed && deferred !== null,
    iosHint: !installed && deferred === null && isIos(),
    install: async () => {
      if (!deferred) return false;
      await deferred.prompt();
      const {outcome} = await deferred.userChoice;
      deferred = null;
      listeners.forEach((listener) => listener());
      return outcome === 'accepted';
    }
  };
}
