import {type QueryKey, useQueryClient} from '@tanstack/react-query';

import {
  getGetPlanQueryKey,
  getGetTaskQueryKey,
  type getPlanResponse,
  type getTaskResponse,
  useSetTaskDone
} from '@API/Proxy/endpoints/plan/plan';
import {getGetProjectQueryKey, getListProjectsQueryKey} from '@API/Proxy/endpoints/projects/projects';
import type {getTodayResponse} from '@API/Proxy/endpoints/today/today';
import type {Plan, PlanStep, StepStatus, Today} from '@API/Proxy/types';

export type ToggleTaskVars = {
  taskId: string;
  done: boolean;
  projectId?: string;
};

type Snapshot = {
  todayQueries: Array<[QueryKey, getTodayResponse | undefined]>;
  planKey?: QueryKey;
  planPrev?: getPlanResponse;
  taskKey: QueryKey;
  taskPrev?: getTaskResponse;
};

const computeStepStatus = (step: PlanStep): StepStatus => {
  const total = step.tasks.length;
  if (total === 0) return step.status;
  const doneCount = step.tasks.filter((t) => Boolean(t.doneAt)).length;
  if (doneCount === total) return 'done';
  if (doneCount > 0) return 'in_progress';
  return 'todo';
};

const patchPlan = (plan: Plan, taskId: string, doneAt: string | null): Plan => {
  let changed = false;
  let remainingMinutes = 0;
  let completedSteps = 0;

  const steps = plan.steps.map((step) => {
    const tasks = step.tasks.map((task) => {
      if (task.id !== taskId) return task;
      changed = true;
      return {...task, doneAt};
    });
    const nextStep: PlanStep = {...step, tasks};
    const status = computeStepStatus(nextStep);
    if (status === 'done') completedSteps += 1;
    for (const t of tasks) {
      if (!t.doneAt) remainingMinutes += t.minutes;
    }
    return {
      ...nextStep,
      status,
      completedAt: status === 'done' ? (step.completedAt ?? doneAt) : null
    };
  });

  if (!changed) return plan;
  return {...plan, steps, completedSteps, remainingMinutes};
};

const patchToday = (today: Today, taskId: string, doneAt: string | null): Today => {
  let changed = false;
  let deltaMinutes = 0;

  const items = today.items.map((item) => {
    let stepChanged = false;
    const tasks = item.step.tasks.map((task) => {
      if (task.id !== taskId) return task;
      const wasDone = Boolean(task.doneAt);
      const isDone = Boolean(doneAt);
      if (wasDone !== isDone) {
        deltaMinutes += isDone ? task.minutes : -task.minutes;
      }
      stepChanged = true;
      changed = true;
      return {...task, doneAt};
    });

    if (!stepChanged) return item;
    const nextStep: PlanStep = {...item.step, tasks};
    const status = computeStepStatus(nextStep);
    return {
      ...item,
      step: {
        ...nextStep,
        status,
        completedAt: status === 'done' ? (item.step.completedAt ?? doneAt) : null
      }
    };
  });

  if (!changed) return today;
  return {
    ...today,
    doneMinutes: Math.max(0, today.doneMinutes + deltaMinutes),
    items
  };
};

/**
 * Optimistically toggles a task's done state across Today, Plan, and Task caches,
 * rolling back on error and invalidating server state on settle.
 */
export const useToggleTaskDone = () => {
  const queryClient = useQueryClient();

  const mutation = useSetTaskDone<unknown, Snapshot>({
    mutation: {
      onMutate: async ({taskId, data}) => {
        const doneAt = data.done ? new Date().toISOString() : null;
        const taskKey = getGetTaskQueryKey(taskId);
        const taskPrev = queryClient.getQueryData<getTaskResponse>(taskKey);
        const projectId = taskPrev?.status === 200 ? taskPrev.data.projectId : undefined;
        const planKey = projectId ? getGetPlanQueryKey(projectId) : undefined;

        await Promise.all([
          queryClient.cancelQueries({queryKey: ['/api/today']}),
          queryClient.cancelQueries({queryKey: taskKey}),
          planKey ? queryClient.cancelQueries({queryKey: planKey}) : Promise.resolve()
        ]);

        const todayQueries = queryClient.getQueriesData<getTodayResponse>({queryKey: ['/api/today']});
        const planPrev = planKey ? queryClient.getQueryData<getPlanResponse>(planKey) : undefined;

        // Optimistically update Today caches.
        queryClient.setQueriesData<getTodayResponse>({queryKey: ['/api/today']}, (old) => {
          if (!old || old.status !== 200) return old;
          return {...old, data: patchToday(old.data, taskId, doneAt)};
        });

        // Optimistically update Task cache.
        if (taskPrev?.status === 200) {
          queryClient.setQueryData<getTaskResponse>(taskKey, {
            ...taskPrev,
            data: {...taskPrev.data, doneAt}
          });
        }

        // Optimistically update Plan cache(s).
        if (planKey && planPrev?.status === 200) {
          queryClient.setQueryData<getPlanResponse>(planKey, {
            ...planPrev,
            data: patchPlan(planPrev.data, taskId, doneAt)
          });
        } else {
          // Fallback: patch any cached plan query containing this task.
          const allPlans = queryClient.getQueriesData<getPlanResponse>({
            predicate: (query) => typeof query.queryKey[0] === 'string' && query.queryKey[0].endsWith('/plan')
          });
          for (const [key, res] of allPlans) {
            if (res?.status === 200) {
              const patched = patchPlan(res.data, taskId, doneAt);
              if (patched !== res.data) {
                queryClient.setQueryData<getPlanResponse>(key, {...res, data: patched});
              }
            }
          }
        }

        return {todayQueries, planKey, planPrev, taskKey, taskPrev};
      },
      onError: (_err, _vars, context) => {
        if (!context) return;
        for (const [key, data] of context.todayQueries) {
          queryClient.setQueryData(key, data);
        }
        if (context.planKey && context.planPrev) {
          queryClient.setQueryData(context.planKey, context.planPrev);
        }
        if (context.taskPrev) {
          queryClient.setQueryData(context.taskKey, context.taskPrev);
        }
      },
      onSettled: async (_data, _err, {taskId}) => {
        const taskRes = queryClient.getQueryData<getTaskResponse>(getGetTaskQueryKey(taskId));
        const projectId = taskRes?.status === 200 ? taskRes.data.projectId : undefined;

        await Promise.all([
          queryClient.invalidateQueries({queryKey: ['/api/today']}),
          queryClient.invalidateQueries({queryKey: getGetTaskQueryKey(taskId)}),
          projectId
            ? queryClient.invalidateQueries({queryKey: getGetPlanQueryKey(projectId)})
            : queryClient.invalidateQueries({
                predicate: (query) =>
                  typeof query.queryKey[0] === 'string' && query.queryKey[0].endsWith('/plan')
              }),
          projectId
            ? queryClient.invalidateQueries({queryKey: getGetProjectQueryKey(projectId)})
            : Promise.resolve(),
          queryClient.invalidateQueries({queryKey: getListProjectsQueryKey()})
        ]);
      }
    }
  });

  const toggle = ({taskId, done}: ToggleTaskVars) => mutation.mutate({taskId, data: {done}});
  const toggleAsync = ({taskId, done}: ToggleTaskVars) => mutation.mutateAsync({taskId, data: {done}});

  return {
    toggle,
    toggleAsync,
    isPending: mutation.isPending,
    pendingTaskId: mutation.isPending ? mutation.variables?.taskId : undefined,
    error: mutation.error
  };
};
