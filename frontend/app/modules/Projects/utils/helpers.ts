import {toFaNumber} from '@utils/number';

export const MAX_PDF_BYTES = 50 * 1024 * 1024;

/** True when trimmed input is a single http(s) URL without whitespace. */
export const isSingleHttpUrl = (value: string): boolean => {
  const trimmed = value.trim();
  if (!trimmed || /\s/.test(trimmed)) return false;
  try {
    const parsed = new URL(trimmed);
    return parsed.protocol === 'http:' || parsed.protocol === 'https:';
  } catch {
    return false;
  }
};

/** Validates a selected PDF file on the client before upload. Returns a Persian error or null. */
export const validatePdfFile = (file: File): string | null => {
  const isPdfType = file.type === 'application/pdf';
  const isPdfExt = file.name.toLowerCase().endsWith('.pdf');
  if (!isPdfType && !isPdfExt) {
    return 'فقط فایل‌های PDF پشتیبانی می‌شوند.';
  }
  if (file.size > MAX_PDF_BYTES) {
    return 'حجم فایل نباید بیشتر از ۵۰ مگابایت باشد.';
  }
  if (file.size === 0) {
    return 'فایل انتخاب‌شده خالی است.';
  }
  return null;
};

/** Strips trailing .pdf extension for deriving a default goal from an uploaded PDF file. */
export const stripPdfExtension = (fileName: string): string => {
  const cleaned = fileName.replace(/\.pdf$/i, '').trim();
  return cleaned || fileName;
};

/** Formats byte size in Persian digits (KB / MB). */
export const formatFileSizeFa = (bytes: number): string => {
  if (bytes < 1024) return `${toFaNumber(bytes)} بایت`;
  if (bytes < 1024 * 1024) {
    return `${toFaNumber(Math.max(1, Math.round(bytes / 1024)))} کیلوبایت`;
  }
  const mb = Math.round((bytes / (1024 * 1024)) * 10) / 10;
  return `${mb.toLocaleString('fa-IR', {maximumFractionDigits: 1})} مگابایت`;
};

/** Estimates reading minutes from character count (~1000 chars/min, minimum 1). */
export const estimateReadingMinutes = (charCount: number): number =>
  Math.max(1, Math.round(charCount / 1000));

/** Human-friendly label for a document language code. */
export const formatLangLabel = (lang?: string | null): string | null => {
  if (!lang) return null;
  const code = lang.toLowerCase().split('-')[0];
  switch (code) {
    case 'fa':
      return 'فارسی';
    case 'en':
      return 'انگلیسی';
    case 'ar':
      return 'عربی';
    case 'de':
      return 'آلمانی';
    case 'fr':
      return 'فرانسوی';
    default:
      return lang.toUpperCase();
  }
};
