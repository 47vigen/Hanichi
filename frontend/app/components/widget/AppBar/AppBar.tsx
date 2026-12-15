import {useQueryClient} from '@tanstack/react-query';
import {Link, useNavigate} from '@tanstack/react-router';
import {ChevronDown, Flame, Layers, LifeBuoy, LogOut, MessageCircle, Settings} from 'lucide-react';
import {type ReactNode, useMemo} from 'react';
import {Button as AriaButton, Dialog, DialogTrigger, Popover} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import {useLogout} from '@API/Proxy/endpoints/auth/auth';
import {useGetProgress} from '@API/Proxy/endpoints/progress/progress';
import {useGetToday} from '@API/Proxy/endpoints/today/today';
import {formatUnreadBadge, NotificationsBell, useUnreadCountsLive} from '@Notifications/index';
import {ENTRY_COPY} from '@Practice/constants';
import {ReaderSettingsPopover} from '@Reader/components/ReaderSettingsPopover';

import {BidiText} from '@components/ui/BidiText';
import {Logo} from '@components/ui/Logo';
import {UserAvatar} from '@components/ui/UserAvatar';
import {APP_NAME} from '@constants/app';
import {SUPPORT_TELEGRAM_URL} from '@constants/app';
import {useCurrentUser} from '@libs/Authentication';
import {daysAgoIsoDate, getUserTimeZone} from '@utils/date';
import {toFaNumber} from '@utils/number';

import {MobileHeaderMenu, TodayProgressRingIcon, type TodayProgressSummary} from './MobileHeaderMenu';

function useTodayHeaderSummary(enabled: boolean): TodayProgressSummary | undefined {
  const tz = useMemo(() => getUserTimeZone(), []);
  const todayIso = useMemo(() => daysAgoIsoDate(0), []);
  const todayQuery = useGetToday({tz}, {query: {staleTime: 60_000, enabled}});
  const progressQuery = useGetProgress(
    {tz, from: todayIso, to: todayIso},
    {query: {staleTime: 60_000, enabled}}
  );
  const today = todayQuery.data?.status === 200 ? todayQuery.data.data : undefined;
  const streak = progressQuery.data?.status === 200 ? progressQuery.data.data.streak : undefined;

  return useMemo(() => {
    if (!today && !streak) return undefined;
    const totalDueCards = today
      ? today.practice.reduce((sum, item) => sum + item.dueCards + item.newCards, 0)
      : 0;
    return {
      doneMinutes: today?.doneMinutes ?? 0,
      plannedMinutes: today?.plannedMinutes ?? 0,
      totalDueCards,
      streakCurrent: streak?.current ?? 0
    };
  }, [today, streak]);
}

function CompactTodayProgress({summary}: {summary: TodayProgressSummary}) {
  const showMinutes = summary.plannedMinutes > 0;
  const showStreak = (summary.streakCurrent ?? 0) > 0;
  if (!showMinutes && summary.totalDueCards <= 0 && !showStreak) return null;

  return (
    <div className="flex shrink-0 items-center gap-1.5">
      {showStreak && summary.streakCurrent !== undefined && (
        <Link
          to="/progress"
          title={`${toFaNumber(summary.streakCurrent)} روز پشت سر هم`}
          aria-label={`زنجیره‌ی مطالعه: ${toFaNumber(summary.streakCurrent)} روز پشت سر هم`}
          className="inline-flex h-9 shrink-0 items-center gap-1 rounded-full border border-line bg-surface px-2.5 text-xs font-bold text-ink transition outline-none hover:border-ink/40 focus-visible:ring-4 focus-visible:ring-accent/30"
        >
          <Flame className="size-3.5 text-accent" aria-hidden="true" />
          <span>{toFaNumber(summary.streakCurrent)}</span>
        </Link>
      )}

      {summary.totalDueCards > 0 && (
        <Link
          to="/review"
          title={`${toFaNumber(summary.totalDueCards)} ${ENTRY_COPY.appBarDuePrefix}`}
          aria-label={`${toFaNumber(summary.totalDueCards)} ${ENTRY_COPY.appBarDuePrefix}`}
          className="inline-flex h-9 shrink-0 items-center gap-1.5 rounded-full border border-line bg-surface px-3 text-xs font-bold text-ink transition outline-none hover:border-ink/40 focus-visible:ring-4 focus-visible:ring-accent/30"
        >
          <Layers className="size-3.5 text-accent" aria-hidden="true" />
          <span>{toFaNumber(summary.totalDueCards)}</span>
        </Link>
      )}

      {showMinutes && (
        <Link
          to="/"
          title="پیشرفت امروز"
          aria-label={`پیشرفت امروز: ${toFaNumber(summary.doneMinutes)} از ${toFaNumber(summary.plannedMinutes)} دقیقه`}
          className="inline-flex h-9 shrink-0 items-center gap-2 rounded-full border border-line bg-surface px-3 text-xs font-bold text-ink transition outline-none hover:border-ink/40 focus-visible:ring-4 focus-visible:ring-accent/30"
        >
          <TodayProgressRingIcon doneMinutes={summary.doneMinutes} plannedMinutes={summary.plannedMinutes} />
          <span>
            {toFaNumber(summary.doneMinutes)} از {toFaNumber(summary.plannedMinutes)} دقیقه
          </span>
        </Link>
      )}
    </div>
  );
}

