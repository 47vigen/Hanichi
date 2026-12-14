import {useQueryClient} from '@tanstack/react-query';
import {createFileRoute, Outlet, redirect, useNavigate} from '@tanstack/react-router';

import {useLogout} from '@API/Proxy/endpoints/auth/auth';

import {AppBar} from '@components/widget/AppBar';
import {fetchCurrentUser, useCurrentUser} from '@libs/Authentication';

export const Route = createFileRoute('/_protected')({
  beforeLoad: async ({context, location}) => {
    const user = await fetchCurrentUser(context.queryClient);
    if (!user) throw redirect({to: '/login', search: {redirect: location.href}});
    return {user};
  },
  component: ProtectedLayout
});

function ProtectedLayout() {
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
      <main className="mx-auto max-w-5xl px-4 py-10">
        <Outlet />
      </main>
    </div>
  );
}
