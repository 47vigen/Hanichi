import {atom, useSetAtom} from 'jotai';
import {type ReactNode, useEffect, useState} from 'react';

import type {HeaderBackLinkProps} from './HeaderBackLink';

export type PageHeaderConfig = {
  /** Back link placed in the AppBar start area. */
  back?: HeaderBackLinkProps;
  /** Page title or `<HeaderBreadcrumb>` displayed in the AppBar. */
  title?: ReactNode;
  /** Optional page-specific actions displayed before shared controls. */
  actions?: ReactNode;
};

type PageHeaderEntry = PageHeaderConfig & {
  owner: symbol;
};

/** Internal jotai atom holding the active `_page` route's header configuration. */
export const pageHeaderAtom = atom<PageHeaderEntry | null>(null);

/**
 * Registers the current `_page` route's header (back link, title/breadcrumb, actions)
 * into the shared Page layout's `AppBar`, and resets cleanly on unmount.
 */
export function usePageHeader(config: PageHeaderConfig): void {
  const setEntry = useSetAtom(pageHeaderAtom);
  const [owner] = useState(() => Symbol('page-header'));

  useEffect(() => {
    setEntry({
      owner,
      back: config.back,
      title: config.title,
      actions: config.actions
    });
  }, [config.actions, config.back, config.title, owner, setEntry]);

  useEffect(
    () => () => {
      setEntry((prev) => (prev?.owner === owner ? null : prev));
    },
    [owner, setEntry]
  );
}
