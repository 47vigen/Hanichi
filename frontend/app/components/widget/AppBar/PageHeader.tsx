import {type PageHeaderConfig, usePageHeader} from './usePageHeader';

/**
 * Declarative component wrapper around `usePageHeader` for registering a page's AppBar contract.
 */
export const PageHeader = ({back, title, actions}: PageHeaderConfig) => {
  usePageHeader({back, title, actions});
  return null;
};
