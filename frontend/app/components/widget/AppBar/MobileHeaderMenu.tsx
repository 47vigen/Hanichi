import {useQueryClient} from '@tanstack/react-query';
import {Link, useNavigate} from '@tanstack/react-router';
import {BarChart3, Bell, Brain, Flame, Layers, LogOut, MessageCircle, Settings, Users, X} from 'lucide-react';
import {useState} from 'react';
import {
  Button as AriaButton,
  Dialog as AriaDialog,
  Label,
  Modal,
  ModalOverlay,
  Radio,
  RadioGroup
} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import {useLogout} from '@API/Proxy/endpoints/auth/auth';
import type {ReaderTheme} from '@API/Proxy/types';
import {formatUnreadBadge, NotificationsPanel, useUnreadCountsLive} from '@Notifications/index';
import {ReaderSettingsControls} from '@Reader/components/ReaderSettingsPopover';
import {THEME_META} from '@Reader/constants';

import {BidiText} from '@components/ui/BidiText';
import {Dialog} from '@components/ui/Dialog';
import {UserAvatar} from '@components/ui/UserAvatar';
import {useAppearance} from '@libs/Appearance';
import {useCurrentUser} from '@libs/Authentication';
import {toFaNumber} from '@utils/number';

import {THEME_ORDER} from './themeOptions';
import {ThemeSwatchPreview} from './ThemeSwitcherPopover';

export type TodayProgressSummary = {
  doneMinutes: number;
  plannedMinutes: number;
  totalDueCards: number;
  streakCurrent?: number;
};

export function TodayProgressRingIcon({
  doneMinutes,
  plannedMinutes,
  className
}: {
  doneMinutes: number;
  plannedMinutes: number;
  className?: string;
}) {
  const ratio = plannedMinutes > 0 ? Math.min(1, doneMinutes / plannedMinutes) : 0;
  const radius = 9;
  const circumference = 2 * Math.PI * radius;
  const strokeDashoffset = circumference * (1 - ratio);
  const isComplete = plannedMinutes > 0 && doneMinutes >= plannedMinutes;

  return (
    <svg className={cn('size-5 shrink-0 -rotate-90', className)} viewBox="0 0 24 24" aria-hidden="true">
      <circle
        cx="12"
        cy="12"
        r={radius}
        fill="none"
        stroke="currentColor"
        strokeWidth="3"
        className="text-line"
      />
      <circle
        cx="12"
        cy="12"
        r={radius}
        fill="none"
        stroke="currentColor"
        strokeWidth="3"
        strokeLinecap="round"
        strokeDasharray={circumference}
        strokeDashoffset={strokeDashoffset}
        className={cn(
          'transition-[stroke-dashoffset] duration-500 ease-out',
          isComplete ? 'text-emerald-600' : 'text-accent'
        )}
      />
    </svg>
  );
}

export type MobileHeaderMenuProps = {
  hideTodayProgress?: boolean;
  summary?: TodayProgressSummary;
};

/**
 * Single consolidated header menu shown below `md` so narrow screens never overflow.
 * Contains: user info, today progress, due flashcards, inline theme swatches, display settings modal trigger, settings, and logout.
 */
