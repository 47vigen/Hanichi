import {useQueryClient} from '@tanstack/react-query';
import {type ReactNode, useCallback, useEffect, useMemo, useRef, useState} from 'react';

import {
  getGetReaderSettingsQueryKey,
  useGetReaderSettings,
  usePutReaderSettings
} from '@API/Proxy/endpoints/reader/reader';
import type {ReaderSettings} from '@API/Proxy/types';
import {
  applyAppearanceToDocument,
  DEFAULT_READER_SETTINGS,
  loadReaderLatinFonts,
  readStoredAppearance,
  writeStoredAppearance
} from '@Reader/utils/themes';

import {AppearanceContext, type AppearanceContextValue} from './useAppearance';

/**
 * App-wide appearance & reading settings provider.
 * Mounted in the protected layout: hydrates from localStorage immediately, syncs from
 * `/me/reader-settings`, applies theme/fonts/scale to `<html>`, and persists changes
 * with instant optimistic updates + 400ms debounced PUT.
 */
export const AppearanceProvider = ({children}: {children: ReactNode}) => {
  const queryClient = useQueryClient();
  const query = useGetReaderSettings();
  const {mutate: saveSettings, isPending: isSaving} = usePutReaderSettings();

  const [cachedInitial] = useState<ReaderSettings | null>(() => readStoredAppearance());
  const [draft, setDraft] = useState<ReaderSettings | null>(null);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const serverSettings = query.data?.status === 200 ? query.data.data : undefined;
  const rawSettings: ReaderSettings = draft ?? serverSettings ?? cachedInitial ?? DEFAULT_READER_SETTINGS;
  const settings = useMemo<ReaderSettings>(
    () => ({
      ...DEFAULT_READER_SETTINGS,
      ...rawSettings,
      ruled: Boolean(rawSettings.ruled),
      translateTo: rawSettings.translateTo ?? DEFAULT_READER_SETTINGS.translateTo
    }),
    [rawSettings]
  );

  // Apply to <html> and persist to localStorage whenever effective settings change.
  useEffect(() => {
    applyAppearanceToDocument(settings);
    writeStoredAppearance(settings);
    if (settings.latinFont === 'inter' || settings.latinFont === 'literata') {
      loadReaderLatinFonts();
    }
  }, [settings]);

  useEffect(
    () => () => {
      if (timerRef.current) clearTimeout(timerRef.current);
    },
    []
  );

  const updateSettings = useCallback(
    (patch: Partial<ReaderSettings>) => {
      const next: ReaderSettings = {...settings, ...patch};
      setDraft(next);
      applyAppearanceToDocument(next);
      writeStoredAppearance(next);
      if (next.latinFont === 'inter' || next.latinFont === 'literata') {
        loadReaderLatinFonts();
      }

      if (timerRef.current) clearTimeout(timerRef.current);
      timerRef.current = setTimeout(() => {
        saveSettings(
          {data: next},
          {
            onSuccess: (res) => {
              if (res.status === 200) {
                queryClient.setQueryData(getGetReaderSettingsQueryKey(), res);
                setDraft(null);
              }
            }
          }
        );
      }, 400);
    },
    [queryClient, saveSettings, settings]
  );

  const value = useMemo<AppearanceContextValue>(
    () => ({
      settings,
      updateSettings,
      isLoading: query.isPending,
      isSaving
    }),
    [isSaving, query.isPending, settings, updateSettings]
  );

  return <AppearanceContext.Provider value={value}>{children}</AppearanceContext.Provider>;
};
