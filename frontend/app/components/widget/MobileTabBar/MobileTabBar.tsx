import {Link, useRouterState} from '@tanstack/react-router';
import {BarChart3, CalendarCheck, Layers, MessageCircle, Users} from 'lucide-react';
import type {ComponentType} from 'react';
import {cn, tv} from 'tailwind-variants';

import {formatUnreadBadge, useUnreadCountsLive} from '@Notifications/index';

type TabItem = {
  to: '/' | '/review' | '/groups' | '/chat' | '/progress';
  label: string;
  icon: ComponentType<{className?: string}>;
  exact?: boolean;
  badge?: 'chat';
};

const TABS: TabItem[] = [
  {to: '/', label: 'امروز', icon: CalendarCheck, exact: true},
  {to: '/review', label: 'مرور', icon: Layers},
  {to: '/groups', label: 'گروه‌ها', icon: Users},
  {to: '/chat', label: 'پیام‌ها', icon: MessageCircle, badge: 'chat'},
  {to: '/progress', label: 'پیشرفت', icon: BarChart3}
];

const tab = tv({
  base: 'group relative flex min-w-0 flex-1 flex-col items-center justify-center gap-1 rounded-2xl py-1.5 text-[11px] font-bold transition-colors outline-none focus-visible:ring-4 focus-visible:ring-accent/30',
  variants: {
    active: {
      true: 'text-ink',
      false: 'text-ink-soft hover:text-ink'
    }
  }
});

/** Routes where the bar would cover a bottom composer (e.g. an open chat thread). */
const HIDDEN_PATTERNS = [/^\/chat\/[^/]+/];

/** Bottom navigation for the main sections on small screens (hidden from `lg` up, where the sidebar shows). */
export const MobileTabBar = ({className}: {className?: string}) => {
  const pathname = useRouterState({select: (state) => state.location.pathname});
  const {chat: unreadChat} = useUnreadCountsLive();

  if (HIDDEN_PATTERNS.some((pattern) => pattern.test(pathname))) return null;

  return (
    <nav
      aria-label="بخش‌های اصلی"
      className={cn(
        'fixed inset-x-0 bottom-0 z-40 border-t border-line bg-surface/90 px-2 pt-1.5 pb-[max(0.375rem,env(safe-area-inset-bottom))] backdrop-blur-md lg:hidden',
        className
      )}
    >
      <ul className="mx-auto flex max-w-lg items-stretch gap-1">
        {TABS.map(({to, label, icon: Icon, exact, badge}) => {
          const isActive = exact ? pathname === to : pathname === to || pathname.startsWith(`${to}/`);
          const badgeText = badge === 'chat' && unreadChat > 0 ? formatUnreadBadge(unreadChat) : null;
          return (
            <li key={to} className="flex flex-1">
              <Link to={to} aria-current={isActive ? 'page' : undefined} className={tab({active: isActive})}>
                <span
                  className={cn(
                    'relative grid h-7 w-12 place-items-center rounded-full transition-transform duration-150 ease-out',
                    'before:absolute before:inset-0 before:rounded-full before:bg-ink/[0.08] before:transition-[opacity,transform] before:duration-200 before:ease-(--ease-out-quint)',
                    isActive ? 'before:scale-100 before:opacity-100' : 'before:scale-50 before:opacity-0',
                    'group-active:scale-95'
                  )}
                >
                  <Icon className="relative size-[1.15rem]" />
                  {badgeText && (
                    <span
                      key={badgeText}
                      className="motion-badge-pop absolute -top-1 -end-0.5 grid h-4 min-w-4 place-items-center rounded-full bg-accent px-1 text-[10px] leading-none text-on-accent ring-2 ring-surface"
                    >
                      {badgeText}
                    </span>
                  )}
                </span>
                <span className="truncate">{label}</span>
              </Link>
            </li>
          );
        })}
      </ul>
    </nav>
  );
};
