import type {CSSProperties} from 'react';

import type {HighlightColor, ReaderSettings, ReaderTheme} from '@API/Proxy/types';

export const DEFAULT_READER_SETTINGS: ReaderSettings = {
  theme: 'light',
  faFont: 'pelak',
  latinFont: 'inter',
  fontSize: 17,
  lineHeight: 1.9,
  width: 'medium'
};

export type ReaderPalette = {
  bg: string;
  bgTranslucent: string;
  surface: string;
  text: string;
  muted: string;
  line: string;
  accent: string;
  accentSoft: string;
  swatchRing: string;
  highlights: Record<HighlightColor, string>;
  weakBg: string;
  weakUnderline: string;
  rereadBg: string;
  rereadUnderline: string;
  isDark: boolean;
};

export const READER_PALETTES: Record<ReaderTheme, ReaderPalette> = {
  light: {
    bg: '#f8f5ef',
    bgTranslucent: 'rgba(248, 245, 239, 0.92)',
    surface: '#fffdf9',
    text: '#1d1b22',
    muted: '#5e5a66',
    line: '#e6dfd3',
    accent: '#e8590c',
    accentSoft: '#fde7d8',
    swatchRing: '#d5cbb9',
    highlights: {
      yellow: 'rgba(250, 204, 21, 0.34)',
      green: 'rgba(74, 222, 128, 0.28)',
      blue: 'rgba(96, 165, 250, 0.28)',
      pink: 'rgba(244, 114, 182, 0.26)',
      orange: 'rgba(251, 146, 60, 0.30)'
    },
    weakBg: 'rgba(220, 38, 38, 0.09)',
    weakUnderline: 'rgba(220, 38, 38, 0.65)',
    rereadBg: 'rgba(37, 99, 235, 0.09)',
    rereadUnderline: 'rgba(37, 99, 235, 0.65)',
    isDark: false
  },
  sepia: {
    bg: '#f3ebd8',
    bgTranslucent: 'rgba(243, 235, 216, 0.92)',
    surface: '#faf4e6',
    text: '#382c1e',
    muted: '#73614a',
    line: '#dfd2b8',
    accent: '#b85214',
    accentSoft: '#f2dcc4',
    swatchRing: '#cbb996',
    highlights: {
      yellow: 'rgba(234, 179, 8, 0.34)',
      green: 'rgba(34, 197, 94, 0.24)',
      blue: 'rgba(59, 130, 246, 0.24)',
      pink: 'rgba(236, 72, 153, 0.22)',
      orange: 'rgba(234, 88, 12, 0.26)'
    },
    weakBg: 'rgba(185, 28, 28, 0.10)',
    weakUnderline: 'rgba(185, 28, 28, 0.68)',
    rereadBg: 'rgba(29, 78, 216, 0.09)',
    rereadUnderline: 'rgba(29, 78, 216, 0.65)',
    isDark: false
  },
  night: {
    bg: '#16181d',
    bgTranslucent: 'rgba(22, 24, 29, 0.92)',
    surface: '#1f222a',
    text: '#e6e8ee',
    muted: '#9ba2b0',
    line: '#2e333e',
    accent: '#f28749',
    accentSoft: 'rgba(242, 135, 73, 0.18)',
    swatchRing: '#444b5a',
    highlights: {
      yellow: 'rgba(250, 204, 21, 0.26)',
      green: 'rgba(74, 222, 128, 0.22)',
      blue: 'rgba(96, 165, 250, 0.25)',
      pink: 'rgba(244, 114, 182, 0.24)',
      orange: 'rgba(251, 146, 60, 0.26)'
    },
    weakBg: 'rgba(248, 113, 113, 0.16)',
    weakUnderline: 'rgba(248, 113, 113, 0.78)',
    rereadBg: 'rgba(96, 165, 250, 0.16)',
    rereadUnderline: 'rgba(96, 165, 250, 0.78)',
    isDark: true
  },
  contrast: {
    bg: '#ffffff',
    bgTranslucent: 'rgba(255, 255, 255, 0.96)',
    surface: '#f5f5f5',
    text: '#000000',
    muted: '#2e2e2e',
    line: '#262626',
    accent: '#a83600',
    accentSoft: '#ffe4d6',
    swatchRing: '#000000',
    highlights: {
      yellow: 'rgba(250, 204, 21, 0.50)',
      green: 'rgba(74, 222, 128, 0.42)',
      blue: 'rgba(96, 165, 250, 0.40)',
      pink: 'rgba(244, 114, 182, 0.38)',
      orange: 'rgba(251, 146, 60, 0.44)'
    },
    weakBg: 'rgba(185, 28, 28, 0.15)',
    weakUnderline: '#b91c1c',
    rereadBg: 'rgba(29, 78, 216, 0.14)',
    rereadUnderline: '#1d4ed8',
    isDark: false
  },
  green: {
    bg: '#e7f0e6',
    bgTranslucent: 'rgba(231, 240, 230, 0.92)',
    surface: '#f2f7f1',
    text: '#1c2b20',
    muted: '#48604e',
    line: '#cdddc9',
    accent: '#236b3e',
    accentSoft: '#d3ebd9',
    swatchRing: '#a9c5a4',
    highlights: {
      yellow: 'rgba(234, 179, 8, 0.34)',
      green: 'rgba(34, 197, 94, 0.28)',
      blue: 'rgba(59, 130, 246, 0.25)',
      pink: 'rgba(236, 72, 153, 0.24)',
      orange: 'rgba(234, 88, 12, 0.26)'
    },
    weakBg: 'rgba(185, 28, 28, 0.10)',
    weakUnderline: 'rgba(185, 28, 28, 0.68)',
    rereadBg: 'rgba(29, 78, 216, 0.10)',
    rereadUnderline: 'rgba(29, 78, 216, 0.68)',
    isDark: false
  }
};

