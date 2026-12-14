import type {
  AnnotationKind,
  HighlightColor,
  QuestionMode,
  ReaderSettings,
  ReaderTheme
} from '@API/Proxy/types';

/** A labelled choice in the reading-settings panel. */
export type ChoiceMeta = {label: string; hint?: string};

export type ThemeMeta = ChoiceMeta & {emoji: string};

/** A selection-toolbar action or a notebook tab. */
export type KindMeta = {label: string; description: string};

export type QuestionModeMeta = {label: string; placeholder: string; pendingLabel: string};

export type ThemeMetaMap = Record<ReaderTheme, ThemeMeta>;
export type FaFontMetaMap = Record<ReaderSettings['faFont'], ChoiceMeta>;
export type LatinFontMetaMap = Record<ReaderSettings['latinFont'], ChoiceMeta>;
export type WidthMetaMap = Record<ReaderSettings['width'], ChoiceMeta>;
export type HighlightColorMetaMap = Record<HighlightColor, ChoiceMeta>;
export type AnnotationKindMetaMap = Record<AnnotationKind, KindMeta>;
export type QuestionModeMetaMap = Record<QuestionMode, QuestionModeMeta>;

/** Identifies the study content an annotation or AI question attaches to. */
export type ReadingTarget = {kind: 'document'; documentId: string} | {kind: 'lesson'; taskId: string};
