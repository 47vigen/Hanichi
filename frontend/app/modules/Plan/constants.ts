import type {AttentionMetaMap, StepStatusMetaMap, TaskKindMetaMap} from './types';

// Placeholder: filled in by a delegate.
export const TASK_KIND_META: TaskKindMetaMap = {
  read: {label: 'خواندن', action: '', icon: 'BookOpen', tone: 'neutral'},
  lesson: {label: 'درس', action: '', icon: 'GraduationCap', tone: 'accent'},
  exercise: {label: 'تمرین', action: '', icon: 'Dumbbell', tone: 'ink'},
  recap: {label: 'مرور', action: '', icon: 'MessageCircleQuestion', tone: 'success'}
};

export const STEP_STATUS_META: StepStatusMetaMap = {
  todo: {label: '', tone: 'neutral'},
  in_progress: {label: '', tone: 'accent'},
  done: {label: '', tone: 'success'}
};

export const ATTENTION_META: AttentionMetaMap = {
  sources_processing: {title: '', description: '', cta: '', tone: 'neutral'},
  needs_assessment: {title: '', description: '', cta: '', tone: 'accent'},
  assessment_in_progress: {title: '', description: '', cta: '', tone: 'accent'},
  needs_plan: {title: '', description: '', cta: '', tone: 'accent'},
  plan_generating: {title: '', description: '', cta: '', tone: 'neutral'},
  plan_failed: {title: '', description: '', cta: '', tone: 'danger'},
  finished: {title: '', description: '', cta: '', tone: 'success'}
};

/** Shown when every task of today is done (one is picked at random). */
export const TODAY_DONE_MESSAGES: string[] = [];

/** Rotating lines while the plan is being written. */
export const PLAN_WAITING_MESSAGES: string[] = [];

/** Rotating lines while a lesson is being written. */
export const LESSON_WAITING_MESSAGES: string[] = [];
