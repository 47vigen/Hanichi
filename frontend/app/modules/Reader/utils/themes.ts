import type {CSSProperties} from 'react';

import type {HighlightColor, ReaderSettings, ReaderTheme, TranslationLang} from '@API/Proxy/types';

export const DEFAULT_READER_SETTINGS: ReaderSettings = {
  theme: 'light',
  faFont: 'iranyekanx',
  latinFont: 'inter',
  fontSize: 17,
  lineHeight: 1.9,
  width: 'medium',
  ruled: false,
  translateTo: 'fa'
};

export const APPEARANCE_STORAGE_KEY = 'hanichi:appearance-settings';

export type ThemeSwatch = {
  bg: string;
  text: string;
  accent: string;
  swatchRing: string;
};

/**
 * Preview swatch colours for the theme picker buttons.
 * Actual theme palettes live once in `app/app.css` under `@theme` and `html[data-theme="..."]`.
 */
export const THEME_SWATCHES: Record<ReaderTheme, ThemeSwatch> = {
  light: {bg: '#f6f2ea', text: '#1d1b22', accent: '#e8590c', swatchRing: '#d5cbb9'},
  sepia: {bg: '#f3ebd8', text: '#382c1e', accent: '#b85214', swatchRing: '#cbb996'},
  night: {bg: '#16181d', text: '#e6e8ee', accent: '#f28749', swatchRing: '#444b5a'},
  contrast: {bg: '#ffffff', text: '#000000', accent: '#a83600', swatchRing: '#000000'},
  green: {bg: '#e7f0e6', text: '#1c2b20', accent: '#236b3e', swatchRing: '#a9c5a4'}
};

export const HIGHLIGHT_DOT_COLORS: Record<HighlightColor, string> = {
  yellow: '#eab308',
  green: '#22c55e',
  blue: '#3b82f6',
  pink: '#ec4899',
  orange: '#f97316'
};

export const HIGHLIGHT_COLORS: HighlightColor[] = ['yellow', 'green', 'blue', 'pink', 'orange'];

export const WIDTH_MAP: Record<ReaderSettings['width'], string> = {
  narrow: '68ch',
  medium: '80ch',
  wide: '100%'
};

export const READER_WIDTH_CH = WIDTH_MAP;

const VALID_THEMES = new Set<ReaderTheme>(['light', 'sepia', 'night', 'contrast', 'green']);
const VALID_FA_FONTS = new Set<ReaderSettings['faFont']>([
  'pelak',
  'vazirmatn',
  'iranyekanx',
  'yekanbakh',
  'peyda',
  'dana'
]);

export const FA_FONT_FAMILY: Record<ReaderSettings['faFont'], string> = {
  pelak: "'PelakFA'",
  vazirmatn: "'Vazirmatn Variable'",
  iranyekanx: "'Hanichi IRANYekanX'",
  yekanbakh: "'Hanichi YekanBakh'",
  peyda: "'Hanichi Peyda'",
  dana: "'Hanichi Dana'"
};
const VALID_LATIN_FONTS = new Set<ReaderSettings['latinFont']>(['inter', 'literata', 'system']);
const VALID_WIDTHS = new Set<ReaderSettings['width']>(['narrow', 'medium', 'wide']);
const VALID_TRANSLATE_TO = new Set<TranslationLang>(['fa', 'en']);

/**
 * Builds the app & reading font stack: Latin font first so Latin glyphs use Inter/Literata
 * while Persian glyphs fall through to Pelak or Vazirmatn.
 * When `latinFont === 'system'`, the Persian font comes first so system Arabic fonts do not override it.
 */
export function buildReaderFontStack(
  faFont: ReaderSettings['faFont'],
  latinFont: ReaderSettings['latinFont']
): string {
  // Licensed fonts may be missing on a self-hosted server; fall back to Pelak, then the bundled Vazirmatn.
  const faStack = [
    ...new Set([FA_FONT_FAMILY[faFont] ?? "'PelakFA'", "'PelakFA'", "'Vazirmatn Variable'"])
  ].join(', ');

  if (latinFont === 'inter') {
    return `'Inter Variable', 'Inter', ${faStack}, ui-sans-serif, system-ui, sans-serif`;
  }
  if (latinFont === 'literata') {
    return `'Literata Variable', 'Literata', ${faStack}, Georgia, serif`;
  }
  return `${faStack}, ui-sans-serif, system-ui, sans-serif`;
}

/**
 * Reader-scoped CSS variables derived from global theme tokens (single source of truth in `app.css`)
 * plus the user's typography and reading-column settings.
 */
