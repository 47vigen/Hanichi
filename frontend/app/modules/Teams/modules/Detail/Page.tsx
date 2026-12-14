import {createFileRoute, Link} from '@tanstack/react-router';
import {
  AlertCircle,
  BookOpen,
  Globe,
  Link2,
  Lock,
  MessageCircle,
  RefreshCw,
  Settings,
  Star,
  UserPlus,
  Users
} from 'lucide-react';
import {useMemo} from 'react';
import {SelectionIndicator, Tab, TabList, TabPanel, Tabs} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import {useListConversations} from '@API/Proxy/endpoints/chat/chat';
import {useGetGroup, useListGroupRatings} from '@API/Proxy/endpoints/groups/groups';
import {useGetTeam} from '@API/Proxy/endpoints/teams/teams';
import {GroupCodeCopy, GroupRatingWidget, GroupReviewsList} from '@Groups/components';
import {GROUP_CATEGORY_LABELS} from '@Groups/constants';
import {formatRatingFa} from '@Groups/utils';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {HeaderBreadcrumb, PageHeader} from '@components/widget/AppBar';
import {useCurrentUser} from '@libs/Authentication';
import {toFaNumber} from '@utils/number';

import {TEAM_ROLE_META} from '../../constants';
import {isTeamManagerRole} from '../../utils';
import {TeamInvitesSection} from './components/TeamInvitesSection';
import {TeamJoinRequestsSection} from './components/TeamJoinRequestsSection';
import {TeamMembersSection} from './components/TeamMembersSection';
import {TeamProjectsSection} from './components/TeamProjectsSection';
import {TeamSettingsSection} from './components/TeamSettingsSection';

export const Route = createFileRoute('/_protected/_page/teams/$teamId')({
  component: TeamDetailPage
});

const tabClasses = ({isSelected, isFocusVisible}: {isSelected: boolean; isFocusVisible: boolean}) =>
  cn(
    'relative isolate inline-flex cursor-pointer items-center gap-2 rounded-full px-4 py-2 text-sm font-bold transition-colors duration-200 outline-none',
    isSelected ? 'text-paper' : 'text-ink-soft hover:bg-ink/5 hover:text-ink',
    isFocusVisible && 'ring-4 ring-accent/30'
  );

