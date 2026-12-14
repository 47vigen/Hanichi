import type {AttentionMetaMap, StepStatusMetaMap, TaskKindMetaMap} from './types';

/** How each task kind is shown as a button and card on Today and the task page. */
export const TASK_KIND_META: TaskKindMetaMap = {
  read: {label: 'خواندن', action: 'شروع خواندن', icon: 'BookOpen', tone: 'neutral'},
  lesson: {label: 'درس', action: 'شروع درس', icon: 'GraduationCap', tone: 'accent'},
  exercise: {label: 'تمرین', action: 'شروع تمرین', icon: 'Dumbbell', tone: 'ink'},
  recap: {label: 'مرور', action: 'شروع مرور', icon: 'MessageCircleQuestion', tone: 'success'}
};

/** How each plan step status is shown on the plan timeline. */
export const STEP_STATUS_META: StepStatusMetaMap = {
  todo: {label: 'در پیش', tone: 'neutral'},
  in_progress: {label: 'در حال انجام', tone: 'accent'},
  done: {label: 'تمام شد', tone: 'success'}
};

/** What a Today project card needs before it has tasks for today. */
export const ATTENTION_META: AttentionMetaMap = {
  sources_processing: {
    title: 'منابع‌ت رو داریم می‌خونیم',
    description: 'فقط کمی مونده؛ به محض اینکه آماده بشن، می‌تونی تست سطح بدی.',
    cta: 'در حال خواندن...',
    tone: 'neutral'
  },
  needs_assessment: {
    title: 'آماده‌ای سطحت رو بسنجیم؟',
    description: 'یه تست کوتاه ازت می‌گیریم تا برنامه‌ت دقیقاً برای سطح خودت چیده بشه.',
    cta: 'شروع تست سطح',
    tone: 'accent'
  },
  assessment_in_progress: {
    title: 'تست سطح نیمه‌کاره مونده',
    description: 'یه کم مونده تا سطحت کامل مشخص بشه؛ ادامه بده تا برنامه‌ت آماده بشه.',
    cta: 'ادامه تست سطح',
    tone: 'accent'
  },
  needs_plan: {
    title: 'حالا نوبت ساختن برنامه‌ته',
    description: 'بر اساس سطحت یه برنامه شخصی برات می‌چینیم تا قدم‌به‌قدم جلو بری.',
    cta: 'ساختن برنامه',
    tone: 'accent'
  },
  plan_generating: {
    title: 'برنامه‌ت داره آماده می‌شه',
    description: 'داریم قدم‌های یادگیری‌ت رو می‌چینیم؛ فقط کمی صبر کن.',
    cta: 'در حال آماده‌شدن...',
    tone: 'neutral'
  },
  plan_failed: {
    title: 'ساختن برنامه نشد',
    description: 'یه مشکل کوچیک پیش اومد؛ اشکالی نداره، دوباره تلاش کن.',
    cta: 'تلاش دوباره',
    tone: 'danger'
  },
  finished: {
    title: 'برنامه‌ت رو کامل کردی 🎉',
    description: 'آفرین! همه قدم‌های این برنامه رو تموم کردی؛ به خودت افتخار کن.',
    cta: 'مشاهده برنامه',
    tone: 'success'
  }
};

/** Shown when every task of today is done (one is picked at random). */
export const TODAY_DONE_MESSAGES: string[] = [
  'آفرین! همه کارهای امروزت رو تموم کردی 🎉',
  'کار امروزت کامل شد؛ خسته نباشی!',
  'یه روز دیگه جلو رفتی؛ آفرین به این پشتکار!',
  'همه کارهای امروز انجام شد؛ حالا وقت استراحته',
  'عالیه! امروزت رو با موفقیت تموم کردی',
  'قدم امروزت رو برداشتی؛ همین قدم‌های کوچیک فرق می‌سازن',
  'کارها تموم شدن؛ برو یه نفسی تازه کن',
  'امروز هم به برنامه‌ت وفادار موندی، آفرین!'
];

/** Rotating lines while the plan is being written. */
export const PLAN_WAITING_MESSAGES: string[] = [
  'بر اساس سطحت، قدم‌های یادگیری‌ت رو می‌چینیم',
  'داریم برنامه رو طوری می‌بندیم که هر روز یه قدم جلو بری',
  'یه کم صبر کن؛ برنامه شخصی‌ت رو مرتب می‌کنیم',
  'قدم‌ها رو پشت سر هم می‌چینیم که راحت پیش بری',
  'حجم هر روز رو طوری تنظیم می‌کنیم که واقعی و انجام‌پذیر باشه',
  'تقریباً آماده‌ست؛ برنامه‌ت رو نهایی می‌کنیم'
];

/** Rotating lines while a lesson is being written. */
export const LESSON_WAITING_MESSAGES: string[] = [
  'بر اساس سطحت، یه درس کوتاه و شخصی برات می‌نویسیم',
  'مثال‌های مناسب رو جمع می‌کنیم تا بهتر جا بیفته',
  'یه کم صبر کن؛ درس رو ساده و روان می‌کنیم',
  'نکته‌های اصلی رو انتخاب می‌کنیم و مرتبشون می‌کنیم',
  'داریم درس رو طوری می‌چینیم که سریع متوجه بشی',
  'تقریباً تمومه؛ درس‌ت رو آماده می‌کنیم'
];
