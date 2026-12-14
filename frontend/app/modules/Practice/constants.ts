import type {
  CardKindMetaMap,
  CardSourceMetaMap,
  CardStateMetaMap,
  CodeLanguageMetaMap,
  ExerciseStatusMetaMap,
  QuizStatusMetaMap,
  RatingMeta
} from './types';

/** Ordered FSRS rating buttons with Persian labels and keyboard shortcuts 1–4. */
export const RATING_OPTIONS: readonly RatingMeta[] = [
  {rating: 'again', label: 'دوباره', shortcut: '1', shortcutFa: '۱', tone: 'danger'},
  {rating: 'hard', label: 'سخت', shortcut: '2', shortcutFa: '۲', tone: 'neutral'},
  {rating: 'good', label: 'خوب', shortcut: '3', shortcutFa: '۳', tone: 'accent'},
  {rating: 'easy', label: 'آسون', shortcut: '4', shortcutFa: '۴', tone: 'success'}
] as const;

/** Labels and tones for FSRS card states. */
export const CARD_STATE_META: CardStateMetaMap = {
  new: {label: 'تازه', tone: 'accent'},
  learning: {label: 'در حال یادگیری', tone: 'ink'},
  review: {label: 'مرور', tone: 'success'},
  relearning: {label: 'مرور دوباره', tone: 'danger'}
};

/** Labels and tones for where a flashcard came from. */
export const CARD_SOURCE_META: CardSourceMetaMap = {
  manual: {label: 'دستی', tone: 'neutral'},
  annotation: {label: 'یادداشت', tone: 'neutral'},
  lesson: {label: 'درس', tone: 'accent'},
  document: {label: 'سند', tone: 'neutral'},
  concept: {label: 'مفهوم', tone: 'ink'},
  quiz: {label: 'آزمون', tone: 'danger'}
};

/** Labels for flashcard kinds. */
export const CARD_KIND_META: CardKindMetaMap = {
  basic: {label: 'پرسش و پاسخ', description: 'رو: سؤال یا نکته · پشت: جواب'},
  cloze: {label: 'جای خالی', description: 'کلمه‌ی مهم رو توی [[ ]] بذار'}
};

/** Status labels for today's quiz on Home and Project pages. */
export const QUIZ_STATUS_META: QuizStatusMetaMap = {
  none: {label: 'آماده شروع', tone: 'neutral'},
  pending: {label: 'در حال آماده‌شدن', tone: 'accent'},
  ready: {label: 'در حال انجام', tone: 'accent'},
  failed: {label: 'ناموفق', tone: 'danger'},
  completed: {label: 'انجام شد', tone: 'success'}
};

/** Shared AI configuration & quota error messages. */
export const AI_ERROR_COPY = {
  notConfigured: 'مدل هوش مصنوعی هنوز تنظیم نشده؛ از تنظیمات مدل‌ها یه کلید API اضافه کن.',
  awaitingAgent: 'این کار منتظر مدل متصل از طریق MCP است',
  mcpSettingsLink: 'اتصال MCP',
  quotaExceeded: 'سهمیه‌ی رایگان امروزت تموم شده؛ فردا برگرد یا کلید شخصی خودت رو وارد کن.',
  settingsLink: 'تنظیمات مدل‌ها',
  fallback: 'یه مشکل کوچیک پیش اومد؛ لطفاً دوباره تلاش کن.'
} as const;

