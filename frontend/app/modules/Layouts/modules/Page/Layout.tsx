import {useQueryClient} from '@tanstack/react-query';
import {createFileRoute, Outlet, useNavigate} from '@tanstack/react-router';

import {useLogout} from '@API/Proxy/endpoints/auth/auth';

import {AppBar} from '@components/widget/AppBar';
import {useCurrentUser} from '@libs/Authentication';

export const Route = createFileRoute('/_protected/_page')({
  component: PageLayout
});

function PageLayout() {
  const user = useCurrentUser();
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const logout = useLogout({
    mutation: {
      onSuccess: async () => {
        // Drop every cached query (including the session) so the auth layout sees a signed-out user.
        queryClient.removeQueries();
        await navigate({to: '/login'});
      }
    }
  });

  return (
    <div className="min-h-dvh">
      <AppBar userName={user.name} onLogout={() => logout.mutate()} isLoggingOut={logout.isPending} />
      <main className="mx-auto max-w-5xl px-4 py-8 sm:py-10">
        <Outlet />
      </main>
    </div>
  );
}
