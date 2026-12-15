import {toFaDigits} from '@utils/number';

export const APP_VERSION = __APP_VERSION__;
export const BUILD_ID = __BUILD_ID__;

/** «۰.۱۵.۰» */
export const formatVersionFa = (version: string) => toFaDigits(version);

export type RemoteVersion = {version: string; buildId: string};

/** The version waiting on the server (an old tab only knows its own). */
export async function fetchRemoteVersion(): Promise<RemoteVersion | null> {
  try {
    const response = await fetch('/version.json', {cache: 'no-store'});
    if (!response.ok) return null;
    return (await response.json()) as RemoteVersion;
  } catch {
    return null;
  }
}