export const MobileHeaderMenu = ({hideTodayProgress = false, summary}: MobileHeaderMenuProps) => {
  const user = useCurrentUser();
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const {settings, updateSettings} = useAppearance();
  const [menuOpen, setMenuOpen] = useState(false);
  const [displayDialogOpen, setDisplayDialogOpen] = useState(false);
  const [notificationsDialogOpen, setNotificationsDialogOpen] = useState(false);
  const {notifications: unreadNotifications, chat: unreadChat} = useUnreadCountsLive();

  const logout = useLogout({
    mutation: {
      onSuccess: async () => {
        queryClient.removeQueries();
        await navigate({to: '/login'});
      }
    }
  });

  const totalDueCards = !hideTodayProgress ? (summary?.totalDueCards ?? 0) : 0;
  const streakCurrent = !hideTodayProgress ? (summary?.streakCurrent ?? 0) : 0;
  const showMinutes = !hideTodayProgress && Boolean(summary && summary.plannedMinutes > 0);
  const hasIndicator = totalDueCards > 0 || unreadNotifications > 0 || unreadChat > 0;

  return (
    <>
      <AriaButton
        type="button"
        onPress={() => setMenuOpen(true)}
        aria-label={
          unreadNotifications + unreadChat > 0
            ? `منو (${toFaNumber(unreadNotifications + unreadChat)} مورد خوانده‌نشده)`
            : totalDueCards > 0
              ? `منو (${toFaNumber(totalDueCards)} کارت آماده مرور)`
              : 'منوی حساب و تنظیمات'
        }
        className="relative inline-flex size-9 shrink-0 cursor-pointer items-center justify-center rounded-full border border-line bg-surface text-ink transition outline-none hover:border-ink/40 focus-visible:ring-4 focus-visible:ring-accent/30"
      >
        <UserAvatar avatarKey={user.avatarKey} name={user.name} size="sm" />
        {hasIndicator && (
          <span
            aria-hidden="true"
            className="absolute -end-0.5 -top-0.5 size-2.5 rounded-full bg-accent ring-2 ring-paper"
          />
        )}
      </AriaButton>

      <ModalOverlay
        isOpen={menuOpen}
        onOpenChange={setMenuOpen}
        isDismissable
        className="motion-overlay fixed inset-0 z-50 flex items-end justify-center bg-black/50 p-0 backdrop-blur-[2px] md:hidden"
      >
        <Modal className="motion-sheet flex max-h-[88dvh] w-full flex-col overflow-hidden rounded-t-3xl border-t border-line bg-surface text-ink shadow-2xl outline-none">
          <AriaDialog aria-label="منو" className="flex min-h-0 flex-1 flex-col outline-none">
            {({close}) => (
              <>
                <div className="flex shrink-0 justify-center pt-2.5 pb-1" aria-hidden="true">
                  <span className="h-1 w-10 rounded-full bg-line" />
                </div>

                {/* User header */}
                <div className="flex shrink-0 items-center justify-between gap-3 border-b border-line px-5 pt-2 pb-3.5">
                  <div className="flex min-w-0 flex-1 items-center gap-2.5">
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
                  <AriaButton
                    type="button"
                    onPress={close}
                    aria-label="بستن"
                    className="grid size-9 shrink-0 cursor-pointer place-items-center rounded-full text-ink-soft transition-colors outline-none hover:bg-ink/5 pressed:scale-95 hover:text-ink focus-visible:ring-4 focus-visible:ring-accent/30"
                  >
                    <X className="size-4" />
                  </AriaButton>
                </div>

                <div className="flex min-h-0 flex-1 flex-col gap-1 overflow-y-auto px-3 pt-1.5 pb-[max(1rem,env(safe-area-inset-bottom))]">
                  {/* Progress & Review */}
                  {!hideTodayProgress && (
                    <div className="flex flex-col gap-0.5 border-b border-line py-1">
                      {showMinutes && summary && (
                        <Link
                          to="/"
                          onClick={close}
                          className="flex items-center justify-between gap-2 rounded-xl px-3 py-2 text-xs font-semibold text-ink transition outline-none hover:bg-ink/5 focus-visible:ring-2 focus-visible:ring-accent/40"
                        >
                          <span className="flex items-center gap-2.5">
                            <TodayProgressRingIcon
                              doneMinutes={summary.doneMinutes}
                              plannedMinutes={summary.plannedMinutes}
                            />
                            <span>پیشرفت امروز</span>
                          </span>
                          <span className="text-ink-soft">
                            {toFaNumber(summary.doneMinutes)} از {toFaNumber(summary.plannedMinutes)} دقیقه
                          </span>
                        </Link>
                      )}

                      <Link
                        to="/review"
                        onClick={close}
                        className="flex items-center justify-between gap-2 rounded-xl px-3 py-2 text-xs font-semibold text-ink transition outline-none hover:bg-ink/5 focus-visible:ring-2 focus-visible:ring-accent/40"
                      >
                        <span className="flex items-center gap-2.5">
                          <Layers className="size-4 text-accent" aria-hidden="true" />
                          <span>مرور فلش‌کارت‌ها</span>
                        </span>
                        {totalDueCards > 0 && (
                          <span className="inline-flex h-5 min-w-5 items-center justify-center rounded-full bg-accent-soft px-1.5 text-[11px] font-black text-accent">
                            {toFaNumber(totalDueCards)}
                          </span>
                        )}
                      </Link>

                      <Link
                        to="/progress"
                        onClick={close}
                        className="flex items-center justify-between gap-2 rounded-xl px-3 py-2 text-xs font-semibold text-ink transition outline-none hover:bg-ink/5 focus-visible:ring-2 focus-visible:ring-accent/40"
                      >
                        <span className="flex items-center gap-2.5">
                          <BarChart3 className="size-4 text-ink-soft" aria-hidden="true" />
                          <span>پیشرفت</span>
                        </span>
                        {streakCurrent > 0 && (
                          <span className="inline-flex items-center gap-1 rounded-full bg-accent-soft px-2 py-0.5 text-[11px] font-black text-accent">
                            <Flame className="size-3" aria-hidden="true" />
                            {toFaNumber(streakCurrent)} روز
                          </span>
                        )}
                      </Link>

                      <Link
                        to="/memory"
                        onClick={close}
                        className="flex items-center justify-between gap-2 rounded-xl px-3 py-2 text-xs font-semibold text-ink transition outline-none hover:bg-ink/5 focus-visible:ring-2 focus-visible:ring-accent/40"
                      >
                        <span className="flex items-center gap-2.5">
                          <Brain className="size-4 text-ink-soft" aria-hidden="true" />
                          <span>حافظه‌ی من</span>
                        </span>
                      </Link>

                      <Link
                        to="/groups"
                        onClick={close}
                        className="flex items-center justify-between gap-2 rounded-xl px-3 py-2 text-xs font-semibold text-ink transition outline-none hover:bg-ink/5 focus-visible:ring-2 focus-visible:ring-accent/40"
                      >
                        <span className="flex items-center gap-2.5">
                          <Users className="size-4 text-ink-soft" aria-hidden="true" />
                          <span>گروه‌ها</span>
                        </span>
                      </Link>

                      <Link
                        to="/chat"
                        onClick={close}
                        className="flex items-center justify-between gap-2 rounded-xl px-3 py-2 text-xs font-semibold text-ink transition outline-none hover:bg-ink/5 focus-visible:ring-2 focus-visible:ring-accent/40"
                      >
                        <span className="flex items-center gap-2.5">
                          <MessageCircle className="size-4 text-ink-soft" aria-hidden="true" />
                          <span>پیام‌ها</span>
                        </span>
                        {unreadChat > 0 && (
                          <span className="inline-flex h-5 min-w-5 items-center justify-center rounded-full bg-accent px-1.5 text-[11px] font-black text-on-accent">
                            {formatUnreadBadge(unreadChat)}
                          </span>
                        )}
                      </Link>

                      <button
                        type="button"
                        onClick={() => {
                          close();
                          setNotificationsDialogOpen(true);
                        }}
                        className="flex w-full cursor-pointer items-center justify-between gap-2 rounded-xl px-3 py-2 text-xs font-semibold text-ink transition outline-none hover:bg-ink/5 focus-visible:ring-2 focus-visible:ring-accent/40"
                      >
                        <span className="flex items-center gap-2.5">
                          <Bell className="size-4 text-ink-soft" aria-hidden="true" />
                          <span>اعلان‌ها</span>
                        </span>
                        {unreadNotifications > 0 && (
                          <span className="inline-flex h-5 min-w-5 items-center justify-center rounded-full bg-accent px-1.5 text-[11px] font-black text-on-accent">
                            {formatUnreadBadge(unreadNotifications)}
                          </span>
                        )}
                      </button>
                    </div>
                  )}

                  {/* Inline theme swatches */}
                  <div className="border-b border-line px-3 py-2.5">
                    <RadioGroup
                      aria-label="تم"
                      value={settings.theme}
                      onChange={(val) => updateSettings({theme: val as ReaderTheme})}
                      className="flex flex-col gap-2"
                    >
                      <div className="flex items-center justify-between">
                        <Label className="text-xs font-semibold text-ink-soft">تم</Label>
                        <span className="text-[11px] font-bold text-ink">
                          {THEME_META[settings.theme].label}
                        </span>
                      </div>
                      <div className="flex items-center justify-between gap-1.5">
                        {THEME_ORDER.map((themeKey) => {
                          const meta = THEME_META[themeKey];
                          return (
                            <Radio
                              key={themeKey}
                              value={themeKey}
                              aria-label={meta.label}
                              className="cursor-pointer rounded-full outline-none"
                            >
                              {({isSelected, isFocusVisible}) => (
                                <span
                                  className={cn(
                                    'inline-flex rounded-full transition',
                                    isSelected && 'scale-105',
                                    isFocusVisible && 'ring-4 ring-accent/30'
                                  )}
                                >
                                  <ThemeSwatchPreview theme={themeKey} isSelected={isSelected} size="md" />
                                </span>
                              )}
                            </Radio>
                          );
                        })}
                      </div>
                    </RadioGroup>
                  </div>

                  {/* Display settings & App settings */}
                  <div className="flex flex-col gap-0.5 py-1">
                    <button
                      type="button"
                      onClick={() => {
                        close();
                        setDisplayDialogOpen(true);
                      }}
                      className="flex h-9 cursor-pointer items-center gap-2.5 rounded-xl px-3 text-xs font-semibold text-ink transition outline-none hover:bg-ink/5 focus-visible:ring-2 focus-visible:ring-accent/40"
                    >
                      <span
                        dir="ltr"
                        className="inline-flex w-4 justify-center text-xs font-black text-ink-soft"
                        aria-hidden="true"
                      >
                        Aa
                      </span>
                      تنظیمات نمایش
                    </button>

                    <Link
                      to="/profile"
                      onClick={close}
                      className="flex h-10 items-center gap-2.5 rounded-xl px-3 text-xs font-semibold text-ink transition outline-none hover:bg-ink/5 focus-visible:ring-2 focus-visible:ring-accent/40"
                    >
                      <UserAvatar avatarKey={user.avatarKey} name={user.name} size="xs" />
                      پروفایل من
                    </Link>

                    <Link
                      to="/settings"
                      onClick={close}
                      className="flex h-9 items-center gap-2.5 rounded-xl px-3 text-xs font-semibold text-ink transition outline-none hover:bg-ink/5 focus-visible:ring-2 focus-visible:ring-accent/40"
                    >
                      <Settings className="size-4 text-ink-soft" aria-hidden="true" />
                      تنظیمات
                    </Link>
                  </div>

                  {/* Logout */}
                  <div className="border-t border-line pt-1">
                    <button
                      type="button"
                      disabled={logout.isPending}
                      onClick={() => {
                        close();
                        logout.mutate();
                      }}
                      className="flex h-9 w-full cursor-pointer items-center gap-2.5 rounded-xl px-3 text-xs font-semibold text-danger transition outline-none hover:bg-danger-soft focus-visible:ring-2 focus-visible:ring-accent/40 disabled:opacity-50"
                    >
                      <LogOut className="size-4" aria-hidden="true" />
                      خروج
                    </button>
                  </div>
                </div>
              </>
            )}
          </AriaDialog>
        </Modal>
      </ModalOverlay>

      <Dialog isOpen={displayDialogOpen} onOpenChange={setDisplayDialogOpen} title="تنظیمات نمایش">
        <ReaderSettingsControls settings={settings} onUpdate={updateSettings} />
      </Dialog>

      <Dialog isOpen={notificationsDialogOpen} onOpenChange={setNotificationsDialogOpen} title="اعلان‌ها">
        <NotificationsPanel onClose={() => setNotificationsDialogOpen(false)} />
      </Dialog>
    </>
  );
};
