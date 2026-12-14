import {useQueryClient} from '@tanstack/react-query';
import {useCallback, useEffect, useRef, useState} from 'react';

import {
  getGetReviewQueueQueryKey,
  getListCardsQueryKey,
  useGenerateCards,
  useGetCardBatch
} from '@API/Proxy/endpoints/practice/practice';
import {getGetTodayQueryKey} from '@API/Proxy/endpoints/today/today';
import type {CardBatch, CardGenerateInput} from '@API/Proxy/types';

import {ApiError} from '@libs/Http';

export type CardBatchPhase = 'idle' | 'submitting' | 'pending' | 'ready' | 'failed';

export type UseGenerateCardsBatchResult = {
  generate: (input: CardGenerateInput) => Promise<void>;
  reset: () => void;
  phase: CardBatchPhase;
  batch: CardBatch | undefined;
  error: ApiError | null;
  errorMessage: string | null;
};

/**
 * Triggers AI card generation (`generateCards`) and polls `getCardBatch` every 2.5s
 * until the batch reaches `ready` or `failed`, then invalidates card/review/today queries.
 */
export const useGenerateCardsBatch = (projectId: string): UseGenerateCardsBatchResult => {
  const queryClient = useQueryClient();
  const [batchId, setBatchId] = useState<string | null>(null);
  const [initialBatch, setInitialBatch] = useState<CardBatch | undefined>(undefined);
  const [submitError, setSubmitError] = useState<ApiError | null>(null);
  const invalidatedBatchRef = useRef<string | null>(null);

  const generateMutation = useGenerateCards();

  const batchQuery = useGetCardBatch(batchId ?? '', {
    query: {
      enabled: Boolean(batchId),
      refetchInterval: (query) => {
        const res = query.state.data;
        if (res?.status !== 200) return 2500;
        return res.data.status === 'pending' ? 2500 : false;
      }
    }
  });

  const batch = batchQuery.data?.status === 200 ? batchQuery.data.data : initialBatch;

  useEffect(() => {
    if (!batch || batch.status !== 'ready') return;
    if (invalidatedBatchRef.current === batch.id) return;
    invalidatedBatchRef.current = batch.id;

    void queryClient.invalidateQueries({queryKey: getListCardsQueryKey(projectId)});
    void queryClient.invalidateQueries({queryKey: getGetReviewQueueQueryKey()});
    void queryClient.invalidateQueries({queryKey: getGetTodayQueryKey()});
  }, [batch, projectId, queryClient]);

  const generate = useCallback(
    async (input: CardGenerateInput) => {
      setSubmitError(null);
      setBatchId(null);
      setInitialBatch(undefined);
      invalidatedBatchRef.current = null;

      try {
        const res = await generateMutation.mutateAsync({projectId, data: input});
        if (res.status === 202) {
          setInitialBatch(res.data);
          setBatchId(res.data.id);
        }
      } catch (err) {
        if (err instanceof ApiError) {
          setSubmitError(err);
        } else {
          setSubmitError(new ApiError(500, {message: 'ارسال درخواست با خطا روبه‌رو شد.'}));
        }
      }
    },
    [generateMutation, projectId]
  );

  const reset = useCallback(() => {
    setSubmitError(null);
    setBatchId(null);
    setInitialBatch(undefined);
    invalidatedBatchRef.current = null;
  }, []);

  const error = submitError ?? (batchQuery.error instanceof ApiError ? batchQuery.error : null);

  let phase: CardBatchPhase = 'idle';
  if (generateMutation.isPending) {
    phase = 'submitting';
  } else if (submitError) {
    phase = 'failed';
  } else if (batch) {
    phase = batch.status;
  } else if (batchId) {
    phase = batchQuery.error ? 'failed' : 'pending';
  }

  const errorMessage =
    batch?.status === 'failed' ? batch.error?.trim() || null : error ? error.message : null;

  return {generate, reset, phase, batch, error, errorMessage};
};
