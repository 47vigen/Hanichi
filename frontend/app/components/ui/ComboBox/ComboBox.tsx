import {Check, ChevronDown} from 'lucide-react';
import {
  Button as AriaButton,
  ComboBox as AriaComboBox,
  FieldError,
  Input,
  Label,
  ListBox,
  ListBoxItem,
  Popover,
  type Key
} from 'react-aria-components';
import {cn} from 'tailwind-variants';

export type ComboBoxOption = {
  id: string;
  label: string;
  badge?: string;
};

export type ComboBoxProps = {
  label: string;
  options: ComboBoxOption[];
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
  description?: string;
  errorMessage?: string;
  isDisabled?: boolean;
  /** Force LTR for model IDs, code, URLs. */
  ltr?: boolean;
  className?: string;
};

export const ComboBox = ({
  label,
  options,
  value,
  onChange,
  placeholder,
  description,
  errorMessage,
  isDisabled,
  ltr,
  className
}: ComboBoxProps) => {
  const matchedOption = options.find((item) => item.id === value);

  const handleSelectionChange = (key: Key | null) => {
    if (key != null) onChange(String(key));
  };

  return (
    <AriaComboBox
      allowsCustomValue
      menuTrigger="focus"
      inputValue={value}
      selectedKey={matchedOption ? matchedOption.id : null}
      onInputChange={onChange}
      onSelectionChange={handleSelectionChange}
      isDisabled={isDisabled}
      isInvalid={!!errorMessage}
      className={cn('flex flex-col gap-2', className)}
    >
      <Label className="text-sm font-semibold text-ink-soft">{label}</Label>
      <div
        className={cn(
          'flex h-12 items-center overflow-hidden rounded-2xl border-2 border-line bg-surface transition',
          'focus-within:border-ink',
          errorMessage && 'border-danger',
          isDisabled && 'opacity-50'
        )}
      >
        <Input
          placeholder={placeholder}
          dir={ltr ? 'ltr' : undefined}
          className={cn(
            'h-full min-w-0 flex-1 bg-transparent px-4 text-base text-ink outline-none placeholder:text-ink-soft/60',
            ltr && 'text-left'
          )}
        />
        {options.length > 0 && (
          <AriaButton
            aria-label="نمایش پیشنهادها"
            className="grid h-full w-10 shrink-0 cursor-pointer place-items-center text-ink-soft outline-none hover:text-ink"
          >
            <ChevronDown className="size-4" />
          </AriaButton>
        )}
      </div>
      {description && !errorMessage && <p className="text-xs text-ink-soft">{description}</p>}
      <FieldError className="text-sm text-danger">{errorMessage}</FieldError>
      {options.length > 0 && (
        <Popover className="motion-popover z-50 w-(--trigger-width) overflow-hidden rounded-2xl border border-line bg-surface p-1.5 shadow-lg">
          <ListBox items={options} className="max-h-60 overflow-auto outline-none">
            {(item) => (
              <ListBoxItem
                id={item.id}
                textValue={item.id}
                className="flex cursor-pointer items-center justify-between gap-2 rounded-xl px-3 py-2.5 text-sm text-ink outline-none transition data-[focused]:bg-paper data-[selected]:font-bold"
              >
                {({isSelected}) => (
                  <>
                    <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                      <span className="flex items-center gap-2">
                        <span
                          dir={ltr ? 'ltr' : undefined}
                          className="truncate font-mono text-xs font-semibold"
                        >
                          {item.id}
                        </span>
                        {item.badge && (
                          <span className="shrink-0 rounded-full bg-accent-soft px-2 py-0.5 text-[11px] font-bold text-accent">
                            {item.badge}
                          </span>
                        )}
                      </span>
                      {item.label !== item.id && (
                        <span className="truncate text-xs text-ink-soft">{item.label}</span>
                      )}
                    </span>
                    {isSelected && <Check className="size-4 shrink-0 text-accent" />}
                  </>
                )}
              </ListBoxItem>
            )}
          </ListBox>
        </Popover>
      )}
    </AriaComboBox>
  );
};