/** Copy for the flashcard review session (`/review`). */
export const REVIEW_COPY = {
  pageTitle: 'مرور فلش‌کارت‌ها',
  backToToday: 'بازگشت به امروز',
  backToProject: 'بازگشت به پروژه',
  showAnswer: 'نمایش جواب',
  spaceHint: 'کلید Space',
  ratePrompt: 'چقدر راحت یادت اومد؟',
  remainingSuffix: 'کارت مونده',
  loadErrorTitle: 'دریافت کارت‌های مرور انجام نشد',
  retry: 'تلاش دوباره',
  emptyTitle: 'الان کارتی برای مرور نداری',
  emptyDescription: 'همه‌ی کارت‌های امروز رو مرور کردی یا هنوز کارتی نساختی. خیالت راحت!',
  emptyBackToday: 'برگشت به امروز',
  emptyViewCards: 'مشاهده‌ی فلش‌کارت‌ها',
  doneTitle: 'مرور امروزت تموم شد 🎉',
  doneReviewedPrefix: 'امروز',
  doneReviewedSuffix: 'کارت رو مرور کردی؛ آفرین به این استمرار!',
  doneBackToday: 'برگشت به امروز',
  doneViewCards: 'مدیریت کارت‌ها',
  menuLabel: 'گزینه‌های کارت',
  editCard: 'ویرایش کارت',
  suspendCard: 'تعلیق کارت',
  deleteCard: 'حذف کارت',
  deleteConfirmTitle: 'این کارت حذف بشه؟',
  deleteConfirmDescription: 'این کارت و سابقه‌ی مرورش برای همیشه پاک می‌شن.',
  deleteConfirmAction: 'بله، حذف کن',
  cancel: 'انصراف',
  save: 'ذخیره',
  saving: 'در حال ذخیره…',
  frontLabel: 'روی کارت',
  backLabel: 'پشت کارت',
  clozeBackOptional: 'توضیح اضافه (اختیاری)',
  clozeHelp: 'برای جای خالی، جواب رو توی دو کروشه بذار؛ مثلاً: پایتخت ایران [[تهران]] است.',
  suspendedNotice: 'کارت معلق شد و دیگه توی مرورها نمیاد.'
} as const;

/** Copy for the daily quiz (`/projects/$projectId/quiz`). */
export const QUIZ_COPY = {
  pageTitle: 'آزمون امروز',
  backToProject: 'بازگشت به پروژه',
  backToToday: 'برگشت به امروز',
  introTitle: 'آزمون امروز',
  introDescription:
    'سؤال‌های این آزمون از چیزهایی میاد که تا الان خوندی و به‌خصوص بخش‌هایی که علامت «خوب یاد نگرفتم» زدی. کوتاه و هدفمنده تا ببینی کجاها خوب جا افتاده.',
  introCta: 'شروع آزمون امروز',
  introStarting: 'داریم شروع می‌کنیم…',
  waitingTitle: 'داریم آزمون امروزت رو می‌چینیم',
  waitingHint: 'به محض اینکه آماده بشه خودش باز می‌شه؛ لازم نیست صفحه رو رفرش کنی.',
  waitingMessages: [
    'درس‌ها و چیزهایی که اخیراً خوندی رو مرور می‌کنیم',
    'بخش‌هایی که علامت «خوب یاد نگرفتم» زدی رو توی اولویت می‌ذاریم',
    'چند سؤال کوتاه و متنوع برات طراحی می‌کنیم',
    'تقریباً آماده‌ست؛ سؤال‌ها رو مرتب می‌کنیم'
  ],
  failedTitle: 'ساختن آزمون امروز نشد',
  failedFallback: 'یه مشکل کوچیک پیش اومد؛ اشکالی نداره، دوباره تلاش کن.',
  failedRetry: 'تلاش دوباره',
  loadErrorTitle: 'دریافت آزمون امروز انجام نشد',
  weakMarkChip: 'از علامت‌های تو',
  questionProgressPrefix: 'سؤال',
  of: 'از',
  submitAnswer: 'ثبت پاسخ',
  submitting: 'در حال بررسی…',
  nextItem: 'سؤال بعدی',
  finishQuiz: 'دیدن نتیجه',
  shortPlaceholder: 'پاسخت رو کوتاه و خودمونی بنویس…',
  shortLabel: 'پاسخ تو',
  clozeBlankPlaceholder: 'جواب…',
  gradingPending: 'داریم پاسخت رو بررسی می‌کنیم…',
  gradingFailed: 'بررسی این پاسخ با خطا روبه‌رو شد.',
  correctLabel: 'درست بود!',
  partialLabel: 'تا حدی درست بود',
  wrongLabel: 'نزدیک بود، ولی دقیق نبود',
  expectedAnswerLabel: 'پاسخ درست:',
  completedTitle: 'آزمون امروزت تموم شد',
  completedCardsNote:
    'موردهایی که کامل درست نبودن، خودکار به فلش‌کارت‌هات اضافه شدن تا توی مرورهای بعدی بهتر جا بیفتن.',
  completedReviewCta: 'مرور فلش‌کارت‌ها',
  completedTodayCta: 'برگشت به امروز'
} as const;

