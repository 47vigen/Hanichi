import {createFileRoute, Link} from '@tanstack/react-router';
import {
  AlertCircle,
  ArrowLeft,
  Award,
  BookOpen,
  Calendar,
  CheckCircle2,
  Flame,
  Lock,
  RefreshCw,
  Sparkles,
  Trophy
} from 'lucide-react';
import {useEffect, useMemo} from 'react';
import {cn} from 'tailwind-variants';

import {useGetPublicProfile} from '@API/Proxy/endpoints/social/social';
import type {PublicBadge, PublicProfile, PublicProject} from '@API/Proxy/types';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Logo} from '@components/ui/Logo';
import {ProgressBar} from '@components/ui/ProgressBar';
import {UserAvatar} from '@components/ui/UserAvatar';
import {Heatmap} from '@components/widget/Heatmap';
import {APP_NAME} from '@constants/app';
import {ApiError} from '@libs/Http';
import {daysAgoIsoDate, formatJalaliDateFa} from '@utils/date';
import {toFaNumber} from '@utils/number';

import {countActivePublicHeatDays, mapPublicHeatmapToProgressDays} from './utils/mapPublicHeatmap';

export const Route = createFileRoute('/u/$handle')({
  component: PublicProfilePage
});

function PublicTopBar() {
  return (
    <header className="sticky top-0 z-20 border-b border-line bg-paper/90 backdrop-blur">
      <div className="mx-auto flex h-16 w-full max-w-5xl items-center justify-between gap-3 px-4 sm:px-6 lg:px-8">
        <Link
          to="/"
          aria-label={APP_NAME}
          className="inline-flex shrink-0 rounded-full p-1 transition outline-none hover:opacity-85 focus-visible:ring-4 focus-visible:ring-accent/30"
        >
          <Logo variant="full" size="sm" />
        </Link>

        <Link
          to="/register"
          className="inline-flex h-10 shrink-0 items-center gap-1.5 rounded-full bg-accent px-4 text-sm font-bold text-on-accent shadow-xs transition outline-none hover:bg-accent/90 focus-visible:ring-4 focus-visible:ring-accent/30"
        >
          <span>هنی‌چی رو امتحان کن</span>
          <ArrowLeft className="size-4" aria-hidden="true" />
        </Link>
      </div>
    </header>
  );
}

function PublicProfileNotFound() {
  return (
    <div className="mx-auto flex w-full max-w-lg flex-col items-center py-16 text-center sm:py-24">
      <Card className="flex w-full flex-col items-center gap-5 p-8 sm:p-10">
        <span className="grid size-16 place-items-center rounded-full bg-accent-soft text-accent">
          <Lock className="size-7" aria-hidden="true" />
        </span>

        <div className="flex flex-col gap-2">
          <h1 className="text-2xl font-black text-ink">این پروفایل عمومی نیست</h1>
          <p className="text-sm leading-relaxed text-ink-soft">
            ممکن است این کاربر اشتراک‌گذاری پروفایل خود را غیرفعال کرده باشد یا این نام کاربری وجود نداشته
            باشد.
          </p>
        </div>

        <div className="flex flex-wrap items-center justify-center gap-3 pt-1">
          <Link
            to="/register"
            className="inline-flex h-11 items-center gap-1.5 rounded-full bg-accent px-5 text-sm font-bold text-on-accent transition outline-none hover:bg-accent/90 focus-visible:ring-4 focus-visible:ring-accent/30"
          >
            هنی‌چی رو امتحان کن
            <ArrowLeft className="size-4" aria-hidden="true" />
          </Link>
          <Link
            to="/"
            className="inline-flex h-11 items-center rounded-full border border-line bg-paper px-5 text-sm font-bold text-ink transition outline-none hover:border-ink/40 focus-visible:ring-4 focus-visible:ring-accent/30"
          >
            صفحه‌ی اصلی
          </Link>
        </div>
      </Card>
    </div>
  );
}

