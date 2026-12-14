import {useInfiniteQuery, useQueryClient} from '@tanstack/react-query';
import {useRouter} from '@tanstack/react-router';
import {
  Bell,
  CheckCheck,
  CheckCircle2,
  Headphones,
  Loader2,
  MailCheck,
  Megaphone,
  MessageCircle,
  MessageSquare,
  Reply,
  Sparkles,
  UserCheck,
  UserPlus,
  Users,
  UserX
} from 'lucide-react';
import type {ComponentType} from 'react';
import {cn} from 'tailwind-variants';

import {
  getGetUnreadCountsQueryKey,
  type getUnreadCountsResponse,
  listNotifications,
  useMarkNotificationsRead
} from '@API/Proxy/endpoints/notifications/notifications';
import type {Notification, NotificationKind} from '@API/Proxy/types';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {UserAvatar} from '@components/ui/UserAvatar';
import {getInfiniteNotificationsQueryKey, type InfiniteNotificationsData} from '@libs/Realtime';
import {formatRelativeTimeFa} from '@utils/date';
import {toFaNumber} from '@utils/number';

const KIND_ICON_MAP: Record<NotificationKind, {icon: ComponentType<{className?: string}>; tone: string}> = {
  join_request: {icon: UserPlus, tone: 'bg-accent-soft text-accent'},
  join_approved: {icon: UserCheck, tone: 'bg-success-soft text-success'},
  join_rejected: {icon: UserX, tone: 'bg-danger-soft text-danger'},
  group_joined: {icon: Users, tone: 'bg-accent-soft text-accent'},
  invite_accepted: {icon: MailCheck, tone: 'bg-success-soft text-success'},
  step_comment: {icon: MessageSquare, tone: 'bg-accent-soft text-accent'},
  comment_reply: {icon: Reply, tone: 'bg-accent-soft text-accent'},
  question_resolved: {icon: CheckCircle2, tone: 'bg-success-soft text-success'},
  plan_updated: {icon: Sparkles, tone: 'bg-accent-soft text-accent'},
  podcast_ready: {icon: Headphones, tone: 'bg-accent-soft text-accent'},
  direct_message: {icon: MessageCircle, tone: 'bg-accent-soft text-accent'},
  announcement: {icon: Megaphone, tone: 'bg-amber-500/15 text-amber-700'}
};

export type NotificationsPanelProps = {
  onClose?: () => void;
  className?: string;
};

