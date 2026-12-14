import {useInfiniteQuery, useQueryClient} from '@tanstack/react-query';
import {Link} from '@tanstack/react-router';
import {AlertCircle, Clock, Loader2, RotateCcw, SendHorizontal, Trash2, Users} from 'lucide-react';
import {Fragment, type KeyboardEvent, useCallback, useEffect, useMemo, useRef, useState} from 'react';
import {cn} from 'tailwind-variants';

import {
  listChatMessages,
  useDeleteChatMessage,
  useGetConversation,
  useListConversations,
  useMarkConversationRead,
  useSendChatMessage
} from '@API/Proxy/endpoints/chat/chat';
import {useGetTeam} from '@API/Proxy/endpoints/teams/teams';
import {isTeamManagerRole} from '@Teams/utils';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {UserAvatar} from '@components/ui/UserAvatar';
import {useCurrentUser} from '@libs/Authentication';
import {
  appendMessageToCache,
  deleteMessageFromCache,
  getInfiniteMessagesQueryKey,
  insertOptimisticMessageInCache,
  markConversationReadInCache,
  markOptimisticMessageFailed,
  type OptimisticChatMessage,
  removeOptimisticMessageFromCache,
  useRealtime
} from '@libs/Realtime';
import {toFaNumber} from '@utils/number';

import {
  formatDaySeparatorFa,
  formatMessageTimeFa,
  generateClientId,
  getChatErrorMessage,
  getDayKey
} from '../utils';

const MAX_MESSAGE_LENGTH = 2000;

export type ChatThreadProps = {
  conversationId: string;
  className?: string;
};

