import {createFileRoute, Outlet, useRouterState} from '@tanstack/react-router';
import {useAtomValue} from 'jotai';

import {AppBar, HeaderBackLink, pageHeaderAtom} from '@components/widget/AppBar';
import {MobileTabBar} from '@components/widget/MobileTabBar';
import {Sidebar} from '@components/widget/Sidebar';

export const Route = createFileRoute('/_protected/_page')({
  component: PageLayout
});

/** Subscribes to `pageHeaderAtom` in isolation so route content does not re-render on header updates. */
function PageAppBar() {
  const pageHeader = useAtomValue(pageHeaderAtom);

  return (
    <AppBar
      hideLogoOnDesktop
      back={pageHeader?.back ? <HeaderBackLink {...pageHeader.back} /> : undefined}
      title={pageHeader?.title}
      actions={pageHeader?.actions}
    />
  );
}

function PageLayout() {
  /* Keyed on the pathname so each route's content eases in; search-param changes don't retrigger. */
  const pathname = useRouterState({select: (state) => state.location.pathname});

  return (
    <div className="min-h-dvh lg:grid lg:grid-cols-[16rem_minmax(0,1fr)]">
      {/* Desktop: fixed side navigation. */}
      <Sidebar className="sticky top-0 hidden lg:flex" />
      <div className="min-w-0">
        <PageAppBar />
        <main className="mx-auto w-full max-w-7xl px-4 pt-8 pb-28 sm:px-6 sm:pt-10 lg:px-10 lg:py-12">
          <div key={pathname} className="motion-page">
            <Outlet />
          </div>
        </main>
        {/* Mobile: bottom tab bar for the main sections. */}
        <MobileTabBar />
      </div>
    </div>
  );
}