/** Copy for the project cards list (`/projects/$projectId/cards`). */
export const CARDS_COPY = {
  pageTitle: 'فلش‌کارت‌ها',
  backToProject: 'بازگشت به پروژه',
  startReview: 'مرور این پروژه',
  addCard: 'افزودن کارت',
  generateAi: 'ساخت با هوش مصنوعی',
  filterAll: 'همه',
  emptyTitle: 'هنوز فلش‌کارتی نساختی',
  emptyDescription:
    'می‌تونی خودت کارت اضافه کنی، با هوش مصنوعی از مفاهیم پروژه بسازی، یا هنگام خوندن متن ازش فلش‌کارت دربیاری.',
  emptyFiltered: 'کارتی با این وضعیت وجود نداره.',
  suspendedBadge: 'معلق',
  dueLabel: 'مرور بعدی:',
  editAction: 'ویرایش',
  suspendAction: 'تعلیق',
  unsuspendAction: 'فعال‌سازی دوباره',
  deleteAction: 'حذف',
  createDialogTitle: 'کارت جدید',
  editDialogTitle: 'ویرایش کارت',
  kindLabel: 'نوع کارت',
  frontPlaceholderBasic: 'سؤال یا مفهومی که می‌خوای یادت بمونه…',
  frontPlaceholderCloze: 'مثلاً: هوک [[useMemo]] مقدار محاسبه‌شده رو کش می‌کنه.',
  backPlaceholder: 'جواب یا توضیح کوتاه…',
  clozeSyntaxHelp: 'جواب‌ها رو داخل [[ ]] بذار؛ موقع مرور به‌صورت جای خالی نشون داده می‌شن.',
  aiDialogTitle: 'ساخت فلش‌کارت با هوش مصنوعی',
  aiDialogDescription:
    'مفاهیمی که می‌خوای ازشون کارت بسازیم رو انتخاب کن، یا بدون انتخاب بزن تا ۱۰ کارت از کل پروژه بسازیم.',
  aiNoConceptsNote: '۱۰ فلش‌کارت بر اساس محتوا و مفاهیم این پروژه برات ساخته می‌شه.',
  aiSelectAll: 'انتخاب همه',
  aiClearSelection: 'پاک کردن انتخاب',
  aiGenerateCta: 'ساخت فلش‌کارت‌ها',
  aiGeneratingTitle: 'داریم فلش‌کارت‌ها رو می‌نویسیم…',
  aiGeneratingSubtitle: 'چند لحظه صبر کن؛ به محض آماده شدن همین‌جا اضافه می‌شن.',
  aiReadyPrefix: 'فلش‌کارت تازه ساخته شد',
  aiFailedTitle: 'ساخت فلش‌کارت انجام نشد'
} as const;

