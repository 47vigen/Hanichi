import {atom} from 'jotai';

import type {LearnerProfileInput} from '@API/Proxy/types';

export type OnboardingDraft = Partial<LearnerProfileInput>;

export const INITIAL_ONBOARDING_DRAFT: OnboardingDraft = {
  knownTopics: []
};

export const onboardingDraftAtom = atom<OnboardingDraft>(INITIAL_ONBOARDING_DRAFT);
export const onboardingStepAtom = atom<number>(0);
