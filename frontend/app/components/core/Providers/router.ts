import {createRouter} from '@tanstack/react-router';

import {NotFound} from '@Error/NotFound';

import {routeTree} from '../../../routeTree.gen';
import {queryClient} from './queryClient';

export const router = createRouter({
  routeTree,
  context: {queryClient},
  defaultPreload: 'intent',
  defaultPreloadStaleTime: 0,
  defaultNotFoundComponent: NotFound,
  scrollRestoration: true
});

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router;
  }
}
