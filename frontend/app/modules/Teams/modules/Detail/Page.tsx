import {createFileRoute, Link} from '@tanstack/react-router';
import {AlertCircle, BookOpen, Link2, RefreshCw, Settings, Users} from 'lucide-react';
import {Tab, TabList, TabPanel, Tabs} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import {useGetTeam} from '@API/Proxy/endpoints/teams/teams';

import {Badge} from '@components/ui/Badge';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {HeaderBreadcrumb, PageHeader} from '@components/widget/AppBar';
import {toFaNumber} from '@utils/number';

import {TEAM_ROLE_META} from '../../constants';
import {isTeamManagerRole} from '../../utils';
import {TeamInvitesSection} from './components/TeamInvitesSection';
import {TeamMembersSection} from './components/TeamMembersSection';
import {TeamProjectsSection} from './components/TeamProjectsSection';
import {TeamSettingsSection} from './components/TeamSettingsSection';

export const Route = createFileRoute('/_protected/_page/teams/$teamId')({
  component: TeamDetailPage
});

const tabClasses = ({isSelected, isFocusVisible}: {isSelected: boolean; isFocusVisible: boolean}) =>
  cn(
    'inline-flex cursor-pointer items-center gap-2 rounded-full px-4 py-2 text-sm font-bold transition outline-none',
    isSelected ? 'bg-ink text-paper' : 'text-ink-soft hover:bg-ink/5 hover:text-ink',
    isFocusVisible && 'ring-4 ring-accent/30'
  );

function TeamDetailPage() {
  const {teamId} = Route.useParams();
  const teamQuery = useGetTeam(teamId);
  const team = teamQuery.data?.status === 200 ? teamQuery.data.data : undefined;

  const isManager = isTeamManagerRole(team?.myRole);
  const roleMeta = team ? TEAM_ROLE_META[team.myRole] : null;

  return (
    <>
      <PageHeader
        back={{to: '/teams', label: 'تیم‌ها'}}
        title={
          <HeaderBreadcrumb
            parent="تیم‌ها"
            parentLink={{to: '/teams'}}
            current={team?.name ?? 'تیم'}
            isCurrentBidi={Boolean(team)}
          />
        }
        actions={roleMeta ? <Badge variant={roleMeta.tone}>{roleMeta.label}</Badge> : undefined}
      />

      {teamQuery.isPending ? (
        <section className="flex flex-col gap-5">
          <div className="h-10 w-72 animate-pulse rounded-full bg-line/60" />
          <Card className="h-64 animate-pulse bg-surface/70" />
        </section>
      ) : teamQuery.error || !team ? (
        <Card className="mx-auto flex max-w-xl flex-col items-start gap-4 p-6">
          <div className="flex items-center gap-2 text-danger">
            <AlertCircle className="size-5 shrink-0" aria-hidden="true" />
            <p className="font-bold">
              {teamQuery.error?.status === 404 ? 'این تیم پیدا نشد' : 'دریافت اطلاعات تیم انجام نشد'}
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
              to="/teams"
              className="inline-flex h-9 items-center justify-center rounded-full bg-ink px-4 text-sm font-bold text-paper"
            >
              بازگشت به تیم‌ها
            </Link>
          </div>
        </Card>
      ) : (
        <Tabs defaultSelectedKey="projects" className="flex flex-col gap-6">
          <TabList
            aria-label="بخش‌های تیم"
            className="flex flex-wrap items-center gap-1.5 border-b border-line pb-4"
          >
            <Tab id="projects" className={tabClasses}>
              <BookOpen className="size-4" aria-hidden="true" />
              پروژه‌های تیم
              <span className="text-xs opacity-75">({toFaNumber(team.projects.length)})</span>
            </Tab>

            <Tab id="members" className={tabClasses}>
              <Users className="size-4" aria-hidden="true" />
              اعضا
              <span className="text-xs opacity-75">({toFaNumber(team.members.length)})</span>
            </Tab>

            {isManager && (
              <Tab id="invites" className={tabClasses}>
                <Link2 className="size-4" aria-hidden="true" />
                دعوت
                {team.invites && team.invites.length > 0 && (
                  <span className="text-xs opacity-75">({toFaNumber(team.invites.length)})</span>
                )}
              </Tab>
            )}

            {isManager && (
              <Tab id="settings" className={tabClasses}>
                <Settings className="size-4" aria-hidden="true" />
                تنظیمات
              </Tab>
            )}
          </TabList>

          <TabPanel id="projects" className="outline-none">
            <TeamProjectsSection team={team} />
          </TabPanel>

          <TabPanel id="members" className="outline-none">
            <TeamMembersSection team={team} />
          </TabPanel>

          {isManager && (
            <TabPanel id="invites" className="outline-none">
              <TeamInvitesSection team={team} />
            </TabPanel>
          )}

          {isManager && (
            <TabPanel id="settings" className="outline-none">
              <TeamSettingsSection team={team} />
            </TabPanel>
          )}
        </Tabs>
      )}
    </>
  );
}
