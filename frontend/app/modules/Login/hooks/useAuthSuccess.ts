import {useQueryClient} from '@tanstack/react-query';
import {useNavigate} from '@tanstack/react-router';

import {getGetMeQueryKey} from '@API/Proxy/endpoints/auth/auth';

/** After login/register: refresh the session query and continue to the requested page. */
export const useAuthSuccess = (redirect?: string) => {
  const queryClient = useQueryClient();
  const navigate = useNavigate();

  return async () => {
    await queryClient.invalidateQueries({queryKey: getGetMeQueryKey()});
    await navigate({to: redirect ?? '/'});
  };
};
