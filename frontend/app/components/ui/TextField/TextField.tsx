import {forwardRef} from 'react';
import {
  TextField as AriaTextField,
  FieldError,
  Input,
  Label,
  type TextFieldProps as AriaTextFieldProps
} from 'react-aria-components';
import {cn} from 'tailwind-variants';

export type TextFieldProps = AriaTextFieldProps & {
  label: string;
  errorMessage?: string;
  placeholder?: string;
  /** Force LTR for emails, passwords, URLs, code. */
  ltr?: boolean;
};

export const TextField = forwardRef<HTMLInputElement, TextFieldProps>(
  ({label, errorMessage, placeholder, ltr, className, ...props}, ref) => (
    <AriaTextField
      {...props}
      isInvalid={!!errorMessage || props.isInvalid}
      className={cn('flex flex-col gap-2', className as string)}
    >
      <Label className="text-sm font-semibold text-ink-soft">{label}</Label>
      <Input
        ref={ref}
        placeholder={placeholder}
        dir={ltr ? 'ltr' : undefined}
        className={cn(
          'h-12 rounded-2xl border-2 border-line bg-surface px-4 text-base text-ink outline-none transition',
          'placeholder:text-ink-soft/60 focus:border-ink invalid:border-danger',
          ltr && 'text-left'
        )}
      />
      <FieldError className="text-sm text-danger">{errorMessage}</FieldError>
    </AriaTextField>
  )
);
TextField.displayName = 'TextField';
