import {Check, Minus, Plus} from 'lucide-react';
import {
  Button as AriaButton,
  Dialog,
  DialogTrigger,
  Label,
  Popover,
  Radio,
  RadioGroup,
  Slider,
  SliderThumb,
  SliderTrack
} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import type {ReaderSettings, ReaderTheme} from '@API/Proxy/types';

import {toFaNumber} from '@utils/number';

import {FA_FONT_META, LATIN_FONT_META, THEME_META, WIDTH_META} from '../../constants';
import {READER_PALETTES} from '../../utils/themes';

const THEMES: ReaderTheme[] = ['light', 'sepia', 'night', 'contrast', 'green'];
const FA_FONTS: ReaderSettings['faFont'][] = ['pelak', 'vazirmatn'];
const LATIN_FONTS: ReaderSettings['latinFont'][] = ['inter', 'literata', 'system'];
const WIDTHS: ReaderSettings['width'][] = ['narrow', 'medium', 'wide'];

const FALLBACK_WIDTH_LABEL: Record<ReaderSettings['width'], string> = {
  narrow: 'باریک',
  medium: 'معمولی',
  wide: 'پهن'
};

export type ReaderSettingsPopoverProps = {
  settings: ReaderSettings;
  onUpdate: (patch: Partial<ReaderSettings>) => void;
};

