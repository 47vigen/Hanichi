import {QueryClientProvider} from '@tanstack/react-query';
import {RouterProvider} from '@tanstack/react-router';
import {Provider as JotaiProvider} from 'jotai';
import {I18nProvider} from 'react-aria-components';

import {MobileInstallBanner, Toaster, UpdateManager} from '@libs/Pwa';

import {queryClient} from './queryClient';
import {router} from './router';

export const Providers = () => (
  // fa-IR makes react-aria lay out sliders, switches and popovers right-to-left.
  <I18nProvider locale="fa-IR">
    <JotaiProvider>
      <QueryClientProvider client={queryClient}>
        <RouterProvider router={router} />
        <Toaster />
        <UpdateManager />
        <MobileInstallBanner />
      </QueryClientProvider>
    </JotaiProvider>
  </I18nProvider>
);
