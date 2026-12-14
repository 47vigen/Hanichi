import {useGetUnreadCounts} from '@API/Proxy/endpoints/notifications/notifications';

export const useUnreadCountsLive = (enabled = true) => {
  const query = useGetUnreadCounts({
    query: {
      enabled,
      staleTime: 60_000
    }
  });

  const data = query.data?.status === 200 ? query.data.data : undefined;
  return {
    notifications: data?.notifications ?? 0,
    chat: data?.chat ?? 0,
    isPending: query.isPending
  };
};
