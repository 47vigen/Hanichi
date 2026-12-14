import {createContext, useContext} from 'react';

export type RealtimeContextValue = {
  connected: boolean;
  setActiveConversationId: (id: string | null) => void;
};

export const RealtimeContext = createContext<RealtimeContextValue>({
  connected: false,
  setActiveConversationId: () => {}
});

export const useRealtime = () => useContext(RealtimeContext);
