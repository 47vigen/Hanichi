import type {OnboardingQuestion} from './types';

/**
 * Onboarding question bank, shown one question per screen in this order.
 * Option values must match the enums in api/openapi.yaml (LearnerProfileInput).
 */
export const ONBOARDING_QUESTIONS: OnboardingQuestion[] = [
  {
    kind: 'single',
    field: 'studyHabit',
    title: 'معمولاً چقدر اهل مطالعه‌ای؟',
    subtitle: 'اینو می‌پرسیم تا بار برنامه‌ت رو با عادت همیشگیت هماهنگ کنیم.',
    options: [
      {
        value: 'light',
        label: 'کم',
        hint: 'گاهی کتاب یا متن رو ورق می‌زنی',
        emoji: '🌱'
      },
      {
        value: 'moderate',
        label: 'متوسط',
        hint: 'هر روز یه کم مطالعه داری',
        emoji: '📖'
      },
      {
        value: 'heavy',
        label: 'زیاد',
        hint: 'مطالعه جزو برنامه هر روزته',
        emoji: '📚'
      }
    ]
  },
  {
    kind: 'multi',
    field: 'preferredTimes',
    title: 'معمولاً چه وقت‌هایی درس می‌خونی؟',
    subtitle: 'می‌تونی چندتا رو انتخاب کنی؛ برنامه‌ت رو با ساعت‌های خالی‌ت می‌چینیم.',
    options: [
      {
        value: 'morning',
        label: 'صبح',
        hint: 'قبل از شروع روز',
        emoji: '🌅'
      },
      {
        value: 'noon',
        label: 'ظهر',
        hint: 'بین کار و استراحت',
        emoji: '☀️'
      },
      {
        value: 'evening',
        label: 'عصر',
        hint: 'بعد از کار یا مدرسه',
        emoji: '🌇'
      },
      {
        value: 'night',
        label: 'شب',
        hint: 'آخر شب که همه خوابن',
        emoji: '🌙'
      },
      {
        value: 'varies',
        label: 'هر وقت شد',
        hint: 'برنامه ثابت نداری',
        emoji: '🎲'
      }
    ]
  },
  {
    kind: 'single',
    field: 'dailyMinutes',
    title: 'روزی چقدر وقت می‌ذاری؟',
    subtitle: 'این عدد رو می‌پرسیم تا حجم هر روز برنامه‌ت واقعی و قابل انجام باشه.',
    options: [
      {
        value: 15,
        label: '۱۵ دقیقه',
        hint: 'یه کم، ولی هر روز',
        emoji: '⏱️'
      },
      {
        value: 30,
        label: '۳۰ دقیقه',
        hint: 'یه نیم‌ساعت مفید',
        emoji: '🕒'
      },
      {
        value: 60,
        label: '۱ ساعت',
        hint: 'روزی یه ساعت وقت می‌ذاری',
        emoji: '🕐'
      },
      {
        value: 90,
        label: '۹۰ دقیقه',
        hint: 'یک ساعت و نیم در روز',
        emoji: '🕑'
      },
      {
        value: 120,
        label: '۲ ساعت',
        hint: 'جلسه‌های طولانی‌تر دوس داری',
        emoji: '🕓'
      }
    ]
  },
  {
    kind: 'single',
    field: 'seriousness',
    title: 'این یادگیری رو چقدر جدی می‌گیری؟',
    subtitle: 'بدونیم چی تو ذهنته تا شدت و سرعت برنامه‌ت رو تنظیم کنیم.',
    options: [
      {
        value: 'curious',
        label: 'فقط کنجکاوم',
        hint: 'دوست دارم این موضوع رو بفهمم',
        emoji: '🔍'
      },
      {
        value: 'career',
        label: 'برای کار و پیشرفتم',
        hint: 'می‌خوام تو شغلم جلو بیفتم',
        emoji: '💼'
      },
      {
        value: 'deadline',
        label: 'امتحان یا مهلت نزدیک دارم',
        hint: 'تاریخش رو هم ازت می‌پرسیم',
        emoji: '🎯'
      }
    ]
  },
  {
    kind: 'single',
    field: 'structure',
    title: 'دوست داری برنامه‌ت چطور باشه؟',
    subtitle: 'اینجوری برنامه‌ت رو دقیقاً به سلیقه‌ت می‌چینیم.',
    options: [
      {
        value: 'structured',
        label: 'برنامه دقیق روزانه',
        hint: 'هر روز مشخصه چی بخونی',
        emoji: '🗓️'
      },
      {
        value: 'flexible',
        label: 'لیست پیشنهادی',
        hint: 'ترتیبش رو خودت انتخاب می‌کنی',
        emoji: '📋'
      }
    ]
  },
  {
    kind: 'multi',
    field: 'methods',
    title: 'چطور بهتر یاد می‌گیری؟',
    subtitle: 'می‌تونی چندتا رو بزنی؛ روش‌های یادگیری‌ت رو با اینا هماهنگ می‌کنیم.',
    options: [
      {
        value: 'reading',
        label: 'خوندن',
        hint: 'متن و مقاله دوست داری',
        emoji: '📄'
      },
      {
        value: 'examples',
        label: 'مثال دیدن',
        hint: 'با مثال واقعی زود جا می‌افته',
        emoji: '💡'
      },
      {
        value: 'practice',
        label: 'تمرین کردن',
        hint: 'با دست به آچار شدن یاد می‌گیری',
        emoji: '🏋️'
      },
      {
        value: 'qa',
        label: 'پرسش و پاسخ',
        hint: 'سؤال می‌پرسی تا جا بیفته',
        emoji: '💬'
      },
      {
        value: 'video',
        label: 'ویدیو',
        hint: 'دیدن و شنیدن برات بهتره',
        emoji: '🎬'
      }
    ]
  },
  {
    kind: 'tags',
    field: 'knownTopics',
    title: 'قبلاً چی‌ها رو بلدی؟',
    subtitle: 'اینو می‌پرسیم تا موضوع‌های جدید رو با چیزایی که می‌شناسی مقایسه کنیم.',
    placeholder: 'مثلاً React، پایتون…',
    suggestions: [
      'JavaScript',
      'TypeScript',
      'React',
      'Node.js',
      'Go',
      'Python',
      'SQL',
      'Git',
      'Docker',
      'Turborepo',
      'انگلیسی (پایه)',
      'انگلیسی (متوسط)',
      'HTML و CSS',
      'Next.js',
      'Rust',
      'ریاضی'
    ]
  }
];
