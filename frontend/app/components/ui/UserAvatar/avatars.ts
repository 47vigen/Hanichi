export const AVATAR_KEYS = [
  'avatar-01',
  'avatar-02',
  'avatar-03',
  'avatar-04',
  'avatar-05',
  'avatar-06',
  'avatar-07',
  'avatar-08',
  'avatar-09',
  'avatar-10'
] as const;

export type AvatarKey = (typeof AVATAR_KEYS)[number];

const AVATAR_KEY_SET: ReadonlySet<string> = new Set(AVATAR_KEYS);

export const getAvatarSrc = (avatarKey?: string | null): string | null => {
  if (!avatarKey) return null;
  const trimmed = avatarKey.trim();
  if (!AVATAR_KEY_SET.has(trimmed)) return null;
  return `/avatars/${trimmed}.svg`;
};
