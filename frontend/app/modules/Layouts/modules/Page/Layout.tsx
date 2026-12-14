import {useQueryClient} from '@tanstack/react-query';
import {createFileRoute, Outlet, useNavigate} from '@tanstack/react-router';

import {useLogout} from '@API/Proxy/endpoints/auth/auth';

import {AppBar} from '@components/widget/AppBar';
import {Sidebar} from '@components/widget/Sidebar';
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
    <div className="min-h-dvh lg:grid lg:grid-cols-[16rem_minmax(0,1fr)]">
      {/* Desktop: fixed side navigation. Mobile/tablet: compact top bar. */}
      <Sidebar
        userName={user.name}
        onLogout={() => logout.mutate()}
        isLoggingOut={logout.isPending}
        className="sticky top-0 hidden lg:flex"
      />
      <div className="min-w-0">
        <AppBar
          userName={user.name}
          onLogout={() => logout.mutate()}
          isLoggingOut={logout.isPending}
          className="lg:hidden"
        />
        <main className="mx-auto w-full max-w-7xl px-4 py-8 sm:px-6 sm:py-10 lg:px-10 lg:py-12">
          <Outlet />
        </main>
      </div>
    </div>
  );
}
