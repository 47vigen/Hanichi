import {Check, ChevronDown} from 'lucide-react';
import type {CSSProperties} from 'react';
import {
  Button as AriaButton,
  Select as AriaSelect,
  FieldError,
  Label,
  ListBox,
  ListBoxItem,
  Popover,
  SelectValue,
  type Key
} from 'react-aria-components';
import {cn} from 'tailwind-variants';

export type SelectOption = {
  id: string;
  label: string;
  description?: string;
  /** Optional inline style for the option label (e.g. previewing a font). */
  style?: CSSProperties;
};

export type SelectProps = {
  label: string;
  options: SelectOption[];
  value: string | null;
  onChange: (value: string) => void;
  placeholder?: string;
  errorMessage?: string;
  isDisabled?: boolean;
  /** `sm` is a compact variant for popovers and toolbars. */
  size?: 'md' | 'sm';
  className?: string;
};

export const Select = ({
  label,
  options,
  value,
  onChange,
  placeholder = 'انتخاب کنید',
  errorMessage,
  isDisabled,
  size = 'md',
  className
}: SelectProps) => {
  const selectedStyle = options.find((option) => option.id === value)?.style;
  const handleSelectionChange = (key: Key | null) => {
    if (key != null) onChange(String(key));
  };

  return (
    <AriaSelect
      selectedKey={value}
      onSelectionChange={handleSelectionChange}
      isDisabled={isDisabled}
      isInvalid={!!errorMessage}
      placeholder={placeholder}
      className={cn('flex flex-col gap-2', className)}
    >
      <Label className={cn('font-semibold text-ink-soft', size === 'sm' ? 'text-xs font-bold' : 'text-sm')}>
        {label}
      </Label>
      <AriaButton
        className={cn(
          'flex w-full cursor-pointer items-center justify-between gap-2 rounded-2xl border-2 border-line bg-surface px-4 text-start text-ink outline-none transition',
          size === 'sm' ? 'h-10 rounded-xl px-3 text-sm font-bold' : 'h-12 text-base',
          'focus-visible:border-ink disabled:cursor-not-allowed disabled:opacity-50',
          errorMessage && 'border-danger'
        )}
      >
        <SelectValue className="truncate data-[placeholder]:text-ink-soft/60" style={selectedStyle} />
        <ChevronDown className="size-4 shrink-0 text-ink-soft" />
      </AriaButton>
      <FieldError className="text-sm text-danger">{errorMessage}</FieldError>
      <Popover className="motion-popover z-50 w-(--trigger-width) overflow-hidden rounded-2xl border border-line bg-surface p-1.5 shadow-lg">
        <ListBox items={options} className="max-h-60 overflow-auto outline-none">
          {(item) => (
            <ListBoxItem
              id={item.id}
              textValue={item.label}
              className="flex cursor-pointer items-center justify-between gap-2 rounded-xl px-3 py-2.5 text-sm text-ink outline-none transition data-[focused]:bg-paper data-[selected]:font-bold"
            >
              {({isSelected}) => (
                <>
                  <span className="flex min-w-0 flex-col">
                    <span className="truncate" style={item.style}>
                      {item.label}
                    </span>
                    {item.description && <span className="text-xs text-ink-soft">{item.description}</span>}
                  </span>
                  {isSelected && <Check className="size-4 shrink-0 text-accent" />}
                </>
              )}
            </ListBoxItem>
          )}
        </ListBox>
      </Popover>
    </AriaSelect>
  );
};
