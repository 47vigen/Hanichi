const rtf = new Intl.RelativeTimeFormat('fa', {numeric: 'auto'});

const UNITS: Array<[Intl.RelativeTimeFormatUnit, number]> = [
  ['year', 365 * 24 * 60 * 60],
  ['month', 30 * 24 * 60 * 60],
  ['week', 7 * 24 * 60 * 60],
  ['day', 24 * 60 * 60],
  ['hour', 60 * 60],
  ['minute', 60]
];

/** Formats an ISO timestamp as a short Persian relative date (e.g. «۲ ساعت پیش», «دیروز»). */
export const formatRelativeTimeFa = (iso: string): string => {
  const time = Date.parse(iso);
  if (Number.isNaN(time)) return '';

  const diffSeconds = Math.round((time - Date.now()) / 1000);
  if (Math.abs(diffSeconds) < 45) return 'همین الان';

  for (const [unit, secondsInUnit] of UNITS) {
    if (Math.abs(diffSeconds) >= secondsInUnit) {
      return rtf.format(Math.round(diffSeconds / secondsInUnit), unit);
    }
  }
  return rtf.format(diffSeconds, 'second');
};