function UserMenu() {
  const user = useCurrentUser();
  const queryClient = useQueryClient();
  const navigate = useNavigate();

  const logout = useLogout({
    mutation: {
      onSuccess: async () => {
        queryClient.removeQueries();
        await navigate({to: '/login'});
      }
    }
  });

  return (
    <DialogTrigger>
      <AriaButton
        type="button"
        aria-label="منوی حساب کاربری"
        className="inline-flex h-9 max-w-44 cursor-pointer items-center gap-2 rounded-full border border-line bg-surface ps-1.5 pe-2.5 text-xs font-bold text-ink transition outline-none hover:border-ink/40 focus-visible:ring-4 focus-visible:ring-accent/30"
      >
        <UserAvatar avatarKey={user.avatarKey} name={user.name} size="xs" />
        <span className="truncate">
          <BidiText>{user.name}</BidiText>
        </span>
        <ChevronDown className="size-3.5 shrink-0 text-ink-soft" />
      </AriaButton>

      <Popover
        placement="bottom end"
        offset={8}
        className="motion-popover z-50 w-56 rounded-2xl border border-line bg-surface p-2 text-ink shadow-xl outline-none"
      >
        <Dialog aria-label="حساب کاربری" className="flex flex-col gap-1 outline-none">
          {({close}) => (
            <>
              <div className="flex items-center gap-2.5 border-b border-line px-3 py-2">
                <UserAvatar avatarKey={user.avatarKey} name={user.name} size="md" />
                <div className="min-w-0 flex-1">
                  <p className="truncate text-sm font-bold text-ink">
                    <BidiText>{user.name}</BidiText>
                  </p>
                  {user.email && (
                    <p dir="ltr" className="truncate text-end text-xs text-ink-soft">
                      {user.email}
                    </p>
                  )}
                </div>
              </div>

              <Link
                to="/profile"
                onClick={close}
                className="flex h-10 items-center gap-2 rounded-xl px-3 text-xs font-semibold text-ink transition outline-none hover:bg-ink/5 focus-visible:ring-2 focus-visible:ring-accent/40"
              >
                <UserAvatar avatarKey={user.avatarKey} name={user.name} size="xs" />
                پروفایل من
              </Link>

              <Link
                to="/settings"
                onClick={close}
                className="flex h-9 items-center gap-2 rounded-xl px-3 text-xs font-semibold text-ink transition outline-none hover:bg-ink/5 focus-visible:ring-2 focus-visible:ring-accent/40"
              >
                <Settings className="size-4 text-ink-soft" />
                تنظیمات
              </Link>

              <a
                href={SUPPORT_TELEGRAM_URL}
                target="_blank"
                rel="noreferrer"
                onClick={close}
                className="flex h-9 items-center gap-2 rounded-xl px-3 text-xs font-semibold text-ink transition outline-none hover:bg-ink/5 focus-visible:ring-2 focus-visible:ring-accent/40"
              >
                <LifeBuoy className="size-4 text-ink-soft" />
                پشتیبانی (تلگرام)
              </a>

              <button
                type="button"
                disabled={logout.isPending}
                onClick={() => {
                  close();
                  logout.mutate();
                }}
                className="flex h-9 cursor-pointer items-center gap-2 rounded-xl px-3 text-xs font-semibold text-danger transition outline-none hover:bg-danger-soft focus-visible:ring-2 focus-visible:ring-accent/40 disabled:opacity-50"
              >
                <LogOut className="size-4" />
                خروج
              </button>
            </>
          )}
        </Dialog>
      </Popover>
    </DialogTrigger>
  );
}

