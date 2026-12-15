import {useEffect, useState} from 'react';

type BeforeInstallPromptEvent = Event & {
  prompt: () => Promise<void>;
  userChoice: Promise<{outcome: 'accepted' | 'dismissed'}>;
};

export type MobilePlatform = 'ios' | 'android' | 'other';

const isStandalone = () =>
  window.matchMedia('(display-mode: standalone)').matches ||
  (navigator as Navigator & {standalone?: boolean}).standalone === true;

const detectPlatform = (): MobilePlatform => {
  const ua = navigator.userAgent || '';
  const isIosDevice = /iphone|ipad|ipod/i.test(ua) || (/macintosh/i.test(ua) && navigator.maxTouchPoints > 1);
  if (isIosDevice) return 'ios';
  if (/android/i.test(ua)) return 'android';
  return 'other';
};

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

/** Chrome/Edge/Android install prompt; on iOS/Android fallback, OS-specific instructions are shown. */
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
  const platform = detectPlatform();
  const isMobile = platform === 'ios' || platform === 'android';

  return {
    installed,
    platform,
    isMobile,
    canPrompt: !installed && deferred !== null,
    iosHint: !installed && deferred === null && platform === 'ios',
    androidHint: !installed && deferred === null && platform === 'android',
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
