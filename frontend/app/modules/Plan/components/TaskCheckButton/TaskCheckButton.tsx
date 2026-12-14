import {Check} from 'lucide-react';
import {cn} from 'tailwind-variants';

export type TaskCheckButtonProps = {
  done: boolean;
  onToggle: () => void;
  disabled?: boolean;
  label: string;
  size?: 'sm' | 'md';
};

/** Circular checkbox button for toggling a learning task's completion state. */
export const TaskCheckButton = ({done, onToggle, disabled, label, size = 'md'}: TaskCheckButtonProps) => (
  <button
    type="button"
    role="checkbox"
    aria-checked={done}
    aria-label={label}
    disabled={disabled}
    onClick={(event) => {
      event.preventDefault();
      event.stopPropagation();
      onToggle();
    }}
    className={cn(
      'grid shrink-0 cursor-pointer place-items-center rounded-full border-2 transition-[background-color,border-color,transform] duration-150 ease-out outline-none active:scale-90 focus-visible:ring-4 focus-visible:ring-accent/30 disabled:cursor-not-allowed disabled:opacity-50',
      size === 'sm' ? 'size-5' : 'size-6',
      done
        ? 'border-emerald-600 bg-emerald-600 text-white hover:bg-emerald-700'
        : 'border-line bg-surface text-transparent hover:border-ink/50'
    )}
  >
    <Check
      key={String(done)}
      className={cn(size === 'sm' ? 'size-3' : 'size-3.5', 'stroke-[3]', done && 'motion-check-pop')}
    />
  </button>
);
