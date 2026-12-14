import type {QueryClient} from '@tanstack/react-query';

import {getListConversationsQueryKey, type listConversationsResponse} from '@API/Proxy/endpoints/chat/chat';
import {
  getGetUnreadCountsQueryKey,
  type getUnreadCountsResponse
} from '@API/Proxy/endpoints/notifications/notifications';
import type {ChatMessage, Notification, UnreadCounts} from '@API/Proxy/types';

import type {InfiniteChatMessagesData, InfiniteNotificationsData, OptimisticChatMessage} from './types';

export const getInfiniteMessagesQueryKey = (conversationId: string) =>
  [`/api/chat/conversations/${conversationId}/messages`, 'infinite'] as const;

export const getInfiniteNotificationsQueryKey = () => ['/api/notifications', 'infinite'] as const;

/**
 * Inserts or reconciles a chat message into the infinite messages cache (newest first)
 * and updates the conversations list (lastMessage, unreadCount, recency order).
 */
export const appendMessageToCache = (
  queryClient: QueryClient,
  message: ChatMessage,
  clientId?: string | null,
  options?: {isActiveConversation?: boolean}
) => {
  const messagesKey = getInfiniteMessagesQueryKey(message.conversationId);
  let wasAlreadyPresent = false;

  queryClient.setQueryData<InfiniteChatMessagesData>(messagesKey, (prev) => {
    if (!prev || prev.pages.length === 0) return prev;

    let replaced = false;
    const nextPages = prev.pages.map((page) => {
      const idx = page.items.findIndex(
        (item) => item.id === message.id || (Boolean(clientId) && item.clientId === clientId)
      );
      if (idx === -1) return page;
      if (page.items[idx]?.id === message.id) {
        wasAlreadyPresent = true;
      }
      replaced = true;
      const nextItems = [...page.items];
      nextItems[idx] = {...message, clientId: clientId ?? undefined};
      return {...page, items: nextItems};
    });

    if (replaced) {
      return {...prev, pages: nextPages};
    }

    const [firstPage, ...restPages] = prev.pages;
    if (!firstPage) return prev;
    return {
      ...prev,
      pages: [
        {
          ...firstPage,
          items: [{...message, clientId: clientId ?? undefined}, ...firstPage.items]
        },
        ...restPages
      ]
    };
  });

  // Update conversations list cache
  let foundConversation = false;
  queryClient.setQueryData<listConversationsResponse>(getListConversationsQueryKey(), (prev) => {
    if (!prev || prev.status !== 200) return prev;
    const idx = prev.data.findIndex((c) => c.id === message.conversationId);
    if (idx === -1) return prev;

    foundConversation = true;
    const target = prev.data[idx]!;
    const shouldIncrementUnread = !message.mine && !wasAlreadyPresent && !options?.isActiveConversation;

    const updated = {
      ...target,
      lastMessage: message,
      updatedAt: message.createdAt,
      unreadCount: shouldIncrementUnread ? target.unreadCount + 1 : target.unreadCount
    };

    const nextList = [updated, ...prev.data.filter((c) => c.id !== message.conversationId)];
    return {...prev, data: nextList};
  });

  if (!foundConversation) {
    void queryClient.invalidateQueries({queryKey: getListConversationsQueryKey()});
  }
};

export const insertOptimisticMessageInCache = (queryClient: QueryClient, message: OptimisticChatMessage) => {
  const messagesKey = getInfiniteMessagesQueryKey(message.conversationId);
  queryClient.setQueryData<InfiniteChatMessagesData>(messagesKey, (prev) => {
    if (!prev || prev.pages.length === 0) {
      return {
        pages: [{items: [message], nextBefore: null}],
        pageParams: [undefined]
      };
    }
    const [firstPage, ...restPages] = prev.pages;
    if (!firstPage) return prev;
    return {
      ...prev,
      pages: [{...firstPage, items: [message, ...firstPage.items]}, ...restPages]
    };
  });
};