export const HIGHLIGHT_DOT_COLORS: Record<HighlightColor, string> = {
  yellow: '#eab308',
  green: '#22c55e',
  blue: '#3b82f6',
  pink: '#ec4899',
  orange: '#f97316'
};

export const HIGHLIGHT_COLORS: HighlightColor[] = ['yellow', 'green', 'blue', 'pink', 'orange'];

export const READER_WIDTH_CH: Record<ReaderSettings['width'], string> = {
  narrow: '60ch',
  medium: '70ch',
  wide: '85ch'
};

/**
 * Builds the reading font stack: Latin font first so Latin glyphs use Inter/Literata
 * while Persian glyphs fall through to Pelak or Vazirmatn.
 * When `latinFont === 'system'`, the Persian font comes first so system Arabic fonts do not override it.
 */
export function buildReaderFontStack(
  faFont: ReaderSettings['faFont'],
  latinFont: ReaderSettings['latinFont']
): string {
  const faStack =
    faFont === 'vazirmatn' ? "'Vazirmatn Variable', 'PelakFA'" : "'PelakFA', 'Vazirmatn Variable'";

  if (latinFont === 'inter') {
    return `'Inter Variable', 'Inter', ${faStack}, ui-sans-serif, system-ui, sans-serif`;
  }
  if (latinFont === 'literata') {
    return `'Literata Variable', 'Literata', ${faStack}, Georgia, serif`;
  }
  return `${faStack}, ui-sans-serif, system-ui, sans-serif`;
}

export function buildReaderStyleVars(settings: ReaderSettings): CSSProperties {
  const palette = READER_PALETTES[settings.theme] ?? READER_PALETTES.light;
  const fontStack = buildReaderFontStack(settings.faFont, settings.latinFont);
  const maxWidth = READER_WIDTH_CH[settings.width] ?? READER_WIDTH_CH.medium;

  return {
    '--reader-bg': palette.bg,
    '--reader-bg-translucent': palette.bgTranslucent,
    '--reader-surface': palette.surface,
    '--reader-text': palette.text,
    '--reader-muted': palette.muted,
    '--reader-line': palette.line,
    '--reader-accent': palette.accent,
    '--reader-accent-soft': palette.accentSoft,
    '--reader-font': fontStack,
    '--reader-font-size': `${settings.fontSize}px`,
    '--reader-line-height': String(settings.lineHeight),
    '--reader-max-width': maxWidth,
    '--reader-hl-yellow': palette.highlights.yellow,
    '--reader-hl-green': palette.highlights.green,
    '--reader-hl-blue': palette.highlights.blue,
    '--reader-hl-pink': palette.highlights.pink,
    '--reader-hl-orange': palette.highlights.orange,
    '--reader-weak-bg': palette.weakBg,
    '--reader-weak-underline': palette.weakUnderline,
    '--reader-reread-bg': palette.rereadBg,
    '--reader-reread-underline': palette.rereadUnderline
  } as CSSProperties;
}
