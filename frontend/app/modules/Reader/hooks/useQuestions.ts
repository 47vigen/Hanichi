import {useQueryClient} from '@tanstack/react-query';
import {useCallback} from 'react';

import {
  getListDocumentQuestionsQueryKey,
  getListTaskQuestionsQueryKey,
  useAskDocument,
  useAskTask,
  useDeleteQuestion,
  useListDocumentQuestions,
  useListTaskQuestions
} from '@API/Proxy/endpoints/reader/reader';
import type {DocQuestion, QuestionCreate} from '@API/Proxy/types';

import type {ReadingTarget} from '../types';

export type QuestionsCache = {
  status: 200;
  data: DocQuestion[];
  headers: Headers;
};

export function getQuestionsQueryKey(target: ReadingTarget) {
  return target.kind === 'document'
    ? getListDocumentQuestionsQueryKey(target.documentId)
    : getListTaskQuestionsQueryKey(target.taskId);
}

/**
 * Target-aware hook for listing, asking, and deleting AI Q&A items on a document or lesson.
 */
export function useQuestions(target: ReadingTarget, options?: {enabled?: boolean}) {
  const enabled = options?.enabled ?? true;
  const queryClient = useQueryClient();

  const isDoc = target.kind === 'document';
  const documentId = isDoc ? target.documentId : '';
  const taskId = isDoc ? '' : target.taskId;

  const docListQuery = useListDocumentQuestions(documentId, {
    query: {enabled: enabled && isDoc && Boolean(documentId)}
  });
  const taskListQuery = useListTaskQuestions(taskId, {
    query: {enabled: enabled && !isDoc && Boolean(taskId)}
  });
  const listQuery = isDoc ? docListQuery : taskListQuery;

  const askDocMutation = useAskDocument();
  const askTaskMutation = useAskTask();
  const deleteMutation = useDeleteQuestion();

  const listKey = isDoc ? getListDocumentQuestionsQueryKey(documentId) : getListTaskQuestionsQueryKey(taskId);

  const ask = useCallback(
    async (payload: QuestionCreate) => {
      const res = isDoc
        ? await askDocMutation.mutateAsync({documentId, data: payload})
        : await askTaskMutation.mutateAsync({taskId, data: payload});

      if (res.status === 202) {
        queryClient.setQueryData<QuestionsCache>(listKey, (prev) => {
          if (!prev || prev.status !== 200) {
            return {status: 200, data: [res.data], headers: res.headers};
          }
          return {...prev, data: [res.data, ...prev.data]};
        });
      }
      await queryClient.invalidateQueries({queryKey: listKey});
      return res;
    },
    [askDocMutation, askTaskMutation, documentId, isDoc, listKey, queryClient, taskId]
  );

  const deleteQuestion = useCallback(
    async (questionId: string) => {
      const prev = queryClient.getQueryData<QuestionsCache>(listKey);
      if (prev?.status === 200) {
        queryClient.setQueryData<QuestionsCache>(listKey, {
          ...prev,
          data: prev.data.filter((q) => q.id !== questionId)
        });
      }
      try {
        await deleteMutation.mutateAsync({questionId});
        await queryClient.invalidateQueries({queryKey: listKey});
      } catch (err) {
        if (prev) queryClient.setQueryData(listKey, prev);
        throw err;
      }
    },
    [deleteMutation, listKey, queryClient]
  );

  const questions = listQuery.data?.status === 200 ? listQuery.data.data : [];

  return {
    questions,
    isPending: listQuery.isPending,
    isAsking: askDocMutation.isPending || askTaskMutation.isPending,
    ask,
    deleteQuestion,
    listKey
  };
}