function PublicBadgesGrid({badges, totalCount}: {badges: PublicBadge[]; totalCount?: number | null}) {
  return (
    <Card className="flex flex-col gap-5 p-6 sm:p-7">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-2.5">
          <span className="grid size-9 shrink-0 place-items-center rounded-2xl bg-accent-soft text-accent">
            <Award className="size-5" aria-hidden="true" />
          </span>
          <h2 className="text-lg font-black text-ink">نشان‌ها و دستاوردها</h2>
        </div>

        <Badge variant="accent">{toFaNumber(totalCount ?? badges.length)} نشان</Badge>
      </div>

      <div className="grid grid-cols-2 gap-3.5 sm:grid-cols-3 lg:grid-cols-4">
        {badges.map((badge) => {
          const unlockedFa = badge.unlockedAt ? formatJalaliDateFa(badge.unlockedAt) : null;
          return (
            <div
              key={badge.key}
              className={cn(
                'group relative flex flex-col items-center gap-3 rounded-2xl border border-accent/25 p-4 text-center transition',
                'bg-gradient-to-b from-accent-soft/25 via-surface to-surface ring-1 ring-accent/10'
              )}
            >
              <div className="relative flex items-center justify-center">
                <span
                  aria-hidden="true"
                  className="pointer-events-none absolute inset-1 rounded-full bg-accent/15 blur-lg"
                />
                <img
                  src={badge.imageUrl}
                  alt={badge.title}
                  loading="lazy"
                  className="relative size-20 object-contain drop-shadow-xs sm:size-22"
                />
              </div>

              <div className="flex flex-col items-center gap-1">
                <h3 className="text-sm font-black text-ink">
                  <BidiText>{badge.title}</BidiText>
                </h3>
                {badge.description && (
                  <p className="line-clamp-2 text-xs leading-relaxed text-ink-soft">
                    <BidiText>{badge.description}</BidiText>
                  </p>
                )}
              </div>

              {unlockedFa && (
                <span className="mt-auto inline-flex items-center gap-1 rounded-full bg-accent-soft/70 px-2.5 py-0.5 text-[11px] font-bold text-accent">
                  <Calendar className="size-3" aria-hidden="true" />
                  {unlockedFa}
                </span>
              )}
            </div>
          );
        })}
      </div>
    </Card>
  );
}

function PublicProjectsList({projects}: {projects: PublicProject[]}) {
  return (
    <Card className="flex flex-col gap-5 p-6 sm:p-7">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-2.5">
          <span className="grid size-9 shrink-0 place-items-center rounded-2xl bg-accent-soft text-accent">
            <BookOpen className="size-5" aria-hidden="true" />
          </span>
          <h2 className="text-lg font-black text-ink">مسیرهای یادگیری</h2>
        </div>

        <Badge variant="neutral">{toFaNumber(projects.length)} پروژه</Badge>
      </div>

      <div className="grid gap-4 md:grid-cols-2">
        {projects.map((project, index) => {
          const total = Math.max(0, project.totalSteps);
          const completed = Math.min(Math.max(0, project.completedSteps), total);
          const percent = total > 0 ? Math.round((completed / total) * 100) : 0;
          const isCompleted = Boolean(project.completedAt) || (total > 0 && completed >= total);
          const completedDateFa = project.completedAt ? formatJalaliDateFa(project.completedAt) : null;

          return (
            <div
              key={`${project.title}-${index}`}
              className="flex flex-col gap-3 rounded-2xl border border-line bg-paper/50 p-4 sm:p-5"
            >
              <div className="flex items-start justify-between gap-3">
                <h3 className="text-base font-black text-ink">
                  <BidiText>{project.title}</BidiText>
                </h3>
                {isCompleted && (
                  <span className="inline-flex shrink-0 items-center gap-1 rounded-full bg-success-soft px-2.5 py-0.5 text-[11px] font-bold text-success">
                    <CheckCircle2 className="size-3" aria-hidden="true" />
                    تکمیل‌شده
                  </span>
                )}
              </div>

              <ProgressBar
                aria-label={project.title}
                value={completed}
                maxValue={Math.max(1, total)}
                tone={isCompleted ? 'ink' : 'accent'}
                size="sm"
              />

              <div className="flex flex-wrap items-center justify-between gap-2 text-xs font-semibold text-ink-soft">
                <span>
                  {toFaNumber(completed)} از {toFaNumber(total)} گام ({toFaNumber(percent)}٪)
                </span>
                {completedDateFa && <span>تکمیل در {completedDateFa}</span>}
              </div>
            </div>
          );
        })}
      </div>
    </Card>
  );
}

