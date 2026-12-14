import {useQueries} from '@tanstack/react-query';
import {useMemo} from 'react';

import {getGetTeamQueryOptions, useListTeams} from '@API/Proxy/endpoints/teams/teams';

/** Checks whether `projectId` is part of any group (either as manager source or member copy). */
export const useIsGroupProject = (projectId: string, enabled = true): boolean => {
  const teamsQuery = useListTeams({query: {enabled, staleTime: 60_000}});
  const teams = useMemo(
    () => (teamsQuery.data?.status === 200 ? teamsQuery.data.data : []),
    [teamsQuery.data]
  );

  const teamDetailQueries = useQueries({
    queries: teams.map((team) => ({
      ...getGetTeamQueryOptions(team.id, {query: {enabled, staleTime: 60_000}})
    }))
  });

  return useMemo(
    () =>
      teamDetailQueries.some(
        (q) =>
          q.data?.status === 200 &&
          q.data.data.projects.some((p) => p.managerProjectId === projectId || p.myProjectId === projectId)
      ),
    [projectId, teamDetailQueries]
  );
};
