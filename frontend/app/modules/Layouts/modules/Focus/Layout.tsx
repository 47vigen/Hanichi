import {createFileRoute, Outlet} from '@tanstack/react-router';

export const Route = createFileRoute('/_protected/_focus')({
  component: FocusLayout
});

/** Distraction-free layout without AppBar (used for onboarding and focused study flows). */
function FocusLayout() {
  return (
    <div className="min-h-dvh bg-paper">
      <Outlet />
    </div>
  );
}
