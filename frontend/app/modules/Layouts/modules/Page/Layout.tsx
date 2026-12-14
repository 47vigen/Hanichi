import {createFileRoute, Outlet, useRouterState} from '@tanstack/react-router';
import {useAtomValue} from 'jotai';
import {cn} from 'tailwind-variants';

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
  /* Messenger pages fill the viewport edge to edge and scroll only inside their panes. */
  const isChat = /^\/chat(\/|$)/.test(pathname);
  const isChatThread = /^\/chat\/[^/]+/.test(pathname);

  return (
    <div className="min-h-dvh lg:grid lg:grid-cols-[16rem_minmax(0,1fr)]">
      {/* Desktop: fixed side navigation. */}
      <Sidebar className="sticky top-0 hidden lg:flex" />
      <div className="min-w-0">
        <PageAppBar />
        <main
          className={cn(
            isChat
              ? // AppBar is h-14 + 1px border; on mobile the list page also leaves room for the fixed tab bar.
                'w-full overflow-hidden lg:h-[calc(100dvh-3.5rem-1px)] lg:p-5 xl:p-6'
              : 'mx-auto w-full max-w-7xl px-4 pt-8 pb-28 sm:px-6 sm:pt-10 lg:px-10 lg:py-12',
            isChat &&
              (isChatThread
                ? 'h-[calc(100dvh-3.5rem-1px)]'
                : 'h-[calc(100dvh-3.5rem-1px-4.5rem-env(safe-area-inset-bottom))]')
          )}
        >
          <div key={pathname} className={cn('motion-page', isChat && 'h-full')}>
            <Outlet />
          </div>
        </main>
        {/* Mobile: bottom tab bar for the main sections. */}
        <MobileTabBar />
      </div>
    </div>
  );
}
