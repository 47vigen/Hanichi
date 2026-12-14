import {useQueryClient} from '@tanstack/react-query';
import {useCallback, useEffect, useRef, useState} from 'react';

import {
  getGetReaderSettingsQueryKey,
  useGetReaderSettings,
  usePutReaderSettings
} from '@API/Proxy/endpoints/reader/reader';
import type {ReaderSettings} from '@API/Proxy/types';

import {DEFAULT_READER_SETTINGS} from '../utils/themes';

let fontsLoaded = false;

function loadReaderLatinFonts() {
  if (fontsLoaded) return;
  fontsLoaded = true;
  void Promise.all([import('@fontsource-variable/inter'), import('@fontsource-variable/literata')]);
}

/**
 * Manages the learner's reading settings with instant optimistic updates
 * and debounced persistence to `/me/reader-settings`.
 */
export function useReaderSettings() {
  const queryClient = useQueryClient();
  const query = useGetReaderSettings();
  const {mutate: saveSettings, isPending: isSaving} = usePutReaderSettings();

  const serverSettings = query.data?.status === 200 ? query.data.data : undefined;

  const [draft, setDraft] = useState<ReaderSettings | null>(null);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    loadReaderLatinFonts();
  }, []);

  useEffect(
    () => () => {
      if (timerRef.current) clearTimeout(timerRef.current);
    },
    []
  );

  const settings: ReaderSettings = draft ?? serverSettings ?? DEFAULT_READER_SETTINGS;

  const updateSettings = useCallback(
    (patch: Partial<ReaderSettings>) => {
      const next: ReaderSettings = {...settings, ...patch};
      setDraft(next);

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

  return {
    settings,
    updateSettings,
    isLoading: query.isPending,
    isSaving
  };
}