export function buildReaderStyleVars(settings: ReaderSettings): CSSProperties {
  const fontStack = buildReaderFontStack(settings.faFont, settings.latinFont);
  const maxWidth = WIDTH_MAP[settings.width] ?? WIDTH_MAP.medium;

  return {
    '--reader-bg': 'var(--color-paper)',
    '--reader-bg-translucent': 'color-mix(in srgb, var(--color-paper) 92%, transparent)',
    '--reader-surface': 'var(--color-surface)',
    '--reader-text': 'var(--color-ink)',
    '--reader-muted': 'var(--color-ink-soft)',
    '--reader-line': 'var(--color-line)',
    '--reader-accent': 'var(--color-accent)',
    '--reader-accent-soft': 'var(--color-accent-soft)',
    '--reader-font': fontStack,
    '--reader-font-size': `${settings.fontSize}px`,
    '--reader-line-height': String(settings.lineHeight),
    '--reader-max-width': maxWidth
  } as CSSProperties;
}

/** Applies theme, fonts, and reading CSS variables to `<html>`. */
export function applyAppearanceToDocument(settings: ReaderSettings): void {
  if (typeof document === 'undefined') return;
  const root = document.documentElement;
  const fontStack = buildReaderFontStack(settings.faFont, settings.latinFont);
  const maxWidth = WIDTH_MAP[settings.width] ?? WIDTH_MAP.medium;

  root.dataset.theme = settings.theme;
  root.dataset.ruled = settings.ruled ? 'true' : 'false';
  // Text size and line height only affect reading content (via --reader-*), never the app UI.
  root.style.removeProperty('font-size');
  root.style.setProperty('--font-sans', fontStack);
  root.style.setProperty('--reader-font', fontStack);
  root.style.setProperty('--reader-font-size', `${settings.fontSize}px`);
  root.style.setProperty('--reader-line-height', String(settings.lineHeight));
  root.style.setProperty('--reader-max-width', maxWidth);
}

/** Reads the last-saved appearance settings from localStorage (validated against defaults). */
export function readStoredAppearance(): ReaderSettings | null {
  if (typeof window === 'undefined') return null;
  try {
    const raw = window.localStorage.getItem(APPEARANCE_STORAGE_KEY);
    if (!raw) return null;
    const parsed = JSON.parse(raw) as Partial<ReaderSettings>;
    if (!parsed || typeof parsed !== 'object') return null;

    return {
      theme: parsed.theme && VALID_THEMES.has(parsed.theme) ? parsed.theme : DEFAULT_READER_SETTINGS.theme,
      faFont:
        parsed.faFont && VALID_FA_FONTS.has(parsed.faFont) ? parsed.faFont : DEFAULT_READER_SETTINGS.faFont,
      latinFont:
        parsed.latinFont && VALID_LATIN_FONTS.has(parsed.latinFont)
          ? parsed.latinFont
          : DEFAULT_READER_SETTINGS.latinFont,
      fontSize:
        typeof parsed.fontSize === 'number' && Number.isFinite(parsed.fontSize)
          ? Math.min(28, Math.max(14, Math.round(parsed.fontSize)))
          : DEFAULT_READER_SETTINGS.fontSize,
      lineHeight:
        typeof parsed.lineHeight === 'number' && Number.isFinite(parsed.lineHeight)
          ? Math.round(Math.min(2.4, Math.max(1.4, parsed.lineHeight)) * 10) / 10
          : DEFAULT_READER_SETTINGS.lineHeight,
      width: parsed.width && VALID_WIDTHS.has(parsed.width) ? parsed.width : DEFAULT_READER_SETTINGS.width,
      ruled: typeof parsed.ruled === 'boolean' ? parsed.ruled : Boolean(DEFAULT_READER_SETTINGS.ruled),
      translateTo:
        parsed.translateTo && VALID_TRANSLATE_TO.has(parsed.translateTo)
          ? parsed.translateTo
          : DEFAULT_READER_SETTINGS.translateTo
    };
  } catch {
    return null;
  }
}

export function writeStoredAppearance(settings: ReaderSettings): void {
  if (typeof window === 'undefined') return;
  try {
    window.localStorage.setItem(APPEARANCE_STORAGE_KEY, JSON.stringify(settings));
  } catch {
    // Ignore quota or private-browsing storage errors.
  }
}

let latinFontsLoaded = false;

/** Lazily loads Inter and Literata variable fonts once needed. */
export function loadReaderLatinFonts(): void {
  if (latinFontsLoaded) return;
  latinFontsLoaded = true;
  void Promise.all([import('@fontsource-variable/inter'), import('@fontsource-variable/literata')]);
}

/** Synchronously applies cached appearance before React mounts to prevent theme flash. */
export function applyStoredAppearance(): void {
  const stored = readStoredAppearance();
  if (!stored) return;
  applyAppearanceToDocument(stored);
  if (stored.latinFont === 'inter' || stored.latinFont === 'literata') {
    loadReaderLatinFonts();
  }
}
