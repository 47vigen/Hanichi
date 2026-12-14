export type HeatmapRangeKey = 'year' | '6m' | '3m';

export type ChartWindowDays = 14 | 30;

export const HEATMAP_RANGE_OPTIONS: ReadonlyArray<{key: HeatmapRangeKey; label: string; days: number}> = [
  {key: 'year', label: 'سال', days: 364},
  {key: '6m', label: '۶ ماه', days: 179},
  {key: '3m', label: '۳ ماه', days: 89}
];

export const CHART_WINDOW_OPTIONS: ReadonlyArray<{days: ChartWindowDays; label: string}> = [
  {days: 14, label: '۱۴ روز'},
  {days: 30, label: '۳۰ روز'}
];

export const PROGRESS_COPY = {
  navLabel: 'پیشرفت',
  pageTitle: 'پیشرفت',
  pageSubtitle: 'روند مطالعه‌ی روزانه، پیوستگی و جایگاه هر پروژه',
  filterLabel: 'پروژه',
  allProjects: 'همه‌ی پروژه‌ها',

  todayLabel: 'امروز',
  todayGoalPrefix: 'هدف روزانه:',
  todayGoalReached: 'هدف امروز کامل شد',
  weekLabel: 'این هفته',
  weekSubtext: '۷ روز اخیر',
  monthLabel: 'این ماه',
  monthSubtext: '۳۰ روز اخیر',
  streakLabel: 'زنجیره‌ی مطالعه',
  streakUnit: 'روز پشت سر هم',
  streakEmpty: 'شروع زنجیره از امروز',
  streakLongestPrefix: 'بیشترین:',
  streakTodayPending: 'امروز هنوز ثبت نشده',
  dayUnit: 'روز',

  heatmapTitle: 'تقویم مطالعه',
  heatmapActiveDaysSuffix: 'روز فعال در این بازه',
  heatmapAriaLabel: 'تقویم فعالیت مطالعه',

  chartTitle: 'مطالعه‌ی روزانه',
  chartGoalLinePrefix: 'هدف روزانه:',
  chartTodayLabel: 'امروز',
  chartEmpty: 'هنوز زمان مطالعه‌ای در این بازه ثبت نشده است.',

  projectsTitle: 'پیشرفت پروژه‌ها',
  projectsEmpty: 'هنوز پروژه‌ای برای نمایش پیشرفت وجود ندارد.',
  projectNoPlan: 'هنوز برنامه‌ای ساخته نشده',
  projectEstimatedFinishPrefix: 'تخمین پایان:',
  projectTimeSpentPrefix: 'زمان مطالعه:',
  projectNoTimeYet: 'هنوز زمانی ثبت نشده',
  projectAllStepsDone: 'همه‌ی قدم‌ها کامل شده',

  loadErrorTitle: 'دریافت آمار پیشرفت انجام نشد',
  retry: 'تلاش دوباره',

  homeHeatmapTitle: '۳ ماه اخیر',
  homeFullProgressLink: 'پیشرفت کامل',

  projectPanelTitle: 'پیشرفت پروژه',
  projectPanelFullLink: 'جزئیات پیشرفت'
} as const;
