import type {LearnerProfileInput} from '@API/Proxy/types';

/** Fields of the learner profile that onboarding asks about (knownTopics is a free-text tags step). */
export type ProfileField = Exclude<keyof LearnerProfileInput, 'deadline'>;

export type QuestionOption<V extends string | number = string | number> = {
  value: V;
  label: string;
  /** One short helper line under the label. */
  hint?: string;
  /** A single emoji shown in the option chip/card. */
  emoji?: string;
};

export type OnboardingQuestion =
  | {
      kind: 'single';
      field: 'studyHabit' | 'dailyMinutes' | 'seriousness' | 'structure';
      title: string;
      subtitle?: string;
      options: QuestionOption[];
    }
  | {
      kind: 'multi';
      field: 'preferredTimes' | 'methods';
      title: string;
      subtitle?: string;
      options: QuestionOption<string>[];
    }
  | {
      kind: 'tags';
      field: 'knownTopics';
      title: string;
      subtitle?: string;
      placeholder: string;
      /** Quick-pick suggestions shown as chips. */
      suggestions: string[];
    };
