import type {AttentionReason, StepStatus, TaskKind} from '@API/Proxy/types';

/** Badge variants available in @components/ui/Badge. */
export type Tone = 'neutral' | 'ink' | 'accent' | 'success' | 'danger';

/** How a task kind is shown on Today, the plan timeline and the task page. */
export type TaskKindMeta = {
  /** Short noun, e.g. «خواندن». */
  label: string;
  /** Call to action on the task page, e.g. «شروع خواندن». */
  action: string;
  /** Lucide icon name used by the UI (e.g. 'BookOpen'); the UI maps it to a component. */
  icon: 'BookOpen' | 'GraduationCap' | 'Dumbbell' | 'MessageCircleQuestion';
  tone: Tone;
};

/** A project card on Today that needs something before it has tasks. */
export type AttentionMeta = {title: string; description: string; cta: string; tone: Tone};

export type StepStatusMeta = {label: string; tone: Tone};

export type TaskKindMetaMap = Record<TaskKind, TaskKindMeta>;
export type AttentionMetaMap = Record<AttentionReason, AttentionMeta>;
export type StepStatusMetaMap = Record<StepStatus, StepStatusMeta>;
