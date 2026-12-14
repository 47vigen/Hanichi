import type {AssessmentStage, LearnerLevel, Mastery, SelfRating} from '@API/Proxy/types';

/** Badge variants available in @components/ui/Badge. */
export type Tone = 'neutral' | 'ink' | 'accent' | 'success' | 'danger';

/** How a self-check option is shown («بلدم» / «یه چیزایی» / «بلد نیستم»). */
export type SelfRatingMeta = {label: string; hint: string; emoji: string};

/** How a mastery level is shown on the result concept map. */
export type MasteryMeta = {label: string; description: string; tone: Tone};

/** How the overall learner level is shown on the result page. */
export type LevelMeta = {label: string; description: string; emoji: string};

/** Rotating friendly lines shown while a background stage runs. */
export type WaitingMessages = Record<AssessmentStage, string[]>;

export type SelfRatingMetaMap = Record<SelfRating, SelfRatingMeta>;
export type MasteryMetaMap = Record<Mastery, MasteryMeta>;
export type LevelMetaMap = Record<LearnerLevel, LevelMeta>;
