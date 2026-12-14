import {Link, type LinkProps} from '@tanstack/react-router';
import {ArrowRight} from 'lucide-react';
import {Button as AriaButton} from 'react-aria-components';
import {cn} from 'tailwind-variants';

export type HeaderBackLinkProps =
  | {
      to: NonNullable<LinkProps['to']>;
      params?: LinkProps['params'];
      search?: LinkProps['search'];
      label: string;
      onPress?: never;
      className?: string;
    }
  | {
      onPress: () => void;
      label: string;
      to?: never;
      params?: never;
      search?: never;
      className?: string;
    };

const backLinkClasses =
  'inline-flex h-8 max-w-40 shrink-0 cursor-pointer items-center gap-1.5 rounded-full px-2 text-xs font-semibold text-ink-soft transition outline-none hover:bg-ink/5 hover:text-ink focus-visible:ring-4 focus-visible:ring-accent/30 sm:max-w-none sm:text-sm';

/**
 * Shared back link/button rendered in the AppBar start area on every page.
 * Ensures identical icon, sizing, label weight, and focus styling across `_page` and `_focus` layouts.
 */
export const HeaderBackLink = (props: HeaderBackLinkProps) => {
  const {label, className} = props;

  if ('onPress' in props && props.onPress) {
    return (
      <AriaButton type="button" onPress={props.onPress} className={cn(backLinkClasses, className)}>
        <ArrowRight className="size-4 shrink-0" aria-hidden="true" />
        <span className="truncate">{label}</span>
      </AriaButton>
    );
  }

  return (
    <Link
      to={props.to}
      params={props.params as never}
      search={props.search as never}
      className={cn(backLinkClasses, className)}
    >
      <ArrowRight className="size-4 shrink-0" aria-hidden="true" />
      <span className="truncate">{label}</span>
    </Link>
  );
};
