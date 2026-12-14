import {Switch as AriaSwitch, type SwitchProps as AriaSwitchProps} from 'react-aria-components';
import {cn, tv} from 'tailwind-variants';

const switchVariants = tv({
  slots: {
    root: 'group flex cursor-pointer items-center justify-between gap-3 outline-none disabled:cursor-not-allowed disabled:opacity-50',
    track:
      'relative inline-flex h-6 w-11 shrink-0 items-center rounded-full border transition-colors duration-200 ' +
      'group-focus-visible:ring-4 group-focus-visible:ring-accent/30',
    thumb:
      'pointer-events-none absolute top-1/2 start-0.5 size-4.5 -translate-y-1/2 rounded-full shadow-xs transition-[transform,background-color] duration-200 ease-(--ease-out-quint) pressed:scale-x-110'
  },
  variants: {
    selected: {
      true: {
        track: 'border-accent bg-accent',
        thumb: 'rtl:-translate-x-5 ltr:translate-x-5 bg-on-accent'
      },
      false: {
        track: 'border-line bg-surface',
        thumb: 'translate-x-0 bg-ink-soft/60 group-hover:bg-ink-soft'
      }
    }
  },
  defaultVariants: {
    selected: false
  }
});

export type SwitchProps = Omit<AriaSwitchProps, 'className' | 'children'> & {
  label?: string;
  description?: string;
  className?: string;
};

/**
 * Accessible RTL-safe toggle switch.
 * Off: knob sits on the start (right in RTL) side; On: knob moves to the end (left in RTL) side with accent track.
 */
export const Switch = ({label, description, className, ...props}: SwitchProps) => (
  <AriaSwitch {...props} className={cn(switchVariants().root(), className)}>
    {({isSelected}) => {
      const {track, thumb} = switchVariants({selected: isSelected});
      return (
        <>
          {(label || description) && (
            <span className="flex min-w-0 flex-col gap-0.5 text-start">
              {label && <span className="text-xs font-bold text-ink">{label}</span>}
              {description && <span className="text-[11px] leading-snug text-ink-soft">{description}</span>}
            </span>
          )}
          <span aria-hidden="true" className={track()}>
            <span className={thumb()} />
          </span>
        </>
      );
    }}
  </AriaSwitch>
);
