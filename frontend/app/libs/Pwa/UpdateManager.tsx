import {useEffect} from 'react';
import {toast} from 'sonner';
import {registerSW} from 'virtual:pwa-register';

import {showUpdateToast} from './showUpdateToast';
import {APP_VERSION, fetchRemoteVersion, formatVersionFa} from './version';

const CHECK_INTERVAL_MS = 5 * 60 * 1000;
const SEEN_VERSION_KEY = 'hanichi:app-version';

/** After an update, say once which version the user is now on. */
function announceInstalledVersion() {
  try {
    const seen = localStorage.getItem(SEEN_VERSION_KEY);
    localStorage.setItem(SEEN_VERSION_KEY, APP_VERSION);
    if (seen && seen !== APP_VERSION) {
      toast.success(`هنی‌چی به نسخهٔ ${formatVersionFa(APP_VERSION)} به‌روز شد`, {duration: 5000});
    }
  } catch {
    // Storage unavailable (private mode): skip the announcement.
  }
}

/**
 * Registers the service worker (production only), checks for a new build every few minutes and when the
 * app comes back to the foreground, and asks the user before switching to it.
 */
export const UpdateManager = () => {
  useEffect(() => {
    if (import.meta.env.DEV || !('serviceWorker' in navigator)) return;
    announceInstalledVersion();

    let registration: ServiceWorkerRegistration | undefined;
    let swUrl = '';
    let disposed = false;

    const updateSW = registerSW({
      onRegisteredSW: (url, reg) => {
        swUrl = url;
        registration = reg;
      },
      onNeedRefresh: async () => {
        const remote = await fetchRemoteVersion();
        if (disposed) return;
        showUpdateToast(remote?.version ?? null, async () => {
          if (registration && !registration.waiting) {
            window.location.reload();
            return;
          }
          await updateSW(true);
        });
      },
      onOfflineReady: () => {
        toast('هنی‌چی حالا بدون اینترنت هم باز می‌شود', {duration: 4000});
      }
    });

    const check = async () => {
      if (!registration || registration.installing || !navigator.onLine) return;
      try {
        const response = await fetch(swUrl, {cache: 'no-store', headers: {'cache-control': 'no-cache'}});
        if (response.ok) await registration.update();
      } catch {
        // Offline or server restarting: try again on the next tick.
      }
    };

    const interval = window.setInterval(check, CHECK_INTERVAL_MS);
    const onVisible = () => {
      if (document.visibilityState === 'visible') void check();
    };
    document.addEventListener('visibilitychange', onVisible);
    window.addEventListener('online', check);

    return () => {
      disposed = true;
      window.clearInterval(interval);
      document.removeEventListener('visibilitychange', onVisible);
      window.removeEventListener('online', check);
    };
  }, []);

  return null;
};