function PublicProfileView({profile}: {profile: PublicProfile}) {
  const memberSinceFa = useMemo(
    () => (profile.memberSince ? formatJalaliDateFa(profile.memberSince, 'MMMM yyyy') : ''),
    [profile.memberSince]
  );

  const heatmapDays = useMemo(
    () => (profile.heatmap ? mapPublicHeatmapToProgressDays(profile.heatmap) : null),
    [profile.heatmap]
  );

  const activeDaysCount = useMemo(
    () => (profile.heatmap ? countActivePublicHeatDays(profile.heatmap) : 0),
    [profile.heatmap]
  );

  const heatmapFrom = useMemo(() => daysAgoIsoDate(364), []);
  const heatmapTo = useMemo(() => daysAgoIsoDate(0), []);

  const hasStreak = Boolean(profile.streak);
  const hasBadgeCount = typeof profile.badgeCount === 'number';
  const hasStats = hasStreak || hasBadgeCount;
  const hasBadges = Boolean(profile.badges && profile.badges.length > 0);
  const hasProjects = Boolean(profile.projects && profile.projects.length > 0);

  return (
    <div className="flex flex-col gap-6">
      {/* Hero Card */}
      <Card className="overflow-hidden p-0">
        <div
          aria-hidden="true"
          className="h-24 bg-gradient-to-l from-accent-soft/90 via-accent-soft/35 to-paper sm:h-28"
        />

        <div className="flex flex-col gap-5 px-6 pb-7 sm:px-8 sm:pb-8">
          <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
            <div className="-mt-12 flex flex-col gap-4 sm:-mt-14 sm:flex-row sm:items-end sm:gap-5">
              <UserAvatar
                avatarKey={profile.avatarKey}
                name={profile.displayName}
                size="2xl"
                className="shadow-md ring-4 ring-surface"
              />

              <div className="flex flex-col gap-1.5 sm:pb-1">
                <h1 className="text-2xl font-black tracking-tight text-ink sm:text-3xl">
                  <BidiText>{profile.displayName}</BidiText>
                </h1>
                <div className="flex flex-wrap items-center gap-2 text-xs font-bold text-ink-soft">
                  <span className="inline-flex items-center rounded-full border border-line bg-paper px-2.5 py-1 text-ink">
                    <bdi dir="ltr">@{profile.handle}</bdi>
                  </span>
                  {memberSinceFa && (
                    <span className="inline-flex items-center gap-1 rounded-full border border-line bg-paper px-2.5 py-1">
                      <Calendar className="size-3.5 text-accent" aria-hidden="true" />
                      عضو از {memberSinceFa}
                    </span>
                  )}
                </div>
              </div>
            </div>
          </div>

          {profile.bio && (
            <p className="max-w-2xl text-sm leading-relaxed text-ink-soft sm:text-base">
              <BidiText>{profile.bio}</BidiText>
            </p>
          )}
        </div>
      </Card>

      {/* Streak & Badge Count Stats */}
      {hasStats && (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {profile.streak && (
            <>
              <Card className="flex items-center gap-4 p-5">
                <span className="grid size-12 shrink-0 place-items-center rounded-2xl bg-accent-soft text-accent">
                  <Flame className="size-6" aria-hidden="true" />
                </span>
                <div className="flex flex-col gap-0.5">
                  <span className="text-xs font-bold text-ink-soft">زنجیره‌ی فعلی</span>
                  <span className="text-2xl font-black text-ink">
                    {toFaNumber(profile.streak.current)}{' '}
                    <span className="text-sm font-bold text-ink-soft">روز</span>
                  </span>
                </div>
              </Card>

              <Card className="flex items-center gap-4 p-5">
                <span className="grid size-12 shrink-0 place-items-center rounded-2xl bg-accent-soft text-accent">
                  <Trophy className="size-6" aria-hidden="true" />
                </span>
                <div className="flex flex-col gap-0.5">
                  <span className="text-xs font-bold text-ink-soft">بیشترین زنجیره</span>
                  <span className="text-2xl font-black text-ink">
                    {toFaNumber(profile.streak.longest)}{' '}
                    <span className="text-sm font-bold text-ink-soft">روز</span>
                  </span>
                </div>
              </Card>
            </>
          )}

          {typeof profile.badgeCount === 'number' && (
            <Card className="flex items-center gap-4 p-5">
              <span className="grid size-12 shrink-0 place-items-center rounded-2xl bg-accent-soft text-accent">
                <Award className="size-6" aria-hidden="true" />
              </span>
              <div className="flex flex-col gap-0.5">
                <span className="text-xs font-bold text-ink-soft">نشان‌های بازشده</span>
                <span className="text-2xl font-black text-ink">
                  {toFaNumber(profile.badgeCount)}{' '}
                  <span className="text-sm font-bold text-ink-soft">نشان</span>
                </span>
              </div>
            </Card>
          )}
        </div>
      )}

      {/* Read-only Year Heatmap */}
      {heatmapDays && (
        <Card className="flex flex-col gap-5 p-6 sm:p-7">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex flex-col gap-0.5">
              <h2 className="text-lg font-black text-ink">تقویم مطالعه سالانه</h2>
              <p className="text-xs text-ink-soft">{toFaNumber(activeDaysCount)} روز فعال در سال گذشته</p>
            </div>
          </div>

          <Heatmap
            days={heatmapDays}
            from={heatmapFrom}
            to={heatmapTo}
            ariaLabel={`تقویم مطالعه‌ی ${profile.displayName}`}
            fit
          />
        </Card>
      )}

      {/* Badges Grid */}
      {hasBadges && profile.badges && (
        <PublicBadgesGrid badges={profile.badges} totalCount={profile.badgeCount} />
      )}

      {/* Projects with step progress */}
      {hasProjects && profile.projects && <PublicProjectsList projects={profile.projects} />}

      {/* Subtle footer */}
      <footer className="flex flex-wrap items-center justify-between gap-3 border-t border-line/70 pt-6 text-xs text-ink-soft">
        <div className="flex items-center gap-2">
          <Logo variant="mark" size="sm" aria-hidden="true" />
          <span className="font-semibold">ساخته‌شده با {APP_NAME} — همراه یادگیری هوش مصنوعی</span>
        </div>
        <Link
          to="/register"
          className="inline-flex items-center gap-1 font-bold text-accent transition hover:underline"
        >
          <Sparkles className="size-3.5" aria-hidden="true" />
          مسیر یادگیری خودت را بساز
        </Link>
      </footer>
    </div>
  );
}

