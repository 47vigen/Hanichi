import type {LevelMetaMap, MasteryMetaMap, SelfRatingMetaMap, WaitingMessages} from './types';

/** How each self-rating («بلدم» / «یه چیزایی» / «بلد نیستم») is shown. */
export const SELF_RATING_META: SelfRatingMetaMap = {
  know: {
    label: 'بلدم',
    hint: 'می‌تونی راحت توضیحش بدی و مثال بزنی',
    emoji: '✅'
  },
  some: {
    label: 'یه چیزایی',
    hint: 'یه چیزایی یادته، ولی هنوز کامل جا نیفتاده',
    emoji: '🤏'
  },
  none: {
    label: 'بلد نیستم',
    hint: 'هنوز باهاش آشنا نیستی؛ از صفر یادش می‌گیری',
    emoji: '🌱'
  }
};

/** How a mastery level is shown on the result concept map. */
export const MASTERY_META: MasteryMetaMap = {
  none: {
    label: 'هنوز شروع نکردی',
    description: 'نقطه شروع خوبیه؛ این مفهوم رو از پایه باهات کار می‌کنیم.',
    tone: 'neutral'
  },
  weak: {
    label: 'یه کم بلدی',
    description: 'یه آشنایی خیلی کلی داری؛ با مرور و مثال، سریع‌تر جاش می‌کنی.',
    tone: 'danger'
  },
  partial: {
    label: 'نصف‌ونیمه بلدی',
    description: 'اصل ماجرا دستته؛ با کمی تمرین و مرور، کامل‌ترش می‌کنی.',
    tone: 'accent'
  },
  solid: {
    label: 'خوب بلدی',
    description: 'این مفهوم رو خوب گرفتی؛ حالا می‌تونی بری سراغ موضوع بعدی.',
    tone: 'success'
  }
};

/** How the overall learner level is shown on the result page. */
export const LEVEL_META: LevelMetaMap = {
  beginner: {
    label: 'تازه‌کار',
    description: 'اشکالی نداره؛ از پایه و قدم‌به‌قدم باهات جلو می‌ریم.',
    emoji: '🌱'
  },
  intermediate: {
    label: 'در حال پیشرفت',
    description: 'یه پایه خوب داری؛ حالا وقتشه عمیق‌تر بری و کم‌کم قوی‌تر شی.',
    emoji: '🌿'
  },
  advanced: {
    label: 'حرفه‌ای',
    description: 'پایه‌ت قویه؛ دیگه می‌تونی سراغ چالش‌های سخت‌تر بری و جلوتر بری.',
    emoji: '🎯'
  }
};

/** Rotating friendly lines shown while each assessment stage runs. */
export const WAITING_MESSAGES: WaitingMessages = {
  mapping: [
    'داریم منابع رو می‌خونیم تا نقشه یادگیری‌ت رو بچینیم',
    'مفاهیم اصلی رو پیدا می‌کنیم و به هم وصلشون می‌کنیم',
    'یه نقشه کلی از چیزایی که قراره یاد بگیری می‌سازیم',
    'مرتب می‌کنیم ببینیم هر مفهوم به کدوم یکی وصله',
    'داریم ترتیب یادگیری رو طوری می‌چینیم که راحت جلو بری',
    'هنوز اول راهیم؛ داریم نقشه رو کامل‌تر می‌کنیم'
  ],
  questioning: [
    'بر اساس چیزایی که خودت گفتی، سؤال می‌سازیم',
    'سؤال‌ها رو طوری می‌چینیم که دقیقاً سطح تو رو نشون بدن',
    'برای هر مفهوم، چند سؤال کوتاه و هدفمند آماده می‌کنیم',
    'سؤال‌ها رو برات شخصی‌سازی می‌کنیم',
    'یه کم صبر کن؛ سؤال‌های مناسب سطحت رو نهایی می‌کنیم',
    'ساختار سؤال‌ها رو مرتب می‌کنیم تا راحت جواب بدی'
  ],
  grading: [
    'جواب‌هات رو بررسی می‌کنیم',
    'داریم هر جواب رو با دقت چک می‌کنیم',
    'نتیجه هر مفهوم رو جدا جدا مشخص می‌کنیم',
    'یه کم مونده؛ سطح کلیت رو جمع‌بندی می‌کنیم',
    'همه چی رو کنار هم می‌ذاریم تا نتیجه‌ت آماده بشه',
    'تقریباً تمومه؛ نتیجه‌ت رو برات مرتب می‌کنیم'
  ]
};
