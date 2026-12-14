import type {
  AnnotationKindMetaMap,
  FaFontMetaMap,
  HighlightColorMetaMap,
  LatinFontMetaMap,
  QuestionModeMetaMap,
  ThemeMetaMap,
  WidthMetaMap
} from './types';

/** How each reading theme is shown in the settings panel. */
export const THEME_META: ThemeMetaMap = {
  light: {label: 'روشن', emoji: '☀️', hint: 'برای روز و نور زیاد'},
  sepia: {label: 'کاغذی', emoji: '📜', hint: 'حس کاغذ، نرم و آرام'},
  night: {label: 'شب', emoji: '🌙', hint: 'برای شب و نور کم'},
  contrast: {label: 'کنتراست بالا', emoji: '🌗', hint: 'متن پررنگ‌تر و خواناتر'},
  green: {label: 'سبز چشم‌نواز', emoji: '🌿', hint: 'نرم و راحت برای چشم'}
};

/** How each Persian font choice is shown in the settings panel. */
export const FA_FONT_META: FaFontMetaMap = {
  pelak: {label: 'پلاک', hint: 'خوانا و ساده'},
  vazirmatn: {label: 'وزیرمتن', hint: 'مدرن و نرم'},
  iranyekanx: {label: 'ایران‌یکان X', hint: 'رسمی و پرکاربرد'},
  yekanbakh: {label: 'یکان بخ', hint: 'گرد و صمیمی'},
  peyda: {label: 'پیدا', hint: 'تمیز و امروزی'},
  dana: {label: 'دانا', hint: 'روان برای متن بلند'}
};

/** How each Latin font choice is shown in the settings panel. */
export const LATIN_FONT_META: LatinFontMetaMap = {
  inter: {label: 'Inter', hint: 'تمیز و امروزی'},
  literata: {label: 'Literata', hint: 'مناسب متن‌های طولانی'},
  system: {label: 'فونت سیستم', hint: 'آشنا روی هر دستگاهی'}
};

/** How each text-column width choice is shown in the settings panel. */
export const WIDTH_META: WidthMetaMap = {
  narrow: {label: 'باریک', hint: 'تمرکز بیشتر، خط‌های کوتاه‌تر'},
  medium: {label: 'معمولی', hint: 'متعادل و راحت برای بیشتر متن‌ها'},
  wide: {label: 'پهن', hint: 'خط‌های بلندتر و صفحه‌ی خلوت‌تر'}
};

/** How the notebook-style ruled-lines toggle is shown in the settings panel. */
export const RULED_LINES_META = {
  label: 'خط‌کشی دفتری',
  hint: 'خط‌های کمرنگ بین سطرها، برای تمرکز بیشتر'
} as const;

/** Target language choices for the document translate button. */
export const TRANSLATE_TO_META = {
  fa: {label: 'فارسی'},
  en: {label: 'انگلیسی'}
} as const;

/** How each highlight colour is shown in the selection toolbar. */
export const HIGHLIGHT_COLOR_META: HighlightColorMetaMap = {
  yellow: {label: 'زرد'},
  green: {label: 'سبز'},
  blue: {label: 'آبی'},
  pink: {label: 'صورتی'},
  orange: {label: 'نارنجی'}
};

/** How each annotation kind is shown in the selection toolbar and the notebook. */
export const ANNOTATION_KIND_META: AnnotationKindMetaMap = {
  highlight: {label: 'هایلایت', description: 'بخش‌های مهم رو رنگی کن تا راحت پیداشون کنی'},
  note: {label: 'یادداشت', description: 'یه یادداشت کوتاه برای همین بخش بنویس'},
  weak: {label: 'خوب یاد نگرفتم', description: 'بعداً توی آزمون، بیشتر درباره‌ش سؤال می‌پرسیم'},
  reread: {label: 'بعداً دوباره بخوان', description: 'فردا توی صفحه‌ی امروز دوباره نشونت می‌دیم'}
};

/** How each AI question mode is shown under a selection. */
export const QUESTION_MODE_META: QuestionModeMetaMap = {
  ask: {
    label: 'بپرس',
    placeholder: 'درباره‌ی این بخش چی می‌خوای بدونی؟',
    pendingLabel: 'دارم جوابت رو آماده می‌کنم…'
  },
  explain: {
    label: 'توضیح بده',
    placeholder: 'این بخش رو کامل و ساده توضیح می‌دیم',
    pendingLabel: 'دارم توضیحش رو می‌نویسم…'
  },
  simplify: {
    label: 'ساده کن',
    placeholder: 'یه نسخه‌ی ساده‌تر از این بخش می‌گیری',
    pendingLabel: 'دارم ساده‌ترش می‌کنم…'
  },
  translate: {
    label: 'ترجمه کن',
    placeholder: 'ترجمه‌ی این بخش رو می‌بینی',
    pendingLabel: 'دارم ترجمه‌ش می‌کنم…'
  }
};

/** Shown in the notebook when the document has no notes yet. */
export const EMPTY_NOTEBOOK_TEXT =
  'هنوز یادداشتی ثبت نکرده‌ای؛ بخشی از متن را انتخاب کن یا همین بالا یک یادداشت آزاد بنویس.';

/** Shown under the selection toolbar the first time (one line). */
export const SELECTION_TIP = 'بخشی از متن رو انتخاب کن تا هایلایت کنی، یادداشت بذاری یا سؤال بپرسی.';
