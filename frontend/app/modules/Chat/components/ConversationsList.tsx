import {Link} from '@tanstack/react-router';
import {MessageCircle, SquarePen, Users} from 'lucide-react';
import {cn} from 'tailwind-variants';

import {useListConversations} from '@API/Proxy/endpoints/chat/chat';
import {formatUnreadBadge} from '@Notifications/index';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {UserAvatar} from '@components/ui/UserAvatar';
import {formatRelativeTimeFa} from '@utils/date';
import {stagger} from '@utils/motion';

import {getChatErrorMessage} from '../utils';

export type ConversationsListProps = {
  activeConversationId?: string;
  onNewChat: () => void;
  className?: string;
};

export const ConversationsList = ({activeConversationId, onNewChat, className}: ConversationsListProps) => {
  const conversationsQuery = useListConversations();
  const conversations = conversationsQuery.data?.status === 200 ? conversationsQuery.data.data : [];

  return (
    <aside className={cn('flex min-h-0 flex-col border-line bg-surface lg:border-e', className)}>
      <div className="flex items-center justify-between gap-2 border-b border-line px-4 py-3.5">
        <h2 className="text-base font-black text-ink">گفتگوها</h2>
        <Button type="button" variant="outline" size="sm" onPress={onNewChat} className="h-8 px-3 text-xs">
          <SquarePen className="size-3.5" aria-hidden="true" />
          گفتگوی جدید
        </Button>
      </div>

      <div className="min-h-0 flex-1 overflow-y-auto p-2">
        {conversationsQuery.isPending ? (
          <div className="flex flex-col gap-2 p-1">
            {[1, 2, 3, 4].map((i) => (
              <div key={i} className="h-16 animate-pulse rounded-2xl bg-line/40" />
            ))}
          </div>
        ) : conversationsQuery.error ? (
          <div className="flex flex-col items-center gap-2 px-4 py-8 text-center">
            <p className="text-xs font-semibold text-ink-soft">
              {getChatErrorMessage(conversationsQuery.error, 'دریافت گفتگوها انجام نشد.')}
            </p>
            <Button type="button" variant="ghost" size="sm" onPress={() => void conversationsQuery.refetch()}>
              تلاش دوباره
            </Button>
          </div>
        ) : conversations.length === 0 ? (
          <div className="flex flex-col items-center gap-3 px-4 py-12 text-center">
            <span className="grid size-12 place-items-center rounded-full bg-paper text-ink-soft">
              <MessageCircle className="size-6" aria-hidden="true" />
            </span>
            <div className="flex flex-col gap-1">
              <p className="text-sm font-bold text-ink">هنوز گفتگویی نداری</p>
              <p className="max-w-[22ch] text-xs leading-relaxed text-ink-soft">
                فقط با هم‌گروهی‌هایت می‌توانی پیام بدهی
              </p>
            </div>
            <Button type="button" variant="primary" size="sm" onPress={onNewChat}>
              <SquarePen className="size-3.5" aria-hidden="true" />
              گفتگوی جدید
            </Button>
          </div>
        ) : (
          <ul className="flex flex-col gap-1">
            {conversations.map((conv, index) => {
              const isActive = conv.id === activeConversationId;
              const isGroup = conv.kind === 'group';
              const lastMsg = conv.lastMessage;

              return (
                <li key={conv.id} className="motion-stagger" style={stagger(index)}>
                  <Link
                    to="/chat/$conversationId"
                    params={{conversationId: conv.id}}
                    aria-current={isActive ? 'page' : undefined}
                    className={cn(
                      'flex items-center gap-3 rounded-2xl px-3 py-2.5 transition outline-none focus-visible:ring-2 focus-visible:ring-accent/40',
                      isActive ? 'bg-ink/[0.08]' : 'hover:bg-ink/[0.04]'
                    )}
                  >
                    {isGroup ? (
                      <span className="grid size-10 shrink-0 place-items-center rounded-full bg-accent-soft text-accent ring-1 ring-inset ring-accent/20">
                        <Users className="size-5" aria-hidden="true" />
                      </span>
                    ) : (
                      <UserAvatar
                        avatarKey={conv.peer?.avatarKey}
                        name={conv.peer?.displayName ?? conv.title}
                        size="md"
                      />
                    )}

                    <div className="min-w-0 flex-1">
                      <div className="flex items-center justify-between gap-2">
                        <p className="truncate text-sm font-bold text-ink">
                          <BidiText>{conv.title}</BidiText>
                        </p>
                        <span className="shrink-0 text-[11px] font-medium text-ink-soft">
                          {formatRelativeTimeFa(lastMsg?.createdAt ?? conv.updatedAt)}
                        </span>
                      </div>

                      <div className="mt-0.5 flex items-center justify-between gap-2">
                        <p className="truncate text-xs text-ink-soft">
                          {lastMsg ? (
                            <>
                              {isGroup && !lastMsg.mine && (
                                <span className="font-semibold text-ink">
                                  <BidiText>{lastMsg.sender.displayName}</BidiText>:{' '}
                                </span>
                              )}
                              {lastMsg.mine && <span className="font-semibold text-ink">شما: </span>}
                              <BidiText>{lastMsg.text}</BidiText>
                            </>
                          ) : (
                            <span className="italic opacity-75">هنوز پیامی ارسال نشده</span>
                          )}
                        </p>

                        {conv.unreadCount > 0 && (
                          <span className="inline-flex h-5 min-w-5 shrink-0 items-center justify-center rounded-full bg-accent px-1.5 text-[11px] font-black text-on-accent">
                            {formatUnreadBadge(conv.unreadCount)}
                          </span>
                        )}
                      </div>
                    </div>
                  </Link>
                </li>
              );
            })}
          </ul>
        )}
      </div>
    </aside>
  );
};
