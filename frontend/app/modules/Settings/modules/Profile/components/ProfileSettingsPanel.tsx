import {useQueryClient} from '@tanstack/react-query';
import {Link, useRouter} from '@tanstack/react-router';
import {
  AlertCircle,
  Award,
  Check,
  Copy,
  ExternalLink,
  Globe,
  RefreshCw,
  RotateCcw,
  Save,
  Sparkles,
  User as UserIcon,
  X
} from 'lucide-react';
import {useEffect, useMemo, useRef, useState} from 'react';
import {
  FieldError,
  Input,
  Label,
  Radio,
  RadioGroup,
  TextArea,
  TextField as AriaTextField
} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import {getGetMeQueryKey} from '@API/Proxy/endpoints/auth/auth';
import {useListBadges} from '@API/Proxy/endpoints/progress/progress';
import {
  getGetMyPublicProfileQueryKey,
  useGetMyPublicProfile,
  useUpdateMyPublicProfile
} from '@API/Proxy/endpoints/social/social';
import type {MyPublicProfile, MyPublicProfileInput, ProfileShareSwitches} from '@API/Proxy/types';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Switch} from '@components/ui/Switch';
import {TextField} from '@components/ui/TextField';
import {AVATAR_KEYS, CREATOR_AVATAR_KEY, UserAvatar} from '@components/ui/UserAvatar';
import {useCurrentUser} from '@libs/Authentication';
import {ApiError} from '@libs/Http';
import {getUserTimeZone} from '@utils/date';
import {toFaNumber} from '@utils/number';

const HANDLE_REGEX = /^[a-z0-9_]{3,30}$/;
const MAX_BIO_LENGTH = 160;
const MAX_DISPLAY_NAME_LENGTH = 60;
const MAX_FEATURED_BADGES = 6;

type ProfileDraft = {
  displayName: string;
  bio: string;
  handle: string;
  avatarKey: string | null;
  shared: boolean;
  show: ProfileShareSwitches;
  featuredBadges: string[];
};

const DEFAULT_SHOW: ProfileShareSwitches = {
  badges: true,
  streak: true,
  heatmap: true,
  projects: true
};

const toDraft = (profile: MyPublicProfile): ProfileDraft => ({
  displayName: profile.displayName ?? '',
  bio: profile.bio ?? '',
  handle: profile.handle ?? '',
  avatarKey: profile.avatarKey ?? null,
  shared: profile.shared,
  show: {
    badges: profile.show?.badges ?? true,
    streak: profile.show?.streak ?? true,
    heatmap: profile.show?.heatmap ?? true,
    projects: profile.show?.projects ?? true
  },
  featuredBadges: [...(profile.featuredBadges ?? [])]
});

const areDraftsEqual = (a: ProfileDraft, b: ProfileDraft): boolean =>
  a.displayName === b.displayName &&
  a.bio === b.bio &&
  a.handle === b.handle &&
  a.avatarKey === b.avatarKey &&
  a.shared === b.shared &&
  a.show.badges === b.show.badges &&
  a.show.streak === b.show.streak &&
  a.show.heatmap === b.show.heatmap &&
  a.show.projects === b.show.projects &&
  a.featuredBadges.length === b.featuredBadges.length &&
  a.featuredBadges.every((key, index) => key === b.featuredBadges[index]);

const SHARE_SWITCH_ITEMS: ReadonlyArray<{
  key: keyof ProfileShareSwitches;
  label: string;
  description: string;
}> = [
  {key: 'badges', label: 'نشان‌ها', description: 'نشان‌های بازشده و برگزیده روی پروفایل نمایش داده شوند.'},
  {key: 'streak', label: 'استریک', description: 'زنجیره‌ی فعلی و بیشترین زنجیره‌ی مطالعه نمایش داده شود.'},
  {key: 'heatmap', label: 'تقویم مطالعه', description: 'نقشه‌ی حرارتی سالانه فقط با سطح فعالیت (بدون دقیقه).'},
  {key: 'projects', label: 'پروژه‌ها', description: 'عنوان پروژه‌ها و درصد پیشرفت گام‌ها نمایش داده شود.'}
];

