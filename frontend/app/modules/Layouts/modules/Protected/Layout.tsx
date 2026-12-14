import {createFileRoute, Outlet, redirect} from '@tanstack/react-router';

import {AppearanceProvider} from '@libs/Appearance';
import {fetchCurrentUser} from '@libs/Authentication';
import {RealtimeProvider} from '@libs/Realtime';

import {BadgeUnlockWatcher} from '../../../Progress/components/BadgeUnlockModal';

export const Route = createFileRoute('/_protected')({
  beforeLoad: async ({context, location}) => {
    const user = await fetchCurrentUser(context.queryClient);
    if (!user) throw redirect({to: '/login', search: {redirect: location.href}});

    const normalizedPath = location.pathname.replace(/\/+$/, '');
    if (!user.onboardedAt && normalizedPath !== '/onboarding') {
      throw redirect({to: '/onboarding'});
    }

    return {user};
  },
  component: () => (
    <AppearanceProvider>
      <RealtimeProvider>
        <Outlet />
        <BadgeUnlockWatcher />
      </RealtimeProvider>
    </AppearanceProvider>
  )
});
