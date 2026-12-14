import type {LevelMetaMap, MasteryMetaMap, SelfRatingMetaMap, WaitingMessages} from './types';

// Placeholder: filled in by a delegate.
export const SELF_RATING_META: SelfRatingMetaMap = {
  know: {label: 'بلدم', hint: '', emoji: '✅'},
  some: {label: 'یه چیزایی', hint: '', emoji: '🤏'},
  none: {label: 'بلد نیستم', hint: '', emoji: '🌱'}
};

export const MASTERY_META: MasteryMetaMap = {
  none: {label: '', description: '', tone: 'neutral'},
  weak: {label: '', description: '', tone: 'danger'},
  partial: {label: '', description: '', tone: 'accent'},
  solid: {label: '', description: '', tone: 'success'}
};

export const LEVEL_META: LevelMetaMap = {
  beginner: {label: '', description: '', emoji: ''},
  intermediate: {label: '', description: '', emoji: ''},
  advanced: {label: '', description: '', emoji: ''}
};

export const WAITING_MESSAGES: WaitingMessages = {mapping: [], questioning: [], grading: []};
