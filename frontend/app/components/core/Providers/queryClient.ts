import {QueryClient} from '@tanstack/react-query';

import {ApiError} from '@libs/Http';

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      // Client errors (4xx) are answers, not glitches: don't retry them.
      retry: (count, error) => !(error instanceof ApiError && error.status < 500) && count < 2
    }
  }
});
