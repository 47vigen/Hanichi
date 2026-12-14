import {useQueryClient} from '@tanstack/react-query';
import {useCallback} from 'react';

import {
  getListDocumentAnnotationsQueryKey,
  getListProjectAnnotationsQueryKey,
  useCreateAnnotation,
  useDeleteAnnotation,
  useListDocumentAnnotations,
  useUpdateAnnotation
} from '@API/Proxy/endpoints/reader/reader';
import {getGetTodayQueryKey} from '@API/Proxy/endpoints/today/today';
import type {Annotation, AnnotationCreate, AnnotationUpdate} from '@API/Proxy/types';

type AnnotationsCache = {
  status: 200;
  data: Annotation[];
  headers: Headers;
};

/**
 * Manages a document's annotations with optimistic updates and cache invalidation
 * across document, project notebook, and Today reread lists.
 */
export function useDocumentAnnotations(documentId: string, projectId: string) {
  const queryClient = useQueryClient();
  const listQuery = useListDocumentAnnotations(documentId);
  const createMutation = useCreateAnnotation();
  const updateMutation = useUpdateAnnotation();
  const deleteMutation = useDeleteAnnotation();

  const listKey = getListDocumentAnnotationsQueryKey(documentId);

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
        documentId,
        projectId,
        kind: input.kind,
        color: input.color ?? (input.kind === 'highlight' || input.kind === 'note' ? 'yellow' : null),
        selector: input.selector,
        body: input.body ?? null,
        resolvedAt: null,
        createdAt: now,
        updatedAt: now
      };

      if (previous?.status === 200) {
        const nextList = [...previous.data, optimistic].sort((a, b) => a.selector.start - b.selector.start);
        queryClient.setQueryData<AnnotationsCache>(listKey, {...previous, data: nextList});
      }

      try {
        const res = await createMutation.mutateAsync({documentId, data: input});
        await invalidateRelated();
        return res.status === 201 ? res.data : null;
      } catch (error) {
        if (previous) queryClient.setQueryData(listKey, previous);
        throw error;
      }
    },
    [createMutation, documentId, invalidateRelated, listKey, projectId, queryClient]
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
    isMutating: createMutation.isPending || updateMutation.isPending || deleteMutation.isPending
  };
}
