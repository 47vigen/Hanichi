import {QueryClientProvider} from '@tanstack/react-query';
import {RouterProvider} from '@tanstack/react-router';
import {Provider as JotaiProvider} from 'jotai';

import {queryClient} from './queryClient';
import {router} from './router';

export const Providers = () => (
  <JotaiProvider>
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  </JotaiProvider>
);
