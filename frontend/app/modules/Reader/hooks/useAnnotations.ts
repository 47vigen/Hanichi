import {useQueryClient} from '@tanstack/react-query';
import {useCallback} from 'react';

import {
  getListDocumentAnnotationsQueryKey,
  getListProjectAnnotationsQueryKey,
  getListTaskAnnotationsQueryKey,
  useCreateAnnotation,
  useCreateTaskAnnotation,
  useDeleteAnnotation,
  useListDocumentAnnotations,
  useListTaskAnnotations,
  useUpdateAnnotation
} from '@API/Proxy/endpoints/reader/reader';
import {getGetTodayQueryKey} from '@API/Proxy/endpoints/today/today';
import type {Annotation, AnnotationCreate, AnnotationUpdate} from '@API/Proxy/types';

import type {ReadingTarget} from '../types';

type AnnotationsCache = {
  status: 200;
  data: Annotation[];
  headers: Headers;
};

export function sortAnnotations(list: Annotation[]): Annotation[] {
  return [...list].sort((a, b) => {
    if (!a.selector && !b.selector) {
      return b.createdAt.localeCompare(a.createdAt);
    }
    if (!a.selector) return -1;
    if (!b.selector) return 1;
    return a.selector.start - b.selector.start;
  });
}

export function getAnnotationsQueryKey(target: ReadingTarget) {
  return target.kind === 'document'
    ? getListDocumentAnnotationsQueryKey(target.documentId)
    : getListTaskAnnotationsQueryKey(target.taskId);
}

/**
 * Manages a document's or lesson's annotations with optimistic updates and cache invalidation
 * across target, project notebook, and Today reread lists.
 */
export function useAnnotations(target: ReadingTarget, projectId: string, options?: {enabled?: boolean}) {
  const enabled = options?.enabled ?? true;
  const queryClient = useQueryClient();

  const isDoc = target.kind === 'document';
  const documentId = isDoc ? target.documentId : '';
  const taskId = isDoc ? '' : target.taskId;

  const docListQuery = useListDocumentAnnotations(documentId, {
    query: {enabled: enabled && isDoc && Boolean(documentId)}
  });
  const taskListQuery = useListTaskAnnotations(taskId, {
    query: {enabled: enabled && !isDoc && Boolean(taskId)}
  });
  const listQuery = isDoc ? docListQuery : taskListQuery;

  const createDocMutation = useCreateAnnotation();
  const createTaskMutation = useCreateTaskAnnotation();
  const updateMutation = useUpdateAnnotation();
  const deleteMutation = useDeleteAnnotation();

  const listKey = isDoc
    ? getListDocumentAnnotationsQueryKey(documentId)
    : getListTaskAnnotationsQueryKey(taskId);

  const invalidateRelated = useCallback(async () => {
    await Promise.all([
      queryClient.invalidateQueries({queryKey: listKey}),
      queryClient.invalidateQueries({queryKey: getListProjectAnnotationsQueryKey(projectId)}),
      queryClient.invalidateQueries({queryKey: getGetTodayQueryKey()})
    ]);
  }, [listKey, projectId, queryClient]);

  const createAnnotation = useCallback(
    async (input: AnnotationCreate) => {
      await queryClient.cancelQueries({queryKey: listKey});
      const previous = queryClient.getQueryData<AnnotationsCache>(listKey);

      const now = new Date().toISOString();
      const optimistic: Annotation = {
        id: `temp-${crypto.randomUUID()}`,
        documentId: isDoc ? documentId : null,
        taskId: isDoc ? null : taskId,
        translationLang: input.translationLang ?? null,
        projectId,
        kind: input.kind,
        color: input.color ?? (input.kind === 'highlight' || input.kind === 'note' ? 'yellow' : null),
        selector: input.selector ?? null,
        body: input.body ?? null,
        resolvedAt: null,
        createdAt: now,
        updatedAt: now
      };

      if (previous?.status === 200) {
        const nextList = sortAnnotations([...previous.data, optimistic]);
        queryClient.setQueryData<AnnotationsCache>(listKey, {...previous, data: nextList});
      }

      try {
        const res = isDoc
          ? await createDocMutation.mutateAsync({documentId, data: input})
          : await createTaskMutation.mutateAsync({taskId, data: input});
        await invalidateRelated();
        return res.status === 201 ? res.data : null;
      } catch (error) {
        if (previous) queryClient.setQueryData(listKey, previous);
        throw error;
      }
    },
    [
      createDocMutation,
      createTaskMutation,
      documentId,
      invalidateRelated,
      isDoc,
      listKey,
      projectId,
      queryClient,
      taskId
    ]
  );

  const updateAnnotation = useCallback(
    async (annotationId: string, data: AnnotationUpdate) => {
      await queryClient.cancelQueries({queryKey: listKey});
      const previous = queryClient.getQueryData<AnnotationsCache>(listKey);

      if (previous?.status === 200) {
        const now = new Date().toISOString();
        const nextList = previous.data.map((ann) => {
          if (ann.id !== annotationId) return ann;
          return {
            ...ann,
            color: data.color !== undefined ? data.color : ann.color,
            body: data.body !== undefined ? data.body : ann.body,
            resolvedAt: data.resolved !== undefined ? (data.resolved ? now : null) : ann.resolvedAt,
            updatedAt: now
          };
        });
        queryClient.setQueryData<AnnotationsCache>(listKey, {...previous, data: nextList});
      }

      try {
        const res = await updateMutation.mutateAsync({annotationId, data});
        await invalidateRelated();
        return res.status === 200 ? res.data : null;
      } catch (error) {
        if (previous) queryClient.setQueryData(listKey, previous);
        throw error;
      }
    },
    [invalidateRelated, listKey, queryClient, updateMutation]
  );

  const deleteAnnotation = useCallback(
    async (annotationId: string) => {
      await queryClient.cancelQueries({queryKey: listKey});
      const previous = queryClient.getQueryData<AnnotationsCache>(listKey);

      if (previous?.status === 200) {
        const nextList = previous.data.filter((ann) => ann.id !== annotationId);
        queryClient.setQueryData<AnnotationsCache>(listKey, {...previous, data: nextList});
      }

      try {
        await deleteMutation.mutateAsync({annotationId});
        await invalidateRelated();
      } catch (error) {
        if (previous) queryClient.setQueryData(listKey, previous);
        throw error;
      }
    },
    [deleteMutation, invalidateRelated, listKey, queryClient]
  );

  const annotations = listQuery.data?.status === 200 ? listQuery.data.data : [];

  return {
    annotations,
    isPending: listQuery.isPending,
    error: listQuery.error,
    refetch: listQuery.refetch,
    createAnnotation,
    updateAnnotation,
    deleteAnnotation,
    isMutating:
      createDocMutation.isPending ||
      createTaskMutation.isPending ||
      updateMutation.isPending ||
      deleteMutation.isPending
  };
}