export const ChatThread = ({conversationId, className}: ChatThreadProps) => {
  const currentUser = useCurrentUser();
  const queryClient = useQueryClient();
  const {setActiveConversationId} = useRealtime();

  const [draft, setDraft] = useState('');
  const [actionError, setActionError] = useState<string | null>(null);
  const [deletingId, setDeletingId] = useState<string | null>(null);

  const scrollContainerRef = useRef<HTMLDivElement | null>(null);
  const isAtBottomRef = useRef(true);
  const didInitialScrollRef = useRef(false);
  const prevScrollHeightRef = useRef<number | null>(null);
  const lastMarkedReadIdRef = useRef<string | null>(null);

  useEffect(() => {
    setActiveConversationId(conversationId);
    return () => {
      setActiveConversationId(null);
    };
  }, [conversationId, setActiveConversationId]);

  const conversationQuery = useGetConversation(conversationId);
  const conversationsQuery = useListConversations();

  const conversation = useMemo(() => {
    if (conversationQuery.data?.status === 200) return conversationQuery.data.data;
    if (conversationsQuery.data?.status === 200) {
      return conversationsQuery.data.data.find((c) => c.id === conversationId);
    }
    return undefined;
  }, [conversationId, conversationQuery.data, conversationsQuery.data]);

  const isGroup = conversation?.kind === 'group';
  const teamId = isGroup ? (conversation.teamId ?? undefined) : undefined;
  const teamQuery = useGetTeam(teamId ?? '', {
    query: {enabled: Boolean(teamId), staleTime: 60_000}
  });
  const isGroupManager = teamQuery.data?.status === 200 && isTeamManagerRole(teamQuery.data.data.myRole);

  const messagesQuery = useInfiniteQuery({
    queryKey: getInfiniteMessagesQueryKey(conversationId),
    initialPageParam: undefined as string | undefined,
    queryFn: async ({
      pageParam,
      signal
    }): Promise<{items: OptimisticChatMessage[]; nextBefore?: string | null}> => {
      const res = await listChatMessages(conversationId, {before: pageParam, limit: 40}, {signal});
      if (res.status !== 200) {
        throw new Error('دریافت پیام‌ها انجام نشد.');
      }
      return res.data;
    },
    getNextPageParam: (lastPage) => lastPage.nextBefore ?? undefined
  });

  // API returns newest first per page; reverse into chronological order (oldest -> newest)
  const orderedMessages = useMemo(() => {
    const pages = messagesQuery.data?.pages ?? [];
    const seen = new Set<string>();
    const list: OptimisticChatMessage[] = [];
    for (let p = pages.length - 1; p >= 0; p--) {
      const items = pages[p]?.items ?? [];
      for (let i = items.length - 1; i >= 0; i--) {
        const msg = items[i]!;
        const key = msg.clientId ? `${msg.id}:${msg.clientId}` : msg.id;
        if (seen.has(msg.id) || seen.has(key)) continue;
        seen.add(msg.id);
        seen.add(key);
        list.push(msg);
      }
    }
    return list;
  }, [messagesQuery.data]);

  const sendMessage = useSendChatMessage();
  const deleteMessage = useDeleteChatMessage();
  const {mutate: markReadMutate} = useMarkConversationRead();

  const triggerMarkRead = useCallback(() => {
    if (document.visibilityState !== 'visible') return;
    markConversationReadInCache(queryClient, conversationId);
    markReadMutate({conversationId});
  }, [conversationId, markReadMutate, queryClient]);

  // Mark read on mount / when unreadCount > 0 / when new message arrives while visible
  // Only a message appended after the history loaded gets the enter animation (never history or older pages).
  // Only the newest message, when it arrived after this thread mounted, plays the enter animation.
  const [mountedAt] = useState(() => Date.now());

  const latestMessageId = orderedMessages[orderedMessages.length - 1]?.id ?? null;
  const unreadCount = conversation?.unreadCount ?? 0;

  useEffect(() => {
    if (unreadCount > 0) {
      lastMarkedReadIdRef.current = latestMessageId;
      triggerMarkRead();
    } else if (
      latestMessageId &&
      lastMarkedReadIdRef.current &&
      latestMessageId !== lastMarkedReadIdRef.current
    ) {
      const latest = orderedMessages[orderedMessages.length - 1];
      if (latest && !latest.mine && !latest.optimisticStatus) {
        lastMarkedReadIdRef.current = latestMessageId;
        triggerMarkRead();
      }
    } else if (latestMessageId && !lastMarkedReadIdRef.current) {
      lastMarkedReadIdRef.current = latestMessageId;
    }
  }, [latestMessageId, orderedMessages, triggerMarkRead, unreadCount]);

  useEffect(() => {
    const onVisibilityChange = () => {
      if (document.visibilityState === 'visible' && unreadCount > 0) {
        triggerMarkRead();
      }
    };
    document.addEventListener('visibilitychange', onVisibilityChange);
    return () => document.removeEventListener('visibilitychange', onVisibilityChange);
  }, [triggerMarkRead, unreadCount]);

  const scrollToBottom = useCallback((behavior: ScrollBehavior = 'auto') => {
    const el = scrollContainerRef.current;
    if (!el) return;
    el.scrollTo({top: el.scrollHeight, behavior});
  }, []);

  // Maintain scroll position on prepend or auto-scroll to bottom on new messages
  useEffect(() => {
    const el = scrollContainerRef.current;
    if (!el) return;

    if (prevScrollHeightRef.current !== null) {
      const diff = el.scrollHeight - prevScrollHeightRef.current;
      el.scrollTop += diff;
      prevScrollHeightRef.current = null;
      return;
    }

    if (!didInitialScrollRef.current && orderedMessages.length > 0) {
      didInitialScrollRef.current = true;
      scrollToBottom('auto');
      return;
    }

    if (isAtBottomRef.current) {
      scrollToBottom('smooth');
    }
  }, [orderedMessages.length, scrollToBottom]);

  const handleLoadOlder = useCallback(() => {
    if (!messagesQuery.hasNextPage || messagesQuery.isFetchingNextPage) return;
    const el = scrollContainerRef.current;
    if (el) {
      prevScrollHeightRef.current = el.scrollHeight;
    }
    void messagesQuery.fetchNextPage();
  }, [messagesQuery]);

  const handleScroll = () => {
    const el = scrollContainerRef.current;
    if (!el) return;
    const distanceFromBottom = el.scrollHeight - el.scrollTop - el.clientHeight;
    isAtBottomRef.current = distanceFromBottom < 80;

    if (el.scrollTop < 80 && messagesQuery.hasNextPage && !messagesQuery.isFetchingNextPage) {
      handleLoadOlder();
    }
  };

  const dispatchSend = (text: string, existingClientId?: string) => {
    const trimmed = text.trim();
    if (!trimmed) return;
    setActionError(null);

    if (existingClientId) {
      removeOptimisticMessageFromCache(queryClient, conversationId, existingClientId);
    }

    const clientId = generateClientId();
    const optimistic: OptimisticChatMessage = {
      id: `optimistic:${clientId}`,
      conversationId,
      sender: {
        userId: currentUser.id,
        displayName: currentUser.name,
        handle: null,
        avatarKey: currentUser.avatarKey ?? null
      },
      text: trimmed,
      mine: true,
      createdAt: new Date().toISOString(),
      clientId,
      optimisticStatus: 'sending'
    };

    insertOptimisticMessageInCache(queryClient, optimistic);
    isAtBottomRef.current = true;
    requestAnimationFrame(() => scrollToBottom('smooth'));

    sendMessage.mutate(
      {conversationId, data: {text: trimmed, clientId}},
      {
        onSuccess: (res) => {
          if (res.status === 201) {
            appendMessageToCache(queryClient, res.data, clientId, {
              isActiveConversation: true
            });
          }
        },
        onError: (err) => {
          const msg = getChatErrorMessage(err, 'ارسال پیام انجام نشد.');
          markOptimisticMessageFailed(queryClient, conversationId, clientId, msg);
        }
      }
    );
  };

  const handleSubmit = () => {
    const trimmed = draft.trim();
    if (!trimmed || trimmed.length > MAX_MESSAGE_LENGTH) return;
    setDraft('');
    dispatchSend(trimmed);
  };

  const handleKeyDown = (event: KeyboardEvent<HTMLTextAreaElement>) => {
    if (event.key === 'Enter' && !event.shiftKey && !event.nativeEvent.isComposing) {
      event.preventDefault();
      handleSubmit();
    }
  };

  const handleDelete = (msg: OptimisticChatMessage) => {
    if (msg.optimisticStatus === 'failed' && msg.clientId) {
      removeOptimisticMessageFromCache(queryClient, conversationId, msg.clientId);
      return;
    }
    if (msg.optimisticStatus === 'sending' || deletingId) return;

    setActionError(null);
    setDeletingId(msg.id);
    deleteMessage.mutate(
      {messageId: msg.id},
      {
        onSuccess: () => {
          deleteMessageFromCache(queryClient, conversationId, msg.id);
        },
        onError: (err) => {
          setActionError(getChatErrorMessage(err, 'حذف پیام انجام نشد.'));
        },
        onSettled: () => {
          setDeletingId(null);
        }
      }
    );
  };

  return (
    <section className={cn('flex min-h-0 flex-1 flex-col bg-paper', className)}>
      {/* Thread header */}
      <div className="flex items-center justify-between gap-3 border-b border-line bg-surface px-4 py-3 sm:px-5">
        <div className="flex min-w-0 items-center gap-3">
          {isGroup ? (
            <span className="grid size-9 shrink-0 place-items-center rounded-full bg-accent-soft text-accent ring-1 ring-inset ring-accent/20">
              <Users className="size-4.5" aria-hidden="true" />
            </span>
          ) : (
            <UserAvatar
              avatarKey={conversation?.peer?.avatarKey}
              name={conversation?.peer?.displayName ?? conversation?.title}
              size="md"
            />
          )}
          <div className="min-w-0">
            <h2 className="truncate text-sm font-black text-ink sm:text-base">
              <BidiText>{conversation?.title ?? 'گفتگو'}</BidiText>
            </h2>
            <p className="text-xs text-ink-soft">
              {isGroup
                ? 'گفتگوی گروه'
                : conversation?.peer?.handle
                  ? `@${conversation.peer.handle}`
                  : 'گفتگوی خصوصی'}
            </p>
          </div>
        </div>

        {isGroup && teamId && (
          <Link
            to="/teams/$teamId"
            params={{teamId}}
            className="inline-flex h-8 shrink-0 items-center gap-1.5 rounded-full border border-line bg-paper px-3 text-xs font-bold text-ink transition hover:border-ink/40"
          >
            صفحهٔ گروه
          </Link>
        )}
      </div>

      {/* Messages area */}
      <div
        ref={scrollContainerRef}
        onScroll={handleScroll}
        className="flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto px-4 py-4 sm:px-6"
      >
        {messagesQuery.hasNextPage && (
          <div className="flex justify-center pb-2">
            <button
              type="button"
              disabled={messagesQuery.isFetchingNextPage}
              onClick={handleLoadOlder}
              className="inline-flex h-8 cursor-pointer items-center gap-1.5 rounded-full border border-line bg-surface px-3 text-xs font-bold text-ink-soft transition hover:text-ink disabled:opacity-50"
            >
              {messagesQuery.isFetchingNextPage && (
                <Loader2 className="size-3.5 animate-spin" aria-hidden="true" />
              )}
              بارگذاری پیام‌های قدیمی‌تر
            </button>
          </div>
        )}

        {messagesQuery.isPending ? (
          <div className="flex flex-1 flex-col justify-end gap-3 py-4">
            <div className="h-12 w-2/3 animate-pulse self-start rounded-2xl bg-line/40" />
            <div className="h-14 w-1/2 animate-pulse self-end rounded-2xl bg-line/40" />
            <div className="h-10 w-3/5 animate-pulse self-start rounded-2xl bg-line/40" />
          </div>
        ) : messagesQuery.error ? (
          <div className="m-auto flex max-w-sm flex-col items-center gap-3 text-center">
            <AlertCircle className="size-7 text-danger" aria-hidden="true" />
            <p className="text-sm font-semibold text-ink">
              {getChatErrorMessage(messagesQuery.error, 'دریافت پیام‌ها انجام نشد.')}
            </p>
            <Button type="button" variant="outline" size="sm" onPress={() => void messagesQuery.refetch()}>
              تلاش دوباره
            </Button>
          </div>
        ) : orderedMessages.length === 0 ? (
          <div className="m-auto flex max-w-xs flex-col items-center gap-1.5 text-center">
            <p className="text-sm font-bold text-ink">هنوز پیامی ارسال نشده</p>
            <p className="text-xs text-ink-soft">اولین پیام را همین پایین بنویس.</p>
          </div>
        ) : (
          orderedMessages.map((msg, index) => {
            const prev = index > 0 ? orderedMessages[index - 1] : undefined;
            const showDaySeparator = !prev || getDayKey(prev.createdAt) !== getDayKey(msg.createdAt);
            const showSenderMeta =
              isGroup && !msg.mine && (!prev || prev.sender.userId !== msg.sender.userId || showDaySeparator);
            const canDelete =
              msg.optimisticStatus !== 'sending' &&
              (msg.mine || isGroupManager || msg.optimisticStatus === 'failed');
            const isFailed = msg.optimisticStatus === 'failed';
            const isSending = msg.optimisticStatus === 'sending';
            const isNewest = index === orderedMessages.length - 1;
            const isFreshMessage =
              isNewest && (msg.optimisticStatus !== undefined || Date.parse(msg.createdAt) > mountedAt);

            return (
              <Fragment key={msg.clientId ?? msg.id}>
                {showDaySeparator && (
                  <div className="my-2 flex items-center justify-center">
                    <span className="rounded-full border border-line bg-surface px-3 py-0.5 text-[11px] font-bold text-ink-soft">
                      {formatDaySeparatorFa(msg.createdAt)}
                    </span>
                  </div>
                )}

                <div
                  className={cn(
                    'group flex items-end gap-2',
                    msg.mine ? 'justify-start' : 'justify-end',
                    isFreshMessage && 'motion-bubble'
                  )}
                >
                  {!msg.mine && isGroup && (
                    // Others sit on the end (left in RTL) side, so their avatar goes on the outer edge.
                    <div className="order-last w-7 shrink-0">
                      {showSenderMeta && (
                        <UserAvatar
                          avatarKey={msg.sender.avatarKey}
                          name={msg.sender.displayName}
                          size="sm"
                        />
                      )}
                    </div>
                  )}

                  <div
                    className={cn(
                      'flex max-w-[min(44rem,85%)] flex-col gap-1',
                      msg.mine ? 'items-start' : 'items-end'
                    )}
                  >
                    {showSenderMeta && (
                      <span className="px-1 text-[11px] font-bold text-ink-soft">
                        <BidiText>{msg.sender.displayName}</BidiText>
                      </span>
                    )}

                    <div className="flex items-center gap-1.5">
                      <div
                        className={cn(
                          'rounded-2xl px-3.5 py-2.5 text-sm leading-relaxed shadow-xs transition-opacity duration-200',
                          msg.mine
                            ? 'rounded-ts-sm bg-ink text-paper'
                            : 'rounded-ee-sm border border-line bg-surface text-ink',
                          isSending && 'opacity-70',
                          isFailed && 'ring-2 ring-danger'
                        )}
                      >
                        <p className="whitespace-pre-wrap break-words">
                          <BidiText>{msg.text}</BidiText>
                        </p>

                        <div
                          className={cn(
                            'mt-1 flex items-center justify-end gap-1.5 text-[10px]',
                            msg.mine ? 'text-paper/70' : 'text-ink-soft'
                          )}
                        >
                          {isSending && <Clock className="size-3" aria-label="در حال ارسال" />}
                          <span>{formatMessageTimeFa(msg.createdAt)}</span>
                        </div>
                      </div>

                      {canDelete && (
                        <button
                          type="button"
                          disabled={deletingId === msg.id}
                          onClick={() => handleDelete(msg)}
                          aria-label="حذف پیام"
                          title="حذف پیام"
                          className="grid size-7 shrink-0 cursor-pointer place-items-center rounded-full text-ink-soft opacity-0 transition outline-none hover:bg-danger-soft hover:text-danger focus-visible:opacity-100 focus-visible:ring-2 focus-visible:ring-accent/40 group-hover:opacity-100 disabled:opacity-40"
                        >
                          <Trash2 className="size-3.5" aria-hidden="true" />
                        </button>
                      )}
                    </div>

                    {isFailed && (
                      <div className="flex flex-wrap items-center gap-2 px-1 text-xs text-danger">
                        <span>{msg.errorMessage || 'ارسال پیام انجام نشد.'}</span>
                        <button
                          type="button"
                          onClick={() => dispatchSend(msg.text, msg.clientId)}
                          className="inline-flex cursor-pointer items-center gap-1 font-bold underline hover:opacity-80"
                        >
                          <RotateCcw className="size-3" aria-hidden="true" />
                          تلاش دوباره
                        </button>
                      </div>
                    )}
                  </div>
                </div>
              </Fragment>
            );
          })
        )}
      </div>

      {/* Composer */}
      <div className="border-t border-line bg-surface p-3 sm:px-5 sm:py-3.5">
        {actionError && (
          <p
            role="alert"
            className="mb-2 rounded-xl bg-danger-soft px-3 py-2 text-xs font-semibold text-danger"
          >
            {actionError}
          </p>
        )}

        <div className="flex items-end gap-2">
          <div className="relative flex-1">
            <textarea
              dir="rtl"
              rows={1}
              maxLength={MAX_MESSAGE_LENGTH}
              value={draft}
              onChange={(e) => setDraft(e.target.value)}
              onKeyDown={handleKeyDown}
              placeholder="پیامی بنویس… (Enter ارسال، Shift+Enter خط جدید)"
              aria-label="متن پیام"
              className="max-h-36 min-h-11 w-full resize-none rounded-2xl border border-line bg-paper px-4 py-2.5 text-sm leading-relaxed text-ink transition outline-none placeholder:text-ink-soft/70 focus:border-ink"
            />
            {draft.length > 1800 && (
              <span className="absolute end-3 bottom-1.5 text-[10px] font-bold text-ink-soft">
                {toFaNumber(draft.length)} / {toFaNumber(MAX_MESSAGE_LENGTH)}
              </span>
            )}
          </div>

          <Button
            type="button"
            variant="accent"
            size="sm"
            isDisabled={!draft.trim() || draft.length > MAX_MESSAGE_LENGTH}
            onPress={handleSubmit}
            aria-label="ارسال پیام"
            className="h-11 shrink-0 rounded-2xl px-4"
          >
            <SendHorizontal className="size-4 rotate-180" aria-hidden="true" />
            <span className="hidden sm:inline">ارسال</span>
          </Button>
        </div>
      </div>
    </section>
  );
};
