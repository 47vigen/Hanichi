import type {OnboardingQuestion} from './types';

/**
 * Onboarding question bank, shown one question per screen in this order.
 * Option values must match the enums in api/openapi.yaml (LearnerProfileInput).
 * PLACEHOLDER: the full Persian copy is being written in a separate task; the UI must work for any list.
 */
export const ONBOARDING_QUESTIONS: OnboardingQuestion[] = [
  {
    kind: 'single',
    field: 'studyHabit',
    title: 'چقدر اهل مطالعه‌ای؟',
    options: [
      {value: 'light', label: 'کم'},
      {value: 'moderate', label: 'متوسط'},
      {value: 'heavy', label: 'زیاد'}
    ]
  }
];
