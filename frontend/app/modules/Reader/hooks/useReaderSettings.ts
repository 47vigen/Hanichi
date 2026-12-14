import {useAppearance} from '@libs/Appearance';

/**
 * Returns the app-wide appearance & reading settings from `AppearanceProvider`.
 */
export function useReaderSettings() {
  return useAppearance();
}
