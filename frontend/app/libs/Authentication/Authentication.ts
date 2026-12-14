import type {QueryClient} from '@tanstack/react-query';

import {getGetMeQueryOptions} from '@API/Proxy/endpoints/auth/auth';
import type {User} from '@API/Proxy/types';

import {ApiError} from '@libs/Http';

export const meQueryOptions = () => getGetMeQueryOptions({query: {staleTime: 5 * 60_000}});

/** Resolves the signed-in user, or null when there is no valid session. */
export const fetchCurrentUser = async (queryClient: QueryClient): Promise<User | null> => {
  try {
    const res = await queryClient.ensureQueryData(meQueryOptions());
    return res.status === 200 ? res.data : null;
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) return null;
    throw error;
  }
};