export const ProfileSettingsPanel = () => {
  const user = useCurrentUser();
  const queryClient = useQueryClient();
  const router = useRouter();
  const tz = useMemo(() => getUserTimeZone(), []);

  const profileQuery = useGetMyPublicProfile();
  const badgesQuery = useListBadges({tz});
  const updateProfile = useUpdateMyPublicProfile();

  const serverProfile = profileQuery.data?.status === 200 ? profileQuery.data.data : undefined;
  const serverDraft = useMemo(() => (serverProfile ? toDraft(serverProfile) : null), [serverProfile]);

  const [draft, setDraft] = useState<ProfileDraft | null>(null);
  const [handleTakenError, setHandleTakenError] = useState<string | null>(null);
  const [submitError, setSubmitError] = useState<string | null>(null);
  const [toastMessage, setToastMessage] = useState<string | null>(null);
  const [copiedRecently, setCopiedRecently] = useState(false);

  const toastTimerRef = useRef<number | null>(null);
  const copyTimerRef = useRef<number | null>(null);

  const showToast = (message: string) => {
    setToastMessage(message);
    if (toastTimerRef.current !== null) window.clearTimeout(toastTimerRef.current);
    toastTimerRef.current = window.setTimeout(() => {
      setToastMessage(null);
    }, 3200);
  };

  useEffect(
    () => () => {
      if (toastTimerRef.current !== null) window.clearTimeout(toastTimerRef.current);
      if (copyTimerRef.current !== null) window.clearTimeout(copyTimerRef.current);
    },
    []
  );

  const unlockedBadges = useMemo(() => {
    const all = badgesQuery.data?.status === 200 ? badgesQuery.data.data.badges : [];
    return all.filter((item) => item.unlocked);
  }, [badgesQuery.data]);

  const isCreator = user.avatarKey === CREATOR_AVATAR_KEY;

  const effectiveDraft: ProfileDraft = draft ??
    serverDraft ?? {
      displayName: user.name,
      bio: '',
      handle: '',
      avatarKey: user.avatarKey ?? null,
      shared: false,
      show: DEFAULT_SHOW,
      featuredBadges: []
    };

  const isDirty = Boolean(serverDraft && draft && !areDraftsEqual(draft, serverDraft));

  // Client-side validation
  const trimmedName = effectiveDraft.displayName.trim();
  const trimmedHandle = effectiveDraft.handle.trim();

  const displayNameError =
    trimmedName.length === 0
      ? 'نام نمایشی نمی‌تواند خالی باشد.'
      : trimmedName.length > MAX_DISPLAY_NAME_LENGTH
        ? `نام نمایشی حداکثر ${toFaNumber(MAX_DISPLAY_NAME_LENGTH)} کاراکتر می‌تواند باشد.`
        : undefined;

  const handleFormatError =
    trimmedHandle.length > 0 && !HANDLE_REGEX.test(trimmedHandle)
      ? 'نام کاربری باید بین ۳ تا ۳۰ کاراکتر و فقط شامل حروف کوچک انگلیسی، عدد و زیرخط (_) باشد.'
      : effectiveDraft.shared && trimmedHandle.length === 0
        ? 'برای عمومی کردن پروفایل، ابتدا یک نام کاربری معتبر انتخاب کن.'
        : undefined;

  const handleError = handleTakenError ?? handleFormatError;
  const hasValidationError = Boolean(displayNameError || handleFormatError);

  const publicUrlPath = trimmedHandle && HANDLE_REGEX.test(trimmedHandle) ? `/u/${trimmedHandle}` : null;
  const fullPublicUrl =
    publicUrlPath && typeof window !== 'undefined'
      ? `${window.location.origin}${publicUrlPath}`
      : publicUrlPath;

  const isSavedPublic = Boolean(serverProfile?.shared && serverProfile.handle);
  const savedHandle = serverProfile?.handle ?? null;

  const updateDraft = (updater: (prev: ProfileDraft) => ProfileDraft) => {
    setDraft((prev) => updater(prev ?? effectiveDraft));
    setSubmitError(null);
  };

  const handleToggleFeaturedBadge = (badgeKey: string) => {
    updateDraft((prev) => {
      const exists = prev.featuredBadges.includes(badgeKey);
      if (exists) {
        return {...prev, featuredBadges: prev.featuredBadges.filter((key) => key !== badgeKey)};
      }
      if (prev.featuredBadges.length >= MAX_FEATURED_BADGES) {
        return prev;
      }
      return {...prev, featuredBadges: [...prev.featuredBadges, badgeKey]};
    });
  };

  const handleCopyUrl = async () => {
    if (!fullPublicUrl) return;
    try {
      await navigator.clipboard.writeText(fullPublicUrl);
      setCopiedRecently(true);
      showToast('لینک پروفایل کپی شد');
      if (copyTimerRef.current !== null) window.clearTimeout(copyTimerRef.current);
      copyTimerRef.current = window.setTimeout(() => setCopiedRecently(false), 2000);
    } catch {
      showToast('کپی کردن لینک انجام نشد');
    }
  };

  const handleReset = () => {
    setDraft(null);
    setHandleTakenError(null);
    setSubmitError(null);
  };

  const handleSave = async () => {
    if (!isDirty || hasValidationError || updateProfile.isPending) return;

    setHandleTakenError(null);
    setSubmitError(null);

    const payload: MyPublicProfileInput = {
      displayName: trimmedName,
      bio: effectiveDraft.bio.slice(0, MAX_BIO_LENGTH),
      handle: trimmedHandle.length > 0 ? trimmedHandle : null,
      avatarKey: effectiveDraft.avatarKey,
      shared: effectiveDraft.shared,
      show: effectiveDraft.show,
      featuredBadges: effectiveDraft.featuredBadges.slice(0, MAX_FEATURED_BADGES)
    };

    try {
      const res = await updateProfile.mutateAsync({data: payload});
      if (res.status === 200) {
        setDraft(null);
        queryClient.setQueryData(getGetMyPublicProfileQueryKey(), res);
        await queryClient.invalidateQueries({queryKey: getGetMeQueryKey()});
        await router.invalidate();
        showToast('تغییرات پروفایل ذخیره شد');
      }
    } catch (error) {
      if (error instanceof ApiError && (error.status === 409 || error.code === 'handle_taken')) {
        setHandleTakenError('این نام کاربری قبلاً انتخاب شده است. نام دیگری امتحان کن.');
      } else if (error instanceof Error) {
        setSubmitError(error.message);
      } else {
        setSubmitError('ذخیره‌ی تغییرات انجام نشد. دوباره تلاش کن.');
      }
    }
  };

  if (profileQuery.isPending) {
    return (
      <div className="flex flex-col gap-6">
        <Card className="h-56 animate-pulse bg-surface/70" />
        <Card className="h-64 animate-pulse bg-surface/70" />
        <Card className="h-48 animate-pulse bg-surface/70" />
      </div>
    );
  }

  if (profileQuery.error) {
    return (
      <Card className="flex flex-col items-start gap-4 p-6">
        <div className="flex items-center gap-2 text-danger">
          <AlertCircle className="size-5 shrink-0" />
          <h2 className="font-bold">دریافت اطلاعات پروفایل انجام نشد</h2>
        </div>
        <p className="text-sm text-ink-soft">{profileQuery.error.message}</p>
        <Button type="button" variant="outline" size="sm" onPress={() => void profileQuery.refetch()}>
          <RefreshCw className="size-3.5" />
          تلاش دوباره
        </Button>
      </Card>
    );
  }

  return (
    <div className="flex flex-col gap-6 pb-8">
      {/* Identity & Avatar Card */}
      <Card className="flex flex-col gap-6 p-6 sm:p-7">
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div className="flex items-center gap-4">
            <UserAvatar
              avatarKey={effectiveDraft.avatarKey}
              name={effectiveDraft.displayName || user.name}
              size="xl"
              className="ring-2 ring-accent/25 ring-offset-2 ring-offset-surface"
            />
            <div className="flex flex-col gap-0.5">
              <h2 className="text-lg font-black text-ink">هویت و آواتار</h2>
              <p className="text-sm text-ink-soft">
                آواتار، نام نمایشی و معرفی کوتاهت در نوار بالا و صفحه‌ی عمومی پروفایل نمایش داده می‌شود.
              </p>
            </div>
          </div>

          {effectiveDraft.avatarKey && !isCreator && (
            <Button
              type="button"
              variant="ghost"
              size="sm"
              onPress={() => updateDraft((prev) => ({...prev, avatarKey: null}))}
            >
              <X className="size-4" />
              حذف آواتار
            </Button>
          )}
        </div>

        {isCreator ? (
          <p className="rounded-xl bg-accent/10 px-4 py-3 text-sm font-semibold text-ink">
            آواتار ویژهٔ سازندهٔ هنی‌چی — مخصوص همین حساب است و تغییر نمی‌کند.
          </p>
        ) : (
          <RadioGroup
            aria-label="انتخاب آواتار"
            value={effectiveDraft.avatarKey ?? ''}
            onChange={(val) => updateDraft((prev) => ({...prev, avatarKey: val || null}))}
            className="flex flex-col gap-3"
          >
            <Label className="text-sm font-semibold text-ink-soft">انتخاب آواتار</Label>
            <div className="grid grid-cols-5 gap-3 sm:grid-cols-10">
              {AVATAR_KEYS.map((key, index) => (
                <Radio
                  key={key}
                  value={key}
                  aria-label={`آواتار ${toFaNumber(index + 1)}`}
                  className="group relative flex cursor-pointer items-center justify-center rounded-full outline-none"
                >
                  {({isSelected, isFocusVisible}) => (
                    <span
                      className={cn(
                        'relative inline-flex rounded-full p-0.5 transition duration-150',
                        isSelected
                          ? 'scale-105 ring-2 ring-accent ring-offset-2 ring-offset-surface'
                          : 'opacity-85 hover:scale-105 hover:opacity-100',
                        isFocusVisible && 'ring-4 ring-accent/40 ring-offset-2 ring-offset-surface'
                      )}
                    >
                      <UserAvatar avatarKey={key} name={effectiveDraft.displayName || user.name} size="lg" />
                      {isSelected && (
                        <span
                          aria-hidden="true"
                          className="absolute -end-0.5 -bottom-0.5 grid size-5 place-items-center rounded-full bg-accent text-on-accent shadow-xs ring-2 ring-surface"
                        >
                          <Check className="size-3 stroke-[3]" />
                        </span>
                      )}
                    </span>
                  )}
                </Radio>
              ))}
            </div>
          </RadioGroup>
        )}

        {/* Display Name & Handle */}
        <div className="grid gap-5 md:grid-cols-2">
          <TextField
            label="نام نمایشی"
            value={effectiveDraft.displayName}
            onChange={(value) => updateDraft((prev) => ({...prev, displayName: value}))}
            maxLength={MAX_DISPLAY_NAME_LENGTH}
            placeholder="نام تو روی پروفایل"
            errorMessage={displayNameError}
          />

          <AriaTextField
            value={effectiveDraft.handle}
            onChange={(value) => {
              setHandleTakenError(null);
              updateDraft((prev) => ({...prev, handle: value.toLowerCase()}));
            }}
            isInvalid={Boolean(handleError)}
            className="flex flex-col gap-2"
          >
            <div className="flex items-center justify-between gap-2">
              <Label className="text-sm font-semibold text-ink-soft">نام کاربری (لینک عمومی)</Label>
              {publicUrlPath && (
                <span className="text-xs font-semibold text-ink-soft">
                  <bdi dir="ltr">{publicUrlPath}</bdi>
                </span>
              )}
            </div>
            <div className="relative flex items-center">
              <span
                aria-hidden="true"
                dir="ltr"
                className="pointer-events-none absolute start-4 text-sm font-bold text-ink-soft/75"
              >
                @
              </span>
              <Input
                dir="ltr"
                maxLength={30}
                autoComplete="username"
                spellCheck={false}
                placeholder="mahdi_learn"
                className={cn(
                  'h-12 w-full rounded-2xl border-2 border-line bg-surface ps-9 pe-4 text-left text-base text-ink transition outline-none',
                  'placeholder:text-ink-soft/60 focus:border-ink invalid:border-danger'
                )}
              />
            </div>
            {handleError ? (
              <FieldError className="text-sm text-danger">{handleError}</FieldError>
            ) : (
              <p className="text-xs text-ink-soft">
                حروف کوچک انگلیسی، عدد و زیرخط (<bdi dir="ltr">a-z, 0-9, _</bdi>) بین ۳ تا ۳۰ کاراکتر.
              </p>
            )}
          </AriaTextField>
        </div>

        {/* Bio Textarea with live /160 counter */}
        <AriaTextField
          value={effectiveDraft.bio}
          onChange={(value) => updateDraft((prev) => ({...prev, bio: value.slice(0, MAX_BIO_LENGTH)}))}
          className="flex flex-col gap-2"
        >
          <div className="flex items-center justify-between gap-2">
            <Label className="text-sm font-semibold text-ink-soft">معرفی کوتاه (بیو)</Label>
            <span
              className={cn(
                'text-xs font-bold tabular-nums',
                effectiveDraft.bio.length >= MAX_BIO_LENGTH
                  ? 'text-danger'
                  : effectiveDraft.bio.length >= 135
                    ? 'text-accent'
                    : 'text-ink-soft'
              )}
            >
              {toFaNumber(effectiveDraft.bio.length)} / {toFaNumber(MAX_BIO_LENGTH)}
            </span>
          </div>
          <TextArea
            rows={3}
            maxLength={MAX_BIO_LENGTH}
            placeholder="چند کلمه درباره‌ی خودت و چیزهایی که داری یاد می‌گیری بنویس..."
            className="w-full resize-none rounded-2xl border-2 border-line bg-surface px-4 py-3 text-base leading-relaxed text-ink transition outline-none placeholder:text-ink-soft/60 focus:border-ink"
          />
        </AriaTextField>
      </Card>

      {/* Featured Badges Picker */}
      <Card className="flex flex-col gap-5 p-6 sm:p-7">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-start gap-3">
            <span className="grid size-10 shrink-0 place-items-center rounded-2xl bg-accent-soft text-accent">
              <Award className="size-5" aria-hidden="true" />
            </span>
            <div className="flex flex-col gap-0.5">
              <h2 className="text-lg font-black text-ink">نشان‌های برگزیده</h2>
              <p className="text-sm text-ink-soft">
                حداکثر ۶ نشان از نشان‌های بازشده‌ات را انتخاب کن تا در ابتدای پروفایل عمومی دیده شوند.
              </p>
            </div>
          </div>

          <Badge variant={effectiveDraft.featuredBadges.length > 0 ? 'accent' : 'neutral'}>
            {toFaNumber(effectiveDraft.featuredBadges.length)} از {toFaNumber(MAX_FEATURED_BADGES)} انتخاب‌شده
          </Badge>
        </div>

        {badgesQuery.isPending && (
          <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">
            {Array.from({length: 6}).map((_, i) => (
              <div key={i} className="h-32 animate-pulse rounded-2xl border border-line bg-paper/60" />
            ))}
          </div>
        )}

        {!badgesQuery.isPending && unlockedBadges.length === 0 && (
          <div className="flex flex-col items-center gap-2 rounded-2xl border border-dashed border-line bg-paper/50 px-4 py-8 text-center">
            <Sparkles className="size-6 text-ink-soft/70" aria-hidden="true" />
            <p className="text-sm font-bold text-ink">هنوز نشانی باز نکرده‌ای</p>
            <p className="max-w-md text-xs leading-relaxed text-ink-soft">
              با ادامه‌ی مطالعه و تمرین، نشان‌هایت باز می‌شوند و می‌توانی تا ۶ تا از آن‌ها را اینجا برگزیده کنی.
            </p>
          </div>
        )}

        {!badgesQuery.isPending && unlockedBadges.length > 0 && (
          <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">
            {unlockedBadges.map((badge) => {
              const selectedIndex = effectiveDraft.featuredBadges.indexOf(badge.key);
              const isSelected = selectedIndex !== -1;
              const isLimitReached =
                !isSelected && effectiveDraft.featuredBadges.length >= MAX_FEATURED_BADGES;

              return (
                <button
                  key={badge.key}
                  type="button"
                  aria-pressed={isSelected}
                  disabled={isLimitReached}
                  onClick={() => handleToggleFeaturedBadge(badge.key)}
                  className={cn(
                    'relative flex cursor-pointer flex-col items-center gap-2 rounded-2xl border p-3 text-center transition outline-none focus-visible:ring-4 focus-visible:ring-accent/30',
                    isSelected
                      ? 'border-accent bg-accent-soft/35 ring-2 ring-accent/30'
                      : 'border-line bg-paper/50 hover:border-ink/30 hover:bg-surface',
                    isLimitReached && 'cursor-not-allowed opacity-45'
                  )}
                >
                  {isSelected && (
                    <span
                      aria-hidden="true"
                      className="absolute top-2 end-2 grid size-5 place-items-center rounded-full bg-accent text-[11px] font-black text-on-accent"
                    >
                      {toFaNumber(selectedIndex + 1)}
                    </span>
                  )}
                  <img
                    src={badge.imageUrl}
                    alt={badge.title}
                    loading="lazy"
                    className="size-14 object-contain"
                  />
                  <span className="line-clamp-2 text-xs font-bold text-ink">{badge.title}</span>
                </button>
              );
            })}
          </div>
        )}
      </Card>

      {/* Public Sharing Card */}
      <Card className="flex flex-col gap-6 p-6 sm:p-7">
        <div className="flex items-start gap-3">
          <span className="grid size-10 shrink-0 place-items-center rounded-2xl bg-accent-soft text-accent">
            <Globe className="size-5" aria-hidden="true" />
          </span>
          <div className="flex flex-col gap-0.5">
            <h2 className="text-lg font-black text-ink">اشتراک‌گذاری پروفایل</h2>
            <p className="text-sm text-ink-soft">
              خودت انتخاب کن کدام بخش‌های پیشرفتت در صفحه‌ی عمومی دیده شوند. یادداشت‌ها، حافظه و ایمیلت هرگز به
              اشتراک گذاشته نمی‌شوند.
            </p>
          </div>
        </div>

        {/* Master switch */}
        <div className="rounded-2xl border border-line bg-paper/60 p-4">
          <Switch
            isSelected={effectiveDraft.shared}
            onChange={(isSelected) => updateDraft((prev) => ({...prev, shared: isSelected}))}
            label="پروفایل عمومی"
            description="با فعال کردن این گزینه، صفحه‌ی عمومی پروفایلت برای هر کسی که لینک را دارد قابل مشاهده است."
          />
        </div>

        {/* Per-section switches */}
        <div
          className={cn(
            'grid gap-3 transition-opacity sm:grid-cols-2',
            !effectiveDraft.shared && 'opacity-55'
          )}
        >
          {SHARE_SWITCH_ITEMS.map((item) => (
            <div key={item.key} className="rounded-2xl border border-line bg-surface p-4">
              <Switch
                isDisabled={!effectiveDraft.shared}
                isSelected={effectiveDraft.show[item.key]}
                onChange={(isSelected) =>
                  updateDraft((prev) => ({
                    ...prev,
                    show: {...prev.show, [item.key]: isSelected}
                  }))
                }
                label={item.label}
                description={item.description}
              />
            </div>
          ))}
        </div>

        {/* Public URL bar when shared */}
        {effectiveDraft.shared && fullPublicUrl && (
          <div className="flex flex-col gap-3 rounded-2xl border border-accent/30 bg-accent-soft/25 p-4 sm:flex-row sm:items-center sm:justify-between">
            <div className="flex min-w-0 flex-col gap-1">
              <span className="text-xs font-bold text-ink-soft">لینک صفحه‌ی عمومی تو</span>
              <p className="truncate text-sm font-black text-ink">
                <bdi dir="ltr">{fullPublicUrl}</bdi>
              </p>
              {!isSavedPublic && (
                <span className="text-xs font-semibold text-accent">
                  پس از ذخیره‌ی تغییرات این لینک فعال می‌شود.
                </span>
              )}
            </div>

            <div className="flex shrink-0 flex-wrap items-center gap-2">
              <Button type="button" variant="outline" size="sm" onPress={() => void handleCopyUrl()}>
                {copiedRecently ? <Check className="size-4 text-success" /> : <Copy className="size-4" />}
                کپی لینک
              </Button>

              {isSavedPublic && savedHandle && (
                <Link
                  to="/u/$handle"
                  params={{handle: savedHandle}}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="inline-flex h-9 items-center gap-1.5 rounded-full bg-ink px-4 text-sm font-bold text-paper transition outline-none hover:bg-ink/90 focus-visible:ring-4 focus-visible:ring-accent/30"
                >
                  مشاهده
                  <ExternalLink className="size-3.5" aria-hidden="true" />
                </Link>
              )}
            </div>
          </div>
        )}
      </Card>

      {/* Error banner */}
      {submitError && (
        <div
          role="alert"
          className="flex items-center gap-2.5 rounded-2xl border border-danger/30 bg-danger-soft px-4 py-3 text-sm font-semibold text-danger"
        >
          <AlertCircle className="size-4 shrink-0" aria-hidden="true" />
          <span>{submitError}</span>
        </div>
      )}

      {/* Save / Dirty Footer */}
      <div className="sticky bottom-4 z-10 flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-line bg-surface/95 px-5 py-3.5 shadow-lg backdrop-blur">
        <div className="flex items-center gap-2 text-sm">
          <UserIcon className="size-4 text-ink-soft" aria-hidden="true" />
          <span className={cn('font-semibold', isDirty ? 'text-ink' : 'text-ink-soft')}>
            {isDirty ? 'تغییرات ذخیره‌نشده داری.' : 'همه‌ی تغییرات ذخیره شده است.'}
          </span>
        </div>

        <div className="flex items-center gap-2">
          {isDirty && (
            <Button
              type="button"
              variant="ghost"
              size="sm"
              isDisabled={updateProfile.isPending}
              onPress={handleReset}
            >
              <RotateCcw className="size-3.5" />
              بازگردانی
            </Button>
          )}
          <Button
            type="button"
            variant="accent"
            size="sm"
            isDisabled={!isDirty || hasValidationError || updateProfile.isPending}
            onPress={() => void handleSave()}
          >
            <Save className="size-4" />
            {updateProfile.isPending ? 'در حال ذخیره...' : 'ذخیره تغییرات'}
          </Button>
        </div>
      </div>

      {/* Floating toast notification */}
      {toastMessage && (
        <div
          role="status"
          aria-live="polite"
          className="fixed bottom-6 start-6 z-50 flex items-center gap-2 rounded-full border border-line bg-ink px-4 py-2.5 text-sm font-bold text-paper shadow-xl"
        >
          <Check className="size-4 text-accent" aria-hidden="true" />
          <BidiText>{toastMessage}</BidiText>
        </div>
      )}
    </div>
  );
};
