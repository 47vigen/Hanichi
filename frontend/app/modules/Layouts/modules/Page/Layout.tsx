import {createFileRoute, Outlet} from '@tanstack/react-router';

import {AppBar} from '@components/widget/AppBar';
import {Sidebar} from '@components/widget/Sidebar';

export const Route = createFileRoute('/_protected/_page')({
  component: PageLayout
});

function PageLayout() {
  return (
    <div className="min-h-dvh lg:grid lg:grid-cols-[16rem_minmax(0,1fr)]">
      {/* Desktop: fixed side navigation. */}
      <Sidebar className="sticky top-0 hidden lg:flex" />
      <div className="min-w-0">
        <AppBar hideLogoOnDesktop />
        <main className="mx-auto w-full max-w-7xl px-4 py-8 sm:px-6 sm:py-10 lg:px-10 lg:py-12">
          <Outlet />
        </main>
      </div>
    </div>
  );
}