export type AppBarProps = {
  /** Back link/button placed consistently on the start side. */
  back?: ReactNode;
  /** Optional page title, breadcrumb, or status badges in the start-middle area. */
  title?: ReactNode;
  /** Optional extra actions placed before the shared controls on the end side. */
  actions?: ReactNode;
  /** Hide the logo on desktop when the Sidebar already shows it. */
  hideLogoOnDesktop?: boolean;
  /** Hide the compact today-progress indicator (e.g. during initial onboarding). */
  hideTodayProgress?: boolean;
  className?: string;
  containerClassName?: string;
};

/**
 * Shared top app header used identically across every protected page (both `_page` and `_focus` layouts).
 * Start: logo and/or back link + truncated title/breadcrumb.
 * End (desktop): progress, due cards, quick theme switcher, «Aa» appearance popover, and user menu.
 * End (mobile): single consolidated avatar menu.
 */
export const AppBar = ({
  back,
  title,
  actions,
  hideLogoOnDesktop = false,
  hideTodayProgress = false,
  className,
  containerClassName
}: AppBarProps) => {
  const summary = useTodayHeaderSummary(!hideTodayProgress);
  const {chat: unreadChat} = useUnreadCountsLive();

  return (
    <header className={cn('sticky top-0 z-20 border-b border-line bg-paper/90 backdrop-blur', className)}>
      <div
        className={cn(
          'mx-auto flex h-14 w-full items-center justify-between gap-2 px-3 sm:gap-3 sm:px-6 lg:px-8',
          containerClassName
        )}
      >
        {/* Start side: logo / back + truncated title */}
        <div className="flex min-w-0 flex-1 items-center gap-2">
          <Link
            to="/"
            aria-label={APP_NAME}
            className={cn(
              'inline-flex shrink-0 rounded-full p-1 transition outline-none hover:opacity-85 focus-visible:ring-4 focus-visible:ring-accent/30',
              hideLogoOnDesktop && 'lg:hidden'
            )}
          >
            {back ? <Logo variant="mark" size="sm" aria-hidden="true" /> : <Logo variant="full" size="sm" />}
          </Link>

          {back && (
            <>
              <span
                aria-hidden="true"
                className={cn('h-4 w-px shrink-0 bg-line', hideLogoOnDesktop && 'lg:hidden')}
              />
              <div className="flex shrink-0 items-center">{back}</div>
            </>
          )}

          {title && (
            <div className="flex min-w-0 items-center gap-2 overflow-hidden">
              <span
                aria-hidden="true"
                className={cn('h-4 w-px shrink-0 bg-line', !back && hideLogoOnDesktop && 'lg:hidden')}
              />
              <div className="min-w-0 truncate text-xs font-semibold text-ink-soft sm:text-sm">{title}</div>
            </div>
          )}
        </div>

        {/* End side */}
        <div className="flex shrink-0 items-center gap-2">
          {actions}

          {/* Desktop controls */}
          <div className="hidden items-center gap-2 md:flex">
            {!hideTodayProgress && summary && <CompactTodayProgress summary={summary} />}
            <Link
              to="/chat"
              title="پیام‌ها"
              aria-label={unreadChat > 0 ? `پیام‌ها (${toFaNumber(unreadChat)} خوانده‌نشده)` : 'پیام‌ها'}
              className="relative inline-flex size-9 shrink-0 items-center justify-center rounded-full border border-line bg-surface text-ink transition outline-none hover:border-ink/40 focus-visible:ring-4 focus-visible:ring-accent/30"
            >
              <MessageCircle className="size-4" aria-hidden="true" />
              {unreadChat > 0 && (
                <span
                  aria-hidden="true"
                  className="absolute -end-1 -top-1 inline-flex h-4.5 min-w-4.5 items-center justify-center rounded-full bg-accent px-1 text-[10px] font-black text-on-accent ring-2 ring-paper"
                >
                  {formatUnreadBadge(unreadChat)}
                </span>
              )}
            </Link>
            <NotificationsBell />
            <ReaderSettingsPopover placement="bottom end" />
            <UserMenu />
          </div>

          {/* Mobile single menu */}
          <div className="flex items-center md:hidden">
            <MobileHeaderMenu hideTodayProgress={hideTodayProgress} summary={summary} />
          </div>
        </div>
      </div>
    </header>
  );
};