/** «Aa» button in the reader header that opens reading typography & theme controls. */
export const ReaderSettingsPopover = ({settings, onUpdate}: ReaderSettingsPopoverProps) => {
  const stepFontSize = (delta: number) => {
    const next = Math.min(28, Math.max(14, settings.fontSize + delta));
    if (next !== settings.fontSize) onUpdate({fontSize: next});
  };

  const stepLineHeight = (delta: number) => {
    const next = Math.round(Math.min(2.4, Math.max(1.4, settings.lineHeight + delta)) * 10) / 10;
    if (next !== settings.lineHeight) onUpdate({lineHeight: next});
  };

  return (
    <DialogTrigger>
      <AriaButton
        type="button"
        aria-label="تنظیمات خواندن"
        className="inline-flex h-9 cursor-pointer items-center justify-center rounded-full border border-[var(--reader-line)] bg-[var(--reader-surface)] px-3.5 text-sm font-bold text-[var(--reader-text)] transition outline-none hover:border-[var(--reader-text)]/40 focus-visible:ring-4 focus-visible:ring-[var(--reader-accent)]/30"
      >
        <span dir="ltr" className="tracking-tight">
          Aa
        </span>
      </AriaButton>

      <Popover
        placement="bottom end"
        offset={8}
        className="z-50 w-[min(20.5rem,calc(100vw-2rem))] rounded-card border border-line bg-surface p-5 text-ink shadow-xl outline-none"
      >
        <Dialog aria-label="تنظیمات خواندن" className="flex flex-col gap-5 outline-none">
          {/* Theme swatches */}
          <RadioGroup
            aria-label="تم خواندن"
            value={settings.theme}
            onChange={(val) => onUpdate({theme: val as ReaderTheme})}
            className="flex flex-col gap-2"
          >
            <Label className="text-xs font-bold text-ink-soft">رنگ صفحه</Label>
            <div className="grid grid-cols-5 gap-2">
              {THEMES.map((themeKey) => {
                const palette = READER_PALETTES[themeKey];
                const meta = THEME_META[themeKey];
                return (
                  <Radio
                    key={themeKey}
                    value={themeKey}
                    aria-label={meta.label || themeKey}
                    className="group flex cursor-pointer flex-col items-center gap-1.5 outline-none"
                  >
                    {({isSelected, isFocusVisible}) => (
                      <>
                        <span
                          style={{
                            backgroundColor: palette.bg,
                            color: palette.text,
                            borderColor: isSelected ? palette.accent : palette.swatchRing
                          }}
                          className={cn(
                            'grid size-10 place-items-center rounded-full border-2 text-xs font-bold transition',
                            isSelected && 'scale-105 shadow-sm',
                            isFocusVisible && 'ring-4 ring-accent/30'
                          )}
                        >
                          {isSelected ? <Check className="size-4" /> : 'آ'}
                        </span>
                        <span
                          className={cn(
                            'text-center text-[10px] leading-tight transition',
                            isSelected ? 'font-bold text-ink' : 'font-medium text-ink-soft'
                          )}
                        >
                          {meta.label || themeKey}
                        </span>
                      </>
                    )}
                  </Radio>
                );
              })}
            </div>
          </RadioGroup>

          {/* Persian font */}
          <RadioGroup
            aria-label="فونت فارسی"
            value={settings.faFont}
            onChange={(val) => onUpdate({faFont: val as ReaderSettings['faFont']})}
            className="flex flex-col gap-2"
          >
            <Label className="text-xs font-bold text-ink-soft">فونت فارسی</Label>
            <div className="grid grid-cols-2 gap-1.5 rounded-2xl bg-paper p-1">
              {FA_FONTS.map((fontKey) => {
                const meta = FA_FONT_META[fontKey];
                return (
                  <Radio
                    key={fontKey}
                    value={fontKey}
                    className={({isSelected, isFocusVisible}) =>
                      cn(
                        'cursor-pointer rounded-xl px-3 py-2 text-center text-xs font-bold transition outline-none',
                        isSelected ? 'bg-surface text-ink shadow-xs' : 'text-ink-soft hover:text-ink',
                        isFocusVisible && 'ring-2 ring-accent/40'
                      )
                    }
                  >
                    {meta.label || fontKey}
                  </Radio>
                );
              })}
            </div>
          </RadioGroup>

          {/* Latin font */}
          <RadioGroup
            aria-label="فونت لاتین"
            value={settings.latinFont}
            onChange={(val) => onUpdate({latinFont: val as ReaderSettings['latinFont']})}
            className="flex flex-col gap-2"
          >
            <Label className="text-xs font-bold text-ink-soft">فونت انگلیسی و کد</Label>
            <div className="grid grid-cols-3 gap-1.5 rounded-2xl bg-paper p-1">
              {LATIN_FONTS.map((fontKey) => {
                const meta = LATIN_FONT_META[fontKey];
                return (
                  <Radio
                    key={fontKey}
                    value={fontKey}
                    className={({isSelected, isFocusVisible}) =>
                      cn(
                        'cursor-pointer rounded-xl px-2 py-2 text-center text-xs font-bold transition outline-none',
                        isSelected ? 'bg-surface text-ink shadow-xs' : 'text-ink-soft hover:text-ink',
                        isFocusVisible && 'ring-2 ring-accent/40'
                      )
                    }
                  >
                    {meta.label || (fontKey === 'system' ? 'سیستم' : fontKey)}
                  </Radio>
                );
              })}
            </div>
          </RadioGroup>

          {/* Font size */}
          <div className="flex flex-col gap-2">
            <div className="flex items-center justify-between text-xs">
              <span className="font-bold text-ink-soft">اندازه‌ی متن</span>
              <span className="font-bold text-ink">{toFaNumber(settings.fontSize)} پیکسل</span>
            </div>
            <div className="flex items-center gap-2.5">
              <AriaButton
                type="button"
                aria-label="کوچک‌تر کردن متن"
                isDisabled={settings.fontSize <= 14}
                onPress={() => stepFontSize(-1)}
                className="grid size-8 shrink-0 cursor-pointer place-items-center rounded-full border border-line bg-paper text-ink transition outline-none hover:border-ink/40 focus-visible:ring-2 focus-visible:ring-accent/40 disabled:cursor-not-allowed disabled:opacity-40"
              >
                <Minus className="size-3.5" />
              </AriaButton>
              <Slider
                aria-label="اندازه‌ی متن"
                minValue={14}
                maxValue={28}
                step={1}
                value={settings.fontSize}
                onChange={(val) => onUpdate({fontSize: val})}
                className="flex flex-1 items-center"
              >
                <SliderTrack className="relative h-6 w-full cursor-pointer">
                  {({state}) => (
                    <>
                      <div className="absolute top-1/2 inset-x-0 h-1.5 -translate-y-1/2 rounded-full bg-line" />
                      <div
                        className="absolute top-1/2 start-0 h-1.5 -translate-y-1/2 rounded-full bg-accent"
                        style={{width: `${state.getThumbPercent(0) * 100}%`}}
                      />
                      <SliderThumb className="top-1/2 size-4.5 rounded-full border-2 border-accent bg-surface shadow-sm outline-none focus-visible:ring-4 focus-visible:ring-accent/30" />
                    </>
                  )}
                </SliderTrack>
              </Slider>
              <AriaButton
                type="button"
                aria-label="بزرگ‌تر کردن متن"
                isDisabled={settings.fontSize >= 28}
                onPress={() => stepFontSize(1)}
                className="grid size-8 shrink-0 cursor-pointer place-items-center rounded-full border border-line bg-paper text-ink transition outline-none hover:border-ink/40 focus-visible:ring-2 focus-visible:ring-accent/40 disabled:cursor-not-allowed disabled:opacity-40"
              >
                <Plus className="size-3.5" />
              </AriaButton>
            </div>
          </div>

          {/* Line height */}
          <div className="flex flex-col gap-2">
            <div className="flex items-center justify-between text-xs">
              <span className="font-bold text-ink-soft">فاصله‌ی خطوط</span>
              <span className="font-bold text-ink">
                {toFaNumber(Math.round(settings.lineHeight * 10) / 10)}
              </span>
            </div>
            <div className="flex items-center gap-2.5">
              <AriaButton
                type="button"
                aria-label="کم کردن فاصله‌ی خطوط"
                isDisabled={settings.lineHeight <= 1.4}
                onPress={() => stepLineHeight(-0.1)}
                className="grid size-8 shrink-0 cursor-pointer place-items-center rounded-full border border-line bg-paper text-ink transition outline-none hover:border-ink/40 focus-visible:ring-2 focus-visible:ring-accent/40 disabled:cursor-not-allowed disabled:opacity-40"
              >
                <Minus className="size-3.5" />
              </AriaButton>
              <Slider
                aria-label="فاصله‌ی خطوط"
                minValue={1.4}
                maxValue={2.4}
                step={0.1}
                value={settings.lineHeight}
                onChange={(val) => onUpdate({lineHeight: Math.round(val * 10) / 10})}
                className="flex flex-1 items-center"
              >
                <SliderTrack className="relative h-6 w-full cursor-pointer">
                  {({state}) => (
                    <>
                      <div className="absolute top-1/2 inset-x-0 h-1.5 -translate-y-1/2 rounded-full bg-line" />
                      <div
                        className="absolute top-1/2 start-0 h-1.5 -translate-y-1/2 rounded-full bg-accent"
                        style={{width: `${state.getThumbPercent(0) * 100}%`}}
                      />
                      <SliderThumb className="top-1/2 size-4.5 rounded-full border-2 border-accent bg-surface shadow-sm outline-none focus-visible:ring-4 focus-visible:ring-accent/30" />
                    </>
                  )}
                </SliderTrack>
              </Slider>
              <AriaButton
                type="button"
                aria-label="زیاد کردن فاصله‌ی خطوط"
                isDisabled={settings.lineHeight >= 2.4}
                onPress={() => stepLineHeight(0.1)}
                className="grid size-8 shrink-0 cursor-pointer place-items-center rounded-full border border-line bg-paper text-ink transition outline-none hover:border-ink/40 focus-visible:ring-2 focus-visible:ring-accent/40 disabled:cursor-not-allowed disabled:opacity-40"
              >
                <Plus className="size-3.5" />
              </AriaButton>
            </div>
          </div>

          {/* Width */}
          <RadioGroup
            aria-label="پهنای متن"
            value={settings.width}
            onChange={(val) => onUpdate({width: val as ReaderSettings['width']})}
            className="flex flex-col gap-2"
          >
            <Label className="text-xs font-bold text-ink-soft">پهنای ستون متن</Label>
            <div className="grid grid-cols-3 gap-1.5 rounded-2xl bg-paper p-1">
              {WIDTHS.map((widthKey) => {
                const meta = WIDTH_META[widthKey];
                return (
                  <Radio
                    key={widthKey}
                    value={widthKey}
                    className={({isSelected, isFocusVisible}) =>
                      cn(
                        'cursor-pointer rounded-xl px-2 py-2 text-center text-xs font-bold transition outline-none',
                        isSelected ? 'bg-surface text-ink shadow-xs' : 'text-ink-soft hover:text-ink',
                        isFocusVisible && 'ring-2 ring-accent/40'
                      )
                    }
                  >
                    {meta.label || FALLBACK_WIDTH_LABEL[widthKey]}
                  </Radio>
                );
              })}
            </div>
          </RadioGroup>
        </Dialog>
      </Popover>
    </DialogTrigger>
  );
};