export const NotificationsPanel = ({onClose, className}: NotificationsPanelProps) => {
  const queryClient = useQueryClient();
  const router = useRouter();

  const notificationsQuery = useInfiniteQuery({
    queryKey: getInfiniteNotificationsQueryKey(),
    initialPageParam: undefined as string | undefined,
    queryFn: async ({pageParam, signal}) => {
      const res = await listNotifications({cursor: pageParam, limit: 20}, {signal});
      if (res.status !== 200) {
        throw new Error('دریافت اعلان‌ها انجام نشد.');
      }
      return res.data;
    },
    getNextPageParam: (lastPage) => lastPage.nextCursor ?? undefined
  });

  const markRead = useMarkNotificationsRead({
    mutation: {
      onSuccess: () => {
        void queryClient.invalidateQueries({queryKey: getGetUnreadCountsQueryKey()});
      }
    }
  });

  const items = notificationsQuery.data?.pages.flatMap((page) => page.items) ?? [];
  const hasUnread = items.some((item) => !item.read);

  const handleMarkAllRead = () => {
    if (!hasUnread || markRead.isPending) return;

    queryClient.setQueryData<InfiniteNotificationsData>(getInfiniteNotificationsQueryKey(), (prev) => {
      if (!prev) return prev;
      return {
        ...prev,
        pages: prev.pages.map((page) => ({
          ...page,
          unreadCount: 0,
          items: page.items.map((item) => ({...item, read: true}))
        }))
      };
    });

    queryClient.setQueryData<getUnreadCountsResponse>(getGetUnreadCountsQueryKey(), (prev) => {
      if (!prev || prev.status !== 200) return prev;
      return {...prev, data: {...prev.data, notifications: 0}};
    });

    markRead.mutate({data: {all: true}});
  };

  const handleItemClick = (notification: Notification) => {
    if (!notification.read) {
      queryClient.setQueryData<InfiniteNotificationsData>(getInfiniteNotificationsQueryKey(), (prev) => {
        if (!prev) return prev;
        return {
          ...prev,
          pages: prev.pages.map((page) => ({
            ...page,
            unreadCount: Math.max(0, page.unreadCount - 1),
            items: page.items.map((item) => (item.id === notification.id ? {...item, read: true} : item))
          }))
        };
      });

      queryClient.setQueryData<getUnreadCountsResponse>(getGetUnreadCountsQueryKey(), (prev) => {
        if (!prev || prev.status !== 200) return prev;
        return {
          ...prev,
          data: {...prev.data, notifications: Math.max(0, prev.data.notifications - 1)}
        };
      });

      markRead.mutate({data: {ids: [notification.id]}});
    }

    onClose?.();

    if (notification.link) {
      void router.navigate({href: notification.link});
    }
  };

  return (
    <div className={cn('flex flex-col', className)}>
      <div className="flex items-center justify-between gap-2 border-b border-line px-3.5 py-2.5">
        <div className="flex items-center gap-2">
          <Bell className="size-4 text-ink-soft" aria-hidden="true" />
          <h2 className="text-sm font-black text-ink">اعلان‌ها</h2>
        </div>

        {hasUnread && (
          <button
            type="button"
            disabled={markRead.isPending}
            onClick={handleMarkAllRead}
            className="inline-flex cursor-pointer items-center gap-1 rounded-full px-2.5 py-1 text-xs font-bold text-accent transition outline-none hover:bg-accent-soft focus-visible:ring-2 focus-visible:ring-accent/40 disabled:opacity-50"
          >
            <CheckCheck className="size-3.5" aria-hidden="true" />
            همه را خواندم
          </button>
        )}
      </div>

      <div className="max-h-[24rem] overflow-y-auto p-1.5">
        {notificationsQuery.isPending ? (
          <div className="flex flex-col gap-2 p-2">
            {[1, 2, 3].map((i) => (
              <div key={i} className="h-14 animate-pulse rounded-xl bg-line/40" />
            ))}
          </div>
        ) : notificationsQuery.error ? (
          <div className="flex flex-col items-center gap-2 px-4 py-8 text-center">
            <p className="text-xs font-semibold text-ink-soft">دریافت اعلان‌ها انجام نشد.</p>
            <Button type="button" variant="ghost" size="sm" onPress={() => void notificationsQuery.refetch()}>
              تلاش دوباره
            </Button>
          </div>
        ) : items.length === 0 ? (
          <div className="flex flex-col items-center gap-2 px-4 py-10 text-center">
            <span className="grid size-10 place-items-center rounded-full bg-paper text-ink-soft">
              <Bell className="size-5" aria-hidden="true" />
            </span>
            <p className="text-sm font-semibold text-ink-soft">اعلانی ندارید</p>
          </div>
        ) : (
          <ul className="flex flex-col gap-1">
            {items.map((item) => {
              const kindMeta = KIND_ICON_MAP[item.kind] ?? {
                icon: Bell,
                tone: 'bg-paper text-ink-soft'
              };
              const Icon = kindMeta.icon;

              return (
                <li key={item.id}>
                  <button
                    type="button"
                    onClick={() => handleItemClick(item)}
                    className={cn(
                      'flex w-full cursor-pointer items-start gap-2.5 rounded-xl px-3 py-2.5 text-start transition outline-none focus-visible:ring-2 focus-visible:ring-accent/40',
                      item.read ? 'hover:bg-ink/5' : 'bg-accent-soft/45 hover:bg-accent-soft/70'
                    )}
                  >
                    {item.actor ? (
                      <div className="relative shrink-0">
                        <UserAvatar
                          avatarKey={item.actor.avatarKey}
                          name={item.actor.displayName}
                          size="sm"
                        />
                        <span
                          className={cn(
                            'absolute -end-1 -bottom-1 grid size-4 place-items-center rounded-full ring-2 ring-surface',
                            kindMeta.tone
                          )}
                        >
                          <Icon className="size-2.5" aria-hidden="true" />
                        </span>
                      </div>
                    ) : (
                      <span
                        className={cn('grid size-7 shrink-0 place-items-center rounded-full', kindMeta.tone)}
                      >
                        <Icon className="size-3.5" aria-hidden="true" />
                      </span>
                    )}

                    <div className="min-w-0 flex-1">
                      <div className="flex items-start justify-between gap-2">
                        <p
                          className={cn(
                            'text-xs leading-snug text-ink',
                            item.read ? 'font-semibold' : 'font-black'
                          )}
                        >
                          <BidiText>{item.title}</BidiText>
                        </p>
                        {!item.read && (
                          <span
                            aria-label="خوانده‌نشده"
                            className="mt-1 size-2 shrink-0 rounded-full bg-accent"
                          />
                        )}
                      </div>

                      {item.body && (
                        <p className="mt-0.5 line-clamp-2 text-[11px] leading-relaxed text-ink-soft">
                          <BidiText>{item.body}</BidiText>
                        </p>
                      )}

                      <span className="mt-1 block text-[11px] font-medium text-ink-soft/80">
                        {formatRelativeTimeFa(item.createdAt)}
                      </span>
                    </div>
                  </button>
                </li>
              );
            })}
          </ul>
        )}

        {notificationsQuery.hasNextPage && (
          <div className="mt-1.5 flex justify-center border-t border-line/60 pt-2">
            <button
              type="button"
              disabled={notificationsQuery.isFetchingNextPage}
              onClick={() => void notificationsQuery.fetchNextPage()}
              className="inline-flex h-8 cursor-pointer items-center gap-1.5 rounded-full px-3 text-xs font-bold text-ink-soft transition hover:bg-ink/5 hover:text-ink disabled:opacity-50"
            >
              {notificationsQuery.isFetchingNextPage && (
                <Loader2 className="size-3.5 animate-spin" aria-hidden="true" />
              )}
              نمایش بیشتر
            </button>
          </div>
        )}
      </div>

      {items.length > 0 && <span className="sr-only">{toFaNumber(items.length)} اعلان</span>}
    </div>
  );
};
