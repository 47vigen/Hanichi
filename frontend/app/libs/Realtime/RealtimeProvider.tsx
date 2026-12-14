import {useQueryClient} from '@tanstack/react-query';
import {type ReactNode, useCallback, useEffect, useRef, useState} from 'react';

import {getListConversationsQueryKey} from '@API/Proxy/endpoints/chat/chat';
import {getGetUnreadCountsQueryKey} from '@API/Proxy/endpoints/notifications/notifications';
import type {RealtimeEvent} from '@API/Proxy/types';

import {
  appendMessageToCache,
  deleteMessageFromCache,
  getInfiniteNotificationsQueryKey,
  markConversationReadInCache,
  prependNotificationToCache,
  setUnreadCountsInCache
} from './cache';
import {RealtimeContext} from './useRealtime';

const INITIAL_BACKOFF_MS = 1_000;
const MAX_BACKOFF_MS = 30_000;
const PING_INTERVAL_MS = 25_000;

const isRealtimeEvent = (value: unknown): value is RealtimeEvent =>
  typeof value === 'object' && value !== null && 'type' in value && typeof value.type === 'string';

export const RealtimeProvider = ({children}: {children: ReactNode}) => {
  const queryClient = useQueryClient();
  const [connected, setConnected] = useState(false);
  const activeConversationIdRef = useRef<string | null>(null);

  const setActiveConversationId = useCallback((id: string | null) => {
    activeConversationIdRef.current = id;
  }, []);

  useEffect(() => {
    let disposed = false;
    let ws: WebSocket | null = null;
    let reconnectTimer: ReturnType<typeof setTimeout> | null = null;
    let pingTimer: ReturnType<typeof setInterval> | null = null;
    let backoffMs = INITIAL_BACKOFF_MS;
    let hasConnectedOnce = false;

    const clearTimers = () => {
      if (reconnectTimer) {
        clearTimeout(reconnectTimer);
        reconnectTimer = null;
      }
      if (pingTimer) {
        clearInterval(pingTimer);
        pingTimer = null;
      }
    };

    const scheduleReconnect = () => {
      if (disposed) return;
      const jitter = 0.75 + Math.random() * 0.5;
      const delay = Math.round(backoffMs * jitter);
      backoffMs = Math.min(MAX_BACKOFF_MS, backoffMs * 2);
      reconnectTimer = setTimeout(connect, delay);
    };

    const connect = () => {
      if (disposed) return;
      clearTimers();

      const protocol = window.location.protocol === 'https:' ? 'wss' : 'ws';
      const url = `${protocol}://${window.location.host}/api/ws`;

      try {
        ws = new WebSocket(url);
      } catch {
        scheduleReconnect();
        return;
      }

      ws.addEventListener('open', () => {
        if (disposed) return;
        setConnected(true);
        backoffMs = INITIAL_BACKOFF_MS;

        if (hasConnectedOnce) {
          void queryClient.invalidateQueries({queryKey: getListConversationsQueryKey()});
          void queryClient.invalidateQueries({queryKey: getGetUnreadCountsQueryKey()});
          void queryClient.invalidateQueries({queryKey: getInfiniteNotificationsQueryKey()});
          void queryClient.invalidateQueries({
            predicate: (query) =>
              typeof query.queryKey[0] === 'string' &&
              query.queryKey[0].startsWith('/api/chat/conversations/')
          });
        }
        hasConnectedOnce = true;

        pingTimer = setInterval(() => {
          if (ws?.readyState === WebSocket.OPEN) {
            ws.send(JSON.stringify({type: 'ping'}));
          }
        }, PING_INTERVAL_MS);
      });

      ws.addEventListener('message', (event) => {
        if (disposed || typeof event.data !== 'string') return;
        let parsed: unknown;
        try {
          parsed = JSON.parse(event.data);
        } catch {
          return;
        }
        if (!isRealtimeEvent(parsed)) return;

        switch (parsed.type) {
          case 'hello':
          case 'unread':
            if (parsed.unread) {
              setUnreadCountsInCache(queryClient, parsed.unread);
            }
            break;

          case 'message':
            if (parsed.message) {
              appendMessageToCache(queryClient, parsed.message, parsed.clientId, {
                isActiveConversation: activeConversationIdRef.current === parsed.message.conversationId
              });
            }
            break;

          case 'message_deleted':
            if (parsed.conversationId && parsed.messageId) {
              deleteMessageFromCache(queryClient, parsed.conversationId, parsed.messageId);
            }
            break;

          case 'conversation_read':
            if (parsed.conversationId) {
              markConversationReadInCache(queryClient, parsed.conversationId);
            }
            break;

          case 'notification':
            if (parsed.notification) {
              prependNotificationToCache(queryClient, parsed.notification);
            }
            break;

          case 'pong':
            break;
        }
      });

      ws.addEventListener('close', () => {
        if (disposed) return;
        setConnected(false);
        clearTimers();
        scheduleReconnect();
      });

      ws.addEventListener('error', () => {
        ws?.close();
      });
    };

    connect();

    return () => {
      disposed = true;
      clearTimers();
      if (ws) {
        ws.close();
        ws = null;
      }
    };
  }, [queryClient]);

  return (
    <RealtimeContext.Provider
      value={{
        connected,
        setActiveConversationId
      }}
    >
      {children}
    </RealtimeContext.Provider>
  );
};
