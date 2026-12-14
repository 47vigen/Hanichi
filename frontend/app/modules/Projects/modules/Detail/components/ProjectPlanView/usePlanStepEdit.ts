import {useQueries, useQueryClient} from '@tanstack/react-query';
import {useMemo, useState} from 'react';

import {getGetPlanQueryKey, useUpdatePlanStep} from '@API/Proxy/endpoints/plan/plan';
import {getGetTeamQueryOptions, useListTeams} from '@API/Proxy/endpoints/teams/teams';
import type {Plan} from '@API/Proxy/types';

import {ApiError} from '@libs/Http';

export const getPlanEditErrorMessage = (error: unknown, fallback: string): string => {
  if (error instanceof ApiError) {
    if (error.code === 'step_done') {
      return 'این قدم قبلاً انجام شده و قابل ویرایش یا حذف نیست.';
    }
    return error.message || fallback;
  }
  if (error instanceof Error) return error.message;
  return fallback;
};

/** Checks whether `projectId` is the manager source project of any team the user manages. */
export const useIsTeamSourceProject = (projectId: string, enabled: boolean): boolean => {
  const teamsQuery = useListTeams({query: {enabled, staleTime: 60_000}});
  const managedTeams = useMemo(() => {
    if (teamsQuery.data?.status !== 200) return [];
    return teamsQuery.data.data.filter((t) => t.myRole === 'owner' || t.myRole === 'manager');
  }, [teamsQuery.data]);

  const teamDetailQueries = useQueries({
    queries: managedTeams.map((team) => ({
      ...getGetTeamQueryOptions(team.id, {query: {enabled, staleTime: 60_000}})
    }))
  });

  return useMemo(
    () =>
      teamDetailQueries.some(
        (q) => q.data?.status === 200 && q.data.data.projects.some((p) => p.managerProjectId === projectId)
      ),
    [projectId, teamDetailQueries]
  );
};

export const useMovePlanStep = (projectId: string) => {
  const queryClient = useQueryClient();
  const [movingStepId, setMovingStepId] = useState<string | null>(null);
  const [moveError, setMoveError] = useState<string | null>(null);

  const mutation = useUpdatePlanStep({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 200) {
          queryClient.setQueryData(getGetPlanQueryKey(projectId), {
            status: 200 as const,
            data: res.data as Plan,
            headers: res.headers
          });
          setMoveError(null);
        }
      },
      onError: (error) => {
        setMoveError(getPlanEditErrorMessage(error, 'جابه‌جایی قدم انجام نشد.'));
      },
      onSettled: () => {
        setMovingStepId(null);
      }
    }
  });

  const move = (stepId: string, afterStepId: string | null) => {
    setMoveError(null);
    setMovingStepId(stepId);
    mutation.mutate({stepId, data: {afterStepId}});
  };

  return {move, movingStepId, moveError, clearMoveError: () => setMoveError(null)};
};