/** Copy for entry points on Today, Project detail, AppBar, Sidebar, and Reader. */
export const ENTRY_COPY = {
  todaySectionTitle: 'تمرین امروز',
  reviewAll: 'مرور همه',
  reviewCards: 'مرور فلش‌کارت‌ها',
  todayQuiz: 'آزمون امروز',
  quizDone: 'آزمون انجام شد',
  dueSuffix: 'مرور',
  newSuffix: 'تازه',
  noCardsDue: 'کارت معوقی نداری',
  projectPanelTitle: 'تمرین',
  projectCardsLink: 'فلش‌کارت‌ها',
  projectReviewLink: 'مرور',
  projectQuizLink: 'آزمون امروز',
  projectExercisesLink: 'تمرین کد',
  sidebarCardsLabel: 'فلش‌کارت‌ها',
  readerMakeFlashcard: 'فلش‌کارت بساز',
  readerGenerating: 'در حال ساخت فلش‌کارت…',
  readerGeneratedSuffix: 'فلش‌کارت ساخته شد',
  readerViewCards: 'دیدن کارت‌ها',
  appBarDuePrefix: 'کارت برای مرور'
} as const;

/** Display metadata for supported in-browser code languages. */
export const CODE_LANGUAGE_META: CodeLanguageMetaMap = {
  javascript: {label: 'JavaScript', shortLabel: 'JS', tone: 'accent'},
  typescript: {label: 'TypeScript', shortLabel: 'TS', tone: 'ink'},
  python: {label: 'Python', shortLabel: 'PY', tone: 'success'}
};

/** Status labels for code exercises in lists and cards. */
export const EXERCISE_STATUS_META: ExerciseStatusMetaMap = {
  none: {label: 'ساخته نشده', tone: 'neutral'},
  pending: {label: 'در حال آماده‌شدن', tone: 'accent'},
  ready: {label: 'آماده', tone: 'success'},
  failed: {label: 'ناموفق', tone: 'danger'},
  not_applicable: {label: 'بدون کد', tone: 'neutral'}
};

