import {atomWithStorage, createJSONStorage} from 'jotai/utils';

import type {AnswerConfidence, SelfRating} from '@API/Proxy/types';

export type SelfCheckDraft = Record<string, SelfRating>;

export type AnswerDraftItem = {
  choiceIndex: number | null;
  text: string | null;
  dontKnow: boolean;
  confidence?: AnswerConfidence;
};

export type AnswersDraft = {
  answers: Record<string, AnswerDraftItem>;
  step: number;
};

export const INITIAL_SELF_CHECK_DRAFT: SelfCheckDraft = {};

export const INITIAL_ANSWERS_DRAFT: AnswersDraft = {
  answers: {},
  step: 0
};

const selfCheckAtomCache = new Map<string, ReturnType<typeof atomWithStorage<SelfCheckDraft>>>();
const answersAtomCache = new Map<string, ReturnType<typeof atomWithStorage<AnswersDraft>>>();

/** Returns a sessionStorage-backed atom for a specific assessment's self-check ratings. */
export const getSelfCheckDraftAtom = (assessmentId: string) => {
  const existing = selfCheckAtomCache.get(assessmentId);
  if (existing) return existing;

  const storage = createJSONStorage<SelfCheckDraft>(() => window.sessionStorage);
  const next = atomWithStorage<SelfCheckDraft>(
    `hanichi:assessment:self-check:${assessmentId}`,
    INITIAL_SELF_CHECK_DRAFT,
    storage,
    {getOnInit: true}
  );
  selfCheckAtomCache.set(assessmentId, next);
  return next;
};

/** Returns a sessionStorage-backed atom for a specific assessment's answers and current step. */
export const getAnswersDraftAtom = (assessmentId: string) => {
  const existing = answersAtomCache.get(assessmentId);
  if (existing) return existing;

  const storage = createJSONStorage<AnswersDraft>(() => window.sessionStorage);
  const next = atomWithStorage<AnswersDraft>(
    `hanichi:assessment:answers:${assessmentId}`,
    INITIAL_ANSWERS_DRAFT,
    storage,
    {getOnInit: true}
  );
  answersAtomCache.set(assessmentId, next);
  return next;
};
