import {createContext, useContext} from 'react';

import type {ReaderSettings} from '@API/Proxy/types';

export type AppearanceContextValue = {
  settings: ReaderSettings;
  updateSettings: (patch: Partial<ReaderSettings>) => void;
  isLoading: boolean;
  isSaving: boolean;
};

export const AppearanceContext = createContext<AppearanceContextValue | null>(null);

export function useAppearance(): AppearanceContextValue {
  const ctx = useContext(AppearanceContext);
  if (!ctx) {
    throw new Error('useAppearance must be used inside AppearanceProvider');
  }
  return ctx;
}
