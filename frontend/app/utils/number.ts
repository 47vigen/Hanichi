/** Formats a number using Persian digits (e.g. 12 -> «۱۲»). */
export const toFaNumber = (value: number): string => value.toLocaleString('fa-IR');

const FA_DIGITS = ['۰', '۱', '۲', '۳', '۴', '۵', '۶', '۷', '۸', '۹'] as const;

/** Replaces ASCII digits in a string with Persian digits (useful for formatted dates). */
export const toFaDigits = (value: string): string =>
  value.replace(/\d/g, (digit) => FA_DIGITS[Number(digit)]);

/** Formats a duration in minutes as a natural Persian string (e.g. «۲۵ دقیقه» or «۱ ساعت و ۱۵ دقیقه»). */
export const formatMinutesFa = (minutes: number): string => {
  const safe = Math.max(0, Math.round(minutes));
  if (safe < 60) return `${toFaNumber(safe)} دقیقه`;
  const hours = Math.floor(safe / 60);
  const rem = safe % 60;
  if (rem === 0) return `${toFaNumber(hours)} ساعت`;
  return `${toFaNumber(hours)} ساعت و ${toFaNumber(rem)} دقیقه`;
};
