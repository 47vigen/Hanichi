import {useRouteContext} from '@tanstack/react-router';

import type {User} from '@API/Proxy/types';

/**
 * The signed-in user, resolved by the Protected layout's beforeLoad.
 * Reading it from route context (not a live query) keeps it stable while logging out.
 */
export const useCurrentUser = (): User => useRouteContext({from: '/_protected'}).user;
