/** Formats a number using Persian digits (e.g. 12 -> «۱۲»). */
export const toFaNumber = (value: number): string => value.toLocaleString('fa-IR');
