import {Contrast, Leaf, Moon, ScrollText, Sun} from 'lucide-react';
import type {ComponentType} from 'react';

import type {ReaderTheme} from '@API/Proxy/types';

export const THEME_ORDER: readonly ReaderTheme[] = ['light', 'sepia', 'night', 'contrast', 'green'];

export const THEME_ICONS: Record<ReaderTheme, ComponentType<{className?: string}>> = {
  light: Sun,
  sepia: ScrollText,
  night: Moon,
  contrast: Contrast,
  green: Leaf
};
