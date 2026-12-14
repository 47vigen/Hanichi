import type {
  AnnotationKindMetaMap,
  FaFontMetaMap,
  HighlightColorMetaMap,
  LatinFontMetaMap,
  QuestionModeMetaMap,
  ThemeMetaMap,
  WidthMetaMap
} from './types';

// Placeholder: filled in by a delegate.
export const THEME_META: ThemeMetaMap = {
  light: {label: 'روشن', emoji: ''},
  sepia: {label: 'کاغذی', emoji: ''},
  night: {label: 'شب', emoji: ''},
  contrast: {label: 'کنتراست بالا', emoji: ''},
  green: {label: 'سبز چشم‌نواز', emoji: ''}
};

export const FA_FONT_META: FaFontMetaMap = {pelak: {label: 'پلاک'}, vazirmatn: {label: 'وزیرمتن'}};

export const LATIN_FONT_META: LatinFontMetaMap = {
  inter: {label: 'Inter'},
  literata: {label: 'Literata'},
  system: {label: ''}
};

export const WIDTH_META: WidthMetaMap = {narrow: {label: ''}, medium: {label: ''}, wide: {label: ''}};

export const HIGHLIGHT_COLOR_META: HighlightColorMetaMap = {
  yellow: {label: ''},
  green: {label: ''},
  blue: {label: ''},
  pink: {label: ''},
  orange: {label: ''}
};

export const ANNOTATION_KIND_META: AnnotationKindMetaMap = {
  highlight: {label: '', description: ''},
  note: {label: '', description: ''},
  weak: {label: 'خوب یاد نگرفتم', description: ''},
  reread: {label: 'بعداً دوباره بخوان', description: ''}
};

export const QUESTION_MODE_META: QuestionModeMetaMap = {
  ask: {label: 'بپرس', placeholder: '', pendingLabel: ''},
  explain: {label: 'توضیح بده', placeholder: '', pendingLabel: ''},
  simplify: {label: 'ساده کن', placeholder: '', pendingLabel: ''},
  translate: {label: 'ترجمه کن', placeholder: '', pendingLabel: ''}
};

/** Shown in the notebook when the document has no notes yet. */
export const EMPTY_NOTEBOOK_TEXT = '';

/** Shown under the selection toolbar the first time (one line). */
export const SELECTION_TIP = '';
