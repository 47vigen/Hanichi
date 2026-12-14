import {createFileRoute, Outlet, redirect} from '@tanstack/react-router';

import {APP_NAME, APP_TAGLINE} from '@constants/app';
import {fetchCurrentUser} from '@libs/Authentication';

export const Route = createFileRoute('/_auth')({
  beforeLoad: async ({context}) => {
    if (await fetchCurrentUser(context.queryClient)) throw redirect({to: '/'});
  },
  component: AuthLayout
});

function AuthLayout() {
  return (
    <main className="grid min-h-dvh place-items-center px-4 py-10">
      <div className="w-full max-w-md">
        <div className="mb-8 text-center">
          <h1 className="text-4xl font-black tracking-tight">{APP_NAME}</h1>
          <p className="mt-2 text-ink-soft">{APP_TAGLINE}</p>
        </div>
        <Outlet />
      </div>
    </main>
  );
}