/** Copy for code exercises, runner, review panel, and standalone exercises list. */
export const CODE_EXERCISE_COPY = {
  pageTitle: 'تمرین کد',
  backToProject: 'بازگشت به پروژه',
  backToExercises: 'بازگشت به تمرین‌های کد',
  newExercise: 'تمرین تازه',
  generateExercise: 'ساخت تمرین کد',
  retryGenerate: 'تلاش دوباره',
  waitingTitle: 'داریم تمرین کد رو برات آماده می‌کنیم',
  waitingHint: 'به محض اینکه آماده بشه خودش باز می‌شه؛ لازم نیست صفحه رو رفرش کنی.',
  waitingMessages: [
    'مفهوم این تمرین رو مرور می‌کنیم تا مسئله دقیق و کاربردی باشه',
    'کد اولیه و تست‌های خودکار رو می‌چینیم',
    'چند راهنمایی مرحله‌به‌مرحله برای وقت‌هایی که گیر کردی آماده می‌کنیم',
    'تقریباً آماده‌ست؛ آخرین بررسی‌ها رو انجام می‌دیم'
  ],
  failedTitle: 'ساختن تمرین کد انجام نشد',
  failedFallback: 'یه مشکل کوچیک پیش اومد؛ اشکالی نداره، دوباره تلاش کن.',
  noneTitle: 'تمرین کد هنوز ساخته نشده',
  noneDescription: 'بزن تا یه تمرین برنامه‌نویسی همراه با تست‌های خودکار برات آماده کنیم.',
  loadErrorTitle: 'دریافت تمرین کد انجام نشد',
  notFoundTitle: 'این تمرین پیدا نشد',
  runAction: 'اجرا',
  runningAction: 'در حال اجرا…',
  preparingPython: 'در حال آماده‌سازی پایتون…',
  runShortcutHint: 'Ctrl/⌘ + Enter',
  submitAction: 'ارسال برای بررسی',
  submittingAction: 'در حال ارسال…',
  resetStarter: 'بازگشت به کد اولیه',
  resetConfirmTitle: 'برگردی به کد اولیه؟',
  resetConfirmDescription: 'تغییراتی که الان توی ویرایشگر نوشتی پاک می‌شن و کد اولیه برمی‌گرده.',
  resetConfirmAction: 'بله، برگردون',
  hintAction: 'راهنمایی',
  nextHintAction: 'راهنمایی بعدی',
  hintsTitle: 'راهنمایی‌ها',
  hintsRemainingSuffix: 'راهنمایی مونده',
  revealSolution: 'دیدن جواب',
  solutionTitle: 'پاسخ پیشنهادی',
  solutionConfirmTitle: 'جواب رو ببینی؟',
  solutionConfirmDescription:
    'دیدن پاسخ پیشنهادی ثبت می‌شه و توی ارزیابی یادگیری به‌عنوان کمک در نظر گرفته می‌شه. مطمئنی؟',
  solutionConfirmAction: 'بله، جواب رو نشون بده',
  testsTitle: 'تست‌ها',
  testsCountPrefix: 'تست',
  passedOf: 'از',
  passedSuffix: 'تست قبول شد',
  allTestsPassed: 'همه‌ی تست‌ها قبول شدن',
  outputTitle: 'خروجی اجرا',
  outputEmpty: 'برای دیدن نتیجه‌ی تست‌ها و خروجی، دکمه‌ی «اجرا» رو بزن.',
  stdoutLabel: 'خروجی کنسول',
  errorLabel: 'خطا',
  durationMsSuffix: 'میلی‌ثانیه',
  reviewTitle: 'بررسی هوش مصنوعی',
  reviewPendingTitle: 'داریم کدت رو بررسی می‌کنیم…',
  reviewPendingSubtitle: 'دقت، تمیزی کد و قدم بعدی رو برات می‌نویسیم؛ چند ثانیه صبر کن.',
  reviewFailedTitle: 'بررسی کد با خطا روبه‌رو شد',
  scoreLabel: 'امتیاز این ارسال',
  submissionsTitle: 'تلاش‌های قبلی',
  submissionAttemptPrefix: 'تلاش',
  loadIntoEditor: 'باز کردن در ویرایشگر',
  taskNoteToggle: 'یادداشت شخصی (اختیاری)',
  taskNotePlaceholder: 'راه‌حل، نکته‌ها یا برداشتت از این تمرین را اینجا بنویس…',
  listEmptyTitle: 'هنوز تمرین کدی نساختی',
  listEmptyDescription:
    'می‌تونی از مفاهیم پروژه یا هر موضوع دلخواهی یه تمرین برنامه‌نویسی با تست خودکار و بررسی هوش مصنوعی بسازی.',
  deleteTitle: 'این تمرین حذف بشه؟',
  deleteDescription: 'این تمرین و همه‌ی ارسال‌هایش برای همیشه پاک می‌شن.',
  deleteConfirm: 'بله، حذف کن',
  deleteAction: 'حذف تمرین',
  createDialogTitle: 'ساخت تمرین کد تازه',
  createDialogDescription: 'مفاهیمی که می‌خوای تمرین کنی رو انتخاب کن یا موضوع دلخواهت رو بنویس.',
  createTopicLabel: 'موضوع دلخواه (اختیاری)',
  createTopicPlaceholder: 'مثلاً: فیلتر کردن لیست با useQuery یا بازگشتی روی درخت',
  createLanguageLabel: 'زبان برنامه‌نویسی (اختیاری)',
  createLanguageAuto: 'انتخاب خودکار',
  createConceptsLabel: 'مفاهیم پروژه (حداکثر ۵ مورد)',
  createCta: 'ساخت تمرین',
  createSubmitting: 'در حال ساخت…',
  latestScoreLabel: 'آخرین امتیاز',
  noSubmissionsYet: 'هنوز ارسالی نداشته',
  openExercise: 'باز کردن تمرین',
  draftSavedHint: 'پیش‌نویس خودکار ذخیره می‌شه'
} as const;
