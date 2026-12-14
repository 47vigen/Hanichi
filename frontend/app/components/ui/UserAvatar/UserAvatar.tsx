import {useState} from 'react';
import {tv, type VariantProps} from 'tailwind-variants';

import {getAvatarSrc} from './avatars';

const avatarVariants = tv({
  base: 'relative inline-grid shrink-0 place-items-center overflow-hidden rounded-full select-none',
  variants: {
    size: {
      xs: 'size-6 text-[11px]',
      sm: 'size-7 text-xs',
      md: 'size-9 text-sm',
      lg: 'size-12 text-base',
      xl: 'size-16 text-xl',
      '2xl': 'size-24 text-3xl'
    },
    fallback: {
      true: 'bg-accent-soft font-black text-accent ring-1 ring-inset ring-accent/20',
      false: 'bg-surface ring-1 ring-inset ring-line/60'
    }
  },
  defaultVariants: {
    size: 'md',
    fallback: false
  }
});

export type UserAvatarProps = Pick<VariantProps<typeof avatarVariants>, 'size'> & {
  avatarKey?: string | null;
  name?: string | null;
  className?: string;
};

/**
 * Shared user avatar rendered from `/avatars/{avatarKey}.svg`, falling back to a neutral
 * initial-letter circle whenever `avatarKey` is unset, unknown, or fails to load.
 */
export const UserAvatar = ({avatarKey, name, size = 'md', className}: UserAvatarProps) => {
  const src = getAvatarSrc(avatarKey);
  const [failedSrc, setFailedSrc] = useState<string | null>(null);

  const showImage = Boolean(src) && failedSrc !== src;
  const trimmedName = name?.trim() ?? '';
  const initial = trimmedName.charAt(0) || 'ک';

  return (
    <span
      className={avatarVariants({size, fallback: !showImage, class: className})}
      aria-hidden={showImage ? undefined : true}
    >
      {showImage && src ? (
        <img
          src={src}
          alt={trimmedName || 'آواتار کاربر'}
          onError={() => setFailedSrc(src)}
          className="size-full object-cover"
        />
      ) : (
        <span>{initial}</span>
      )}
    </span>
  );
};
