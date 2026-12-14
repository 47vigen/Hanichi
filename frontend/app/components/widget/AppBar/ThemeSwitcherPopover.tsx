import {Check} from 'lucide-react';
import {
  Button as AriaButton,
  Menu,
  MenuItem,
  MenuTrigger,
  Popover,
  type PopoverProps
} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import type {ReaderTheme} from '@API/Proxy/types';
import {THEME_META} from '@Reader/constants';
import {THEME_SWATCHES} from '@Reader/utils/themes';

import {useAppearance} from '@libs/Appearance';

import {THEME_ICONS, THEME_ORDER} from './themeOptions';

export type ThemeSwatchPreviewProps = {
  theme: ReaderTheme;
  isSelected?: boolean;
  size?: 'sm' | 'md';
};

/** Small circular theme swatch showing paper, ink, and accent colors. */
export const ThemeSwatchPreview = ({theme, isSelected = false, size = 'sm'}: ThemeSwatchPreviewProps) => {
  const swatch = THEME_SWATCHES[theme];
  const isSmall = size === 'sm';

  return (
    <span
      style={{
        backgroundColor: swatch.bg,
        color: swatch.text,
        borderColor: isSelected ? swatch.accent : swatch.swatchRing
      }}
      className={cn(
        'relative grid shrink-0 place-items-center rounded-full border-2 font-bold transition',
        isSmall ? 'size-6 text-[10px]' : 'size-9 text-xs',
        isSelected && 'shadow-xs'
      )}
      aria-hidden="true"
    >
      {isSelected && !isSmall ? <Check className="size-4" /> : 'آ'}
      <span
        style={{backgroundColor: swatch.accent, borderColor: swatch.bg}}
        className={cn('absolute -end-0.5 -bottom-0.5 rounded-full border', isSmall ? 'size-2.5' : 'size-3')}
      />
    </span>
  );
};

export type ThemeSwitcherPopoverProps = {
  placement?: PopoverProps['placement'];
  triggerClassName?: string;
};

/** Compact header icon button that opens a quick 5-theme picker popover. */
export const ThemeSwitcherPopover = ({
  placement = 'bottom end',
  triggerClassName
}: ThemeSwitcherPopoverProps) => {
  const {settings, updateSettings} = useAppearance();
  const ActiveIcon = THEME_ICONS[settings.theme];

  return (
    <MenuTrigger>
      <AriaButton
        type="button"
        aria-label="تم"
        className={cn(
          'inline-flex size-9 shrink-0 cursor-pointer items-center justify-center rounded-full border border-line bg-surface text-ink transition outline-none hover:border-ink/40 focus-visible:ring-4 focus-visible:ring-accent/30',
          triggerClassName
        )}
      >
        <ActiveIcon className="size-4" />
      </AriaButton>

      <Popover
        placement={placement}
        offset={8}
        className="motion-popover z-50 w-52 rounded-2xl border border-line bg-surface p-1.5 text-ink shadow-xl outline-none"
      >
        <Menu
          aria-label="انتخاب تم"
          selectionMode="single"
          selectedKeys={[settings.theme]}
          onAction={(key) => updateSettings({theme: key as ReaderTheme})}
          className="flex flex-col gap-0.5 outline-none"
        >
          {THEME_ORDER.map((themeKey) => {
            const meta = THEME_META[themeKey];
            const isSelected = settings.theme === themeKey;
            return (
              <MenuItem
                key={themeKey}
                id={themeKey}
                textValue={meta.label}
                className={({isFocused}) =>
                  cn(
                    'flex h-10 cursor-pointer items-center justify-between gap-2.5 rounded-xl px-2.5 text-xs font-semibold text-ink transition outline-none',
                    isSelected && 'bg-ink/[0.06] font-bold',
                    isFocused && 'bg-ink/5 ring-2 ring-accent/40'
                  )
                }
              >
                <span className="flex min-w-0 items-center gap-2.5">
                  <ThemeSwatchPreview theme={themeKey} isSelected={isSelected} />
                  <span className="truncate">{meta.label}</span>
                </span>
                {isSelected && <Check className="size-4 shrink-0 text-accent" aria-hidden="true" />}
              </MenuItem>
            );
          })}
        </Menu>
      </Popover>
    </MenuTrigger>
  );
};
