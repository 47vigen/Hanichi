/// <reference lib="webworker" />

import {CacheableResponsePlugin} from 'workbox-cacheable-response';
import {ExpirationPlugin} from 'workbox-expiration';
import {cleanupOutdatedCaches, createHandlerBoundToURL, precacheAndRoute} from 'workbox-precaching';
import {NavigationRoute, registerRoute} from 'workbox-routing';
import {CacheFirst, StaleWhileRevalidate} from 'workbox-strategies';

declare let self: ServiceWorkerGlobalScope & {
  __WB_MANIFEST: Array<{url: string; revision: string | null}>;
};

cleanupOutdatedCaches();

// App shell only. API responses (private learner data), the realtime socket and /mcp are NEVER
// cached: there is deliberately no route for them.
precacheAndRoute(self.__WB_MANIFEST);

// SPA navigations get the cached shell, so the installed app opens offline.
registerRoute(
  new NavigationRoute(createHandlerBoundToURL('/index.html'), {
    denylist: [
      /^\/api\//,
      /^\/mcp/,
      /^\/pyodide\//,
      /^\/webfont\//,
      /^\/version\.json/,
      /^\/welcome\/?$/,
      /^\/landing\.html$/,
      /^\/robots\.txt$/,
      /^\/sitemap\.xml$/
    ]
  })
);

// Fonts (incl. licensed ones served by nginx, never part of the build).
registerRoute(
  ({request, url}) => request.destination === 'font' && url.origin === self.location.origin,
  new StaleWhileRevalidate({
    cacheName: 'hanichi-fonts',
    plugins: [new ExpirationPlugin({maxEntries: 40, maxAgeSeconds: 60 * 60 * 24 * 30})]
  })
);

// Python runtime for code exercises: large and versioned with the app, fetched on first use.
registerRoute(
  ({url}) => url.origin === self.location.origin && url.pathname.startsWith('/pyodide/'),
  new CacheFirst({
    cacheName: 'hanichi-pyodide',
    plugins: [
      new ExpirationPlugin({maxEntries: 10, maxAgeSeconds: 60 * 60 * 24 * 30, purgeOnQuotaError: true}),
      new CacheableResponsePlugin({statuses: [200]})
    ]
  })
);

// Same-origin static images (avatars, badges); document images stay network-only.
registerRoute(
  ({request, url}) =>
    request.destination === 'image' &&
    url.origin === self.location.origin &&
    !url.pathname.startsWith('/api/'),
  new CacheFirst({
    cacheName: 'hanichi-images',
    plugins: [
      new ExpirationPlugin({maxEntries: 120, maxAgeSeconds: 60 * 60 * 24 * 30, purgeOnQuotaError: true}),
      new CacheableResponsePlugin({statuses: [200]})
    ]
  })
);

self.addEventListener('message', (event: ExtendableMessageEvent) => {
  if ((event.data as {type?: string} | undefined)?.type === 'SKIP_WAITING') void self.skipWaiting();
});

self.addEventListener('activate', (event) => {
  event.waitUntil(self.clients.claim());
});
