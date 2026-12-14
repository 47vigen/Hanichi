import {useAnnotations} from './useAnnotations';

/**
 * Convenience wrapper around `useAnnotations` for document targets.
 */
export function useDocumentAnnotations(documentId: string, projectId: string) {
  return useAnnotations({kind: 'document', documentId}, projectId);
}
