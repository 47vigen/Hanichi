import type {CardKind, CardSource, CardState, QuizStatus, Rating} from '@API/Proxy/types';

export type BadgeTone = 'neutral' | 'ink' | 'accent' | 'success' | 'danger';

export type RatingMeta = {
  rating: Rating;
  label: string;
  shortcut: '1' | '2' | '3' | '4';
  shortcutFa: string;
  tone: BadgeTone;
};

export type CardStateMeta = {
  label: string;
  tone: BadgeTone;
};

export type CardSourceMeta = {
  label: string;
  tone: BadgeTone;
};

export type CardKindMeta = {
  label: string;
  description: string;
};

export type QuizStatusMeta = {
  label: string;
  tone: BadgeTone;
};

export type CardStateMetaMap = Record<CardState, CardStateMeta>;
export type CardSourceMetaMap = Record<CardSource, CardSourceMeta>;
export type CardKindMetaMap = Record<CardKind, CardKindMeta>;
export type QuizStatusMetaMap = Record<QuizStatus, QuizStatusMeta>;
