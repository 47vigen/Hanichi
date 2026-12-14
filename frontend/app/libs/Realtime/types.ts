import type {InfiniteData} from '@tanstack/react-query';

import type {ChatMessage, NotificationPage} from '@API/Proxy/types';

export type OptimisticChatMessage = ChatMessage & {
  clientId?: string;
  optimisticStatus?: 'sending' | 'failed';
  errorMessage?: string;
};

export type OptimisticChatMessagePage = {
  items: OptimisticChatMessage[];
  nextBefore?: string | null;
};

export type InfiniteChatMessagesData = InfiniteData<OptimisticChatMessagePage, string | undefined>;
export type InfiniteNotificationsData = InfiniteData<NotificationPage, string | undefined>;