export const markOptimisticMessageFailed = (
  queryClient: QueryClient,
  conversationId: string,
  clientId: string,
  errorMessage: string
) => {
  const messagesKey = getInfiniteMessagesQueryKey(conversationId);
  queryClient.setQueryData<InfiniteChatMessagesData>(messagesKey, (prev) => {
    if (!prev) return prev;
    return {
      ...prev,
      pages: prev.pages.map((page) => ({
        ...page,
        items: page.items.map((item) =>
          item.clientId === clientId ? {...item, optimisticStatus: 'failed', errorMessage} : item
        )
      }))
    };
  });
};

export const removeOptimisticMessageFromCache = (
  queryClient: QueryClient,
  conversationId: string,
  clientId: string
) => {
  const messagesKey = getInfiniteMessagesQueryKey(conversationId);
  queryClient.setQueryData<InfiniteChatMessagesData>(messagesKey, (prev) => {
    if (!prev) return prev;
    return {
      ...prev,
      pages: prev.pages.map((page) => ({
        ...page,
        items: page.items.filter((item) => item.clientId !== clientId)
      }))
    };
  });
};

export const deleteMessageFromCache = (
  queryClient: QueryClient,
  conversationId: string,
  messageId: string
) => {
  const messagesKey = getInfiniteMessagesQueryKey(conversationId);
  queryClient.setQueryData<InfiniteChatMessagesData>(messagesKey, (prev) => {
    if (!prev) return prev;
    return {
      ...prev,
      pages: prev.pages.map((page) => ({
        ...page,
        items: page.items.filter((item) => item.id !== messageId)
      }))
    };
  });

  const convs = queryClient.getQueryData<listConversationsResponse>(getListConversationsQueryKey());
  if (convs?.status === 200) {
    const affected = convs.data.find((c) => c.id === conversationId && c.lastMessage?.id === messageId);
    if (affected) {
      void queryClient.invalidateQueries({queryKey: getListConversationsQueryKey()});
    }
  }
};

export const markConversationReadInCache = (queryClient: QueryClient, conversationId: string) => {
  let clearedCount = 0;

  queryClient.setQueryData<listConversationsResponse>(getListConversationsQueryKey(), (prev) => {
    if (!prev || prev.status !== 200) return prev;
    return {
      ...prev,
      data: prev.data.map((conv) => {
        if (conv.id !== conversationId) return conv;
        clearedCount = conv.unreadCount;
        return {...conv, unreadCount: 0};
      })
    };
  });

  if (clearedCount > 0) {
    queryClient.setQueryData<getUnreadCountsResponse>(getGetUnreadCountsQueryKey(), (prev) => {
      if (!prev || prev.status !== 200) return prev;
      return {
        ...prev,
        data: {
          ...prev.data,
          chat: Math.max(0, prev.data.chat - clearedCount)
        }
      };
    });
  }
};

export const prependNotificationToCache = (queryClient: QueryClient, notification: Notification) => {
  let inserted = false;

  queryClient.setQueryData<InfiniteNotificationsData>(getInfiniteNotificationsQueryKey(), (prev) => {
    if (!prev || prev.pages.length === 0) return prev;
    const exists = prev.pages.some((page) => page.items.some((n) => n.id === notification.id));
    if (exists) return prev;

    inserted = true;
    const [firstPage, ...restPages] = prev.pages;
    if (!firstPage) return prev;
    return {
      ...prev,
      pages: [
        {
          ...firstPage,
          items: [notification, ...firstPage.items],
          unreadCount: firstPage.unreadCount + (notification.read ? 0 : 1)
        },
        ...restPages
      ]
    };
  });

  if (!notification.read) {
    queryClient.setQueryData<getUnreadCountsResponse>(getGetUnreadCountsQueryKey(), (prev) => {
      if (!prev || prev.status !== 200) return prev;
      // Avoid double increment if already existed in notifications list
      if (!inserted && queryClient.getQueryData(getInfiniteNotificationsQueryKey())) return prev;
      return {
        ...prev,
        data: {
          ...prev.data,
          notifications: prev.data.notifications + 1
        }
      };
    });
  }
};

export const setUnreadCountsInCache = (queryClient: QueryClient, unread: UnreadCounts) => {
  queryClient.setQueryData<getUnreadCountsResponse>(getGetUnreadCountsQueryKey(), (prev) => ({
    status: 200 as const,
    data: unread,
    headers: prev?.headers ?? new Headers()
  }));
};