function TeamDetailPage() {
  const {teamId} = Route.useParams();
  const currentUser = useCurrentUser();
  const teamQuery = useGetTeam(teamId);
  const team = teamQuery.data?.status === 200 ? teamQuery.data.data : undefined;

  const groupCardQuery = useGetGroup(teamId, {query: {enabled: Boolean(team)}});
  const groupCard = groupCardQuery.data?.status === 200 ? groupCardQuery.data.data : undefined;

  const ratingsQuery = useListGroupRatings(teamId, {query: {enabled: Boolean(team)}});
  const conversationsQuery = useListConversations({query: {enabled: Boolean(team), staleTime: 60_000}});
  const groupConversation = useMemo(() => {
    if (conversationsQuery.data?.status !== 200) return undefined;
    return conversationsQuery.data.data.find((c) => c.kind === 'group' && c.teamId === teamId);
  }, [conversationsQuery.data, teamId]);
  const reviews = useMemo(
    () => (ratingsQuery.data?.status === 200 ? ratingsQuery.data.data : []),
    [ratingsQuery.data]
  );

  const myReview = useMemo(
    () => reviews.find((review) => review.user.userId === currentUser.id),
    [reviews, currentUser.id]
  );

  const isManager = isTeamManagerRole(team?.myRole);
  const isOwner = team?.myRole === 'owner';
  const roleMeta = team ? TEAM_ROLE_META[team.myRole] : null;
  const pendingRequests = team?.pendingRequestCount ?? 0;

  return (
    <>
      <PageHeader
        back={{to: '/groups', label: 'گروه‌ها'}}
        title={
          <HeaderBreadcrumb
            parent="گروه‌ها"
            parentLink={{to: '/groups'}}
            current={team?.name ?? 'گروه'}
            isCurrentBidi={Boolean(team)}
          />
        }
        actions={roleMeta ? <Badge variant={roleMeta.tone}>{roleMeta.label}</Badge> : undefined}
      />

      {teamQuery.isPending ? (
        <section className="flex flex-col gap-5">
          <Card className="h-32 animate-pulse bg-surface/70" />
          <div className="h-10 w-72 animate-pulse rounded-full bg-line/60" />
          <Card className="h-64 animate-pulse bg-surface/70" />
        </section>
      ) : teamQuery.error || !team ? (
        <Card className="mx-auto flex max-w-xl flex-col items-start gap-4 p-6">
          <div className="flex items-center gap-2 text-danger">
            <AlertCircle className="size-5 shrink-0" aria-hidden="true" />
            <p className="font-bold">
              {teamQuery.error?.status === 404 ? 'این گروه پیدا نشد' : 'دریافت اطلاعات گروه انجام نشد'}
            </p>
          </div>
          {teamQuery.error && <p className="text-sm text-ink-soft">{teamQuery.error.message}</p>}
          <div className="flex flex-wrap gap-2">
            {teamQuery.error?.status !== 404 && (
              <Button type="button" variant="outline" size="sm" onPress={() => void teamQuery.refetch()}>
                <RefreshCw className="size-3.5" aria-hidden="true" />
                تلاش دوباره
              </Button>
            )}
            <Link
              to="/groups"
              className="inline-flex h-9 items-center justify-center rounded-full bg-ink px-4 text-sm font-bold text-paper"
            >
              بازگشت به گروه‌ها
            </Link>
          </div>
        </Card>
      ) : (
        <section className="flex flex-col gap-6">
          {/* Group info header */}
          <Card className="flex flex-col gap-3 p-5 sm:p-6">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div className="flex flex-wrap items-center gap-2">
                <Badge variant="accent">{GROUP_CATEGORY_LABELS[team.category]}</Badge>
                {team.access === 'private' ? (
                  <Badge variant="neutral">
                    <Lock className="size-3" aria-hidden="true" />
                    خصوصی
                  </Badge>
                ) : (
                  <Badge variant="neutral">
                    <Globe className="size-3" aria-hidden="true" />
                    عمومی
                  </Badge>
                )}
                <GroupCodeCopy code={team.code} />
              </div>

              {team.ratingAvg != null && team.ratingCount > 0 ? (
                <span className="inline-flex items-center gap-1.5 rounded-full border border-line bg-paper px-3 py-1 text-xs font-bold text-ink">
                  <Star className="size-3.5 fill-amber-500 text-amber-500" aria-hidden="true" />
                  <span>{formatRatingFa(team.ratingAvg)}</span>
                  <span className="font-medium text-ink-soft">({toFaNumber(team.ratingCount)} رأی)</span>
                </span>
              ) : (
                <span className="inline-flex items-center gap-1 text-xs font-semibold text-ink-soft">
                  <Star className="size-3.5" aria-hidden="true" />
                  بدون امتیاز
                </span>
              )}
            </div>

            <div className="flex flex-wrap items-center justify-between gap-3">
              <h1 className="text-2xl font-black tracking-tight text-ink sm:text-3xl">
                <BidiText>{team.name}</BidiText>
              </h1>

              {groupConversation ? (
                <Link
                  to="/chat/$conversationId"
                  params={{conversationId: groupConversation.id}}
                  className="inline-flex h-9 shrink-0 items-center gap-2 rounded-full bg-accent px-4 text-sm font-bold text-on-accent transition outline-none hover:bg-accent/90 focus-visible:ring-4 focus-visible:ring-accent/30"
                >
                  <MessageCircle className="size-4" aria-hidden="true" />
                  گفتگوی گروه
                </Link>
              ) : (
                <Link
                  to="/chat"
                  className="inline-flex h-9 shrink-0 items-center gap-2 rounded-full border border-line bg-paper px-4 text-sm font-bold text-ink transition outline-none hover:border-ink/40 focus-visible:ring-4 focus-visible:ring-accent/30"
                >
                  <MessageCircle className="size-4" aria-hidden="true" />
                  گفتگوی گروه
                </Link>
              )}
            </div>

            {team.description && (
              <p className="max-w-3xl text-sm leading-relaxed text-ink-soft">
                <BidiText>{team.description}</BidiText>
              </p>
            )}
          </Card>

          <Tabs defaultSelectedKey="projects" className="flex flex-col gap-6">
            <TabList
              aria-label="بخش‌های گروه"
              className="flex flex-nowrap items-center gap-1.5 overflow-x-auto border-b border-line pb-4 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden [&>*]:shrink-0 [&>*]:whitespace-nowrap"
            >
              <Tab id="projects" className={tabClasses}>
                <SelectionIndicator className="motion-tab-indicator" />
                <BookOpen className="size-4" aria-hidden="true" />
                پروژه‌های گروه
                <span className="text-xs opacity-75">({toFaNumber(team.projects.length)})</span>
              </Tab>

              <Tab id="members" className={tabClasses}>
                <SelectionIndicator className="motion-tab-indicator" />
                <Users className="size-4" aria-hidden="true" />
                اعضا
                <span className="text-xs opacity-75">({toFaNumber(team.members.length)})</span>
              </Tab>

              <Tab id="ratings" className={tabClasses}>
                <SelectionIndicator className="motion-tab-indicator" />
                <Star className="size-4" aria-hidden="true" />
                امتیازها
                {team.ratingCount > 0 && (
                  <span className="text-xs opacity-75">({toFaNumber(team.ratingCount)})</span>
                )}
              </Tab>

              {isManager && (
                <Tab id="requests" className={tabClasses}>
                  <SelectionIndicator className="motion-tab-indicator" />
                  <UserPlus className="size-4" aria-hidden="true" />
                  درخواست‌های عضویت
                  {pendingRequests > 0 && (
                    <span className="inline-flex h-5 min-w-5 items-center justify-center rounded-full bg-accent px-1.5 text-[11px] font-black text-on-accent">
                      {toFaNumber(pendingRequests)}
                    </span>
                  )}
                </Tab>
              )}

              {isManager && (
                <Tab id="invites" className={tabClasses}>
                  <SelectionIndicator className="motion-tab-indicator" />
                  <Link2 className="size-4" aria-hidden="true" />
                  دعوت
                  {team.invites && team.invites.length > 0 && (
                    <span className="text-xs opacity-75">({toFaNumber(team.invites.length)})</span>
                  )}
                </Tab>
              )}

              {isManager && (
                <Tab id="settings" className={tabClasses}>
                  <SelectionIndicator className="motion-tab-indicator" />
                  <Settings className="size-4" aria-hidden="true" />
                  تنظیمات
                </Tab>
              )}
            </TabList>

            <TabPanel id="projects" className="motion-fade outline-none">
              <TeamProjectsSection team={team} />
            </TabPanel>

            <TabPanel id="members" className="motion-fade outline-none">
              <TeamMembersSection team={team} />
            </TabPanel>

            <TabPanel id="ratings" className="flex flex-col gap-5 outline-none">
              {!isOwner && (
                <GroupRatingWidget
                  teamId={team.id}
                  initialStars={groupCard?.myRating ?? myReview?.stars ?? null}
                  initialComment={myReview?.comment ?? null}
                />
              )}

              <Card className="overflow-hidden">
                <div className="flex items-center justify-between gap-3 border-b border-line px-6 py-4">
                  <h2 className="text-base font-black text-ink">دیدگاه‌های اعضا</h2>
                  {team.ratingAvg != null && team.ratingCount > 0 && (
                    <span className="inline-flex items-center gap-1 text-xs font-bold text-ink">
                      <Star className="size-3.5 fill-amber-500 text-amber-500" aria-hidden="true" />
                      {formatRatingFa(team.ratingAvg)} ({toFaNumber(team.ratingCount)} رأی)
                    </span>
                  )}
                </div>
                <div className="p-6">
                  {ratingsQuery.error ? (
                    <p className="text-sm text-ink-soft">دریافت امتیازها و دیدگاه‌ها انجام نشد.</p>
                  ) : (
                    <GroupReviewsList reviews={reviews} isLoading={ratingsQuery.isPending} />
                  )}
                </div>
              </Card>
            </TabPanel>

            {isManager && (
              <TabPanel id="requests" className="motion-fade outline-none">
                <TeamJoinRequestsSection team={team} />
              </TabPanel>
            )}

            {isManager && (
              <TabPanel id="invites" className="motion-fade outline-none">
                <TeamInvitesSection team={team} />
              </TabPanel>
            )}

            {isManager && (
              <TabPanel id="settings" className="motion-fade outline-none">
                <TeamSettingsSection team={team} />
              </TabPanel>
            )}
          </Tabs>
        </section>
      )}
    </>
  );
}
