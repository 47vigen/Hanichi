import {createFileRoute, Outlet, useRouterState} from '@tanstack/react-router';

export const Route = createFileRoute('/_protected/_focus')({
  component: FocusLayout
});

/** Distraction-free layout without AppBar (used for onboarding and focused study flows). */
function FocusLayout() {
  const pathname = useRouterState({select: (state) => state.location.pathname});

  return (
    <div className="min-h-dvh bg-paper">
      <div key={pathname} className="motion-fade">
        <Outlet />
      </div>
    </div>
  );
}