function PublicProfilePage() {
  const {handle} = Route.useParams();

  const profileQuery = useGetPublicProfile(handle, {
    query: {
      retry: (failureCount, error) => !(error instanceof ApiError && error.status === 404) && failureCount < 2
    }
  });

  const profile = profileQuery.data?.status === 200 ? profileQuery.data.data : undefined;
  const isNotFound =
    profileQuery.data?.status === 404 ||
    (profileQuery.error instanceof ApiError && profileQuery.error.status === 404);

  useEffect(() => {
    const previousTitle = document.title;
    if (profile?.displayName) {
      document.title = `${profile.displayName} — ${APP_NAME}`;
    } else {
      document.title = `پروفایل — ${APP_NAME}`;
    }
    return () => {
      document.title = previousTitle;
    };
  }, [profile?.displayName]);

  return (
    <div className="min-h-dvh bg-paper text-ink">
      <PublicTopBar />

      <main className="mx-auto w-full max-w-5xl px-4 py-8 sm:px-6 lg:px-8 lg:py-10">
        {profileQuery.isPending && (
          <div className="flex flex-col gap-6">
            <Card className="h-56 animate-pulse bg-surface/70" />
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
              <Card className="h-24 animate-pulse bg-surface/70" />
              <Card className="h-24 animate-pulse bg-surface/70" />
              <Card className="h-24 animate-pulse bg-surface/70" />
            </div>
            <Card className="h-52 animate-pulse bg-surface/70" />
          </div>
        )}

        {!profileQuery.isPending && isNotFound && <PublicProfileNotFound />}

        {!profileQuery.isPending && !isNotFound && profileQuery.error && (
          <Card className="mx-auto flex max-w-lg flex-col items-start gap-4 p-6">
            <div className="flex items-center gap-2 text-danger">
              <AlertCircle className="size-5 shrink-0" />
              <h1 className="font-bold">دریافت پروفایل انجام نشد</h1>
            </div>
            <p className="text-sm text-ink-soft">{profileQuery.error.message}</p>
            <Button type="button" variant="outline" size="sm" onPress={() => void profileQuery.refetch()}>
              <RefreshCw className="size-3.5" />
              تلاش دوباره
            </Button>
          </Card>
        )}

        {!profileQuery.isPending && !isNotFound && !profileQuery.error && profile && (
          <PublicProfileView profile={profile} />
        )}
      </main>
    </div>
  );
}
