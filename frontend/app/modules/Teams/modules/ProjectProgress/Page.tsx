import {createFileRoute, Link} from '@tanstack/react-router';
import {AlertCircle, ExternalLink, Info, RefreshCw} from 'lucide-react';

import {useGetTeam, useGetTeamProjectProgress} from '@API/Proxy/endpoints/teams/teams';

import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {HeaderBreadcrumb, PageHeader} from '@components/widget/AppBar';
import {useCurrentUser} from '@libs/Authentication';

import {isTeamManagerRole} from '../../utils';
import {GroupInsightsPanel} from './components/GroupInsightsPanel';
import {MemberProgressTable} from './components/MemberProgressTable';
import {StepStatusMatrix} from './components/StepStatusMatrix';

export const Route = createFileRoute('/_protected/_page/teams/$teamId/projects/$teamProjectId')({
  component: TeamProjectProgressPage
});

function TeamProjectProgressPage() {
  const {teamId, teamProjectId} = Route.useParams();
  const currentUser = useCurrentUser();

  const teamQuery = useGetTeam(teamId);
  const progressQuery = useGetTeamProjectProgress(teamId, teamProjectId);

  const team = teamQuery.data?.status === 200 ? teamQuery.data.data : undefined;
  const progress = progressQuery.data?.status === 200 ? progressQuery.data.data : undefined;
  const teamProject = team?.projects.find((p) => p.id === teamProjectId);

  const isManager = isTeamManagerRole(team?.myRole);
  const showPrivateSelfOnlyNote = Boolean(progress && !isManager && progress.visibility === 'managers');

  const headerActions = teamProject?.myProjectId ? (
    <Link
      to="/projects/$projectId"
      params={{projectId: teamProject.myProjectId}}
      className="inline-flex h-9 items-center gap-1.5 rounded-full border border-line bg-surface px-3.5 text-xs font-bold text-ink transition outline-none hover:border-ink/40 hover:bg-paper focus-visible:ring-4 focus-visible:ring-accent/30"
    >
      <ExternalLink className="size-3.5 text-ink-soft" aria-hidden="true" />
      پروژه‌ی من
    </Link>
  ) : undefined;

  return (
    <>
      <PageHeader
        back={{to: '/teams/$teamId', params: {teamId}, label: team?.name ?? 'گروه'}}
        title={
          <HeaderBreadcrumb
            parent={team?.name ?? 'گروه'}
            parentLink={{to: '/teams/$teamId', params: {teamId}}}
            current={progress?.title ?? teamProject?.title ?? 'پیشرفت پروژه'}
            isCurrentBidi
          />
        }
        actions={headerActions}
      />

      {progressQuery.isPending ? (
        <section className="flex flex-col gap-6">
          <Card className="h-64 animate-pulse bg-surface/70" />
          <Card className="h-52 animate-pulse bg-surface/70" />
        </section>
      ) : progressQuery.error || !progress ? (
        <Card className="mx-auto flex max-w-xl flex-col items-start gap-4 p-6">
          <div className="flex items-center gap-2 text-danger">
            <AlertCircle className="size-5 shrink-0" aria-hidden="true" />
            <p className="font-bold">
              {progressQuery.error?.status === 404
                ? 'این پروژه‌ی گروه پیدا نشد'
                : 'دریافت گزارش پیشرفت انجام نشد'}
            </p>
          </div>
          {progressQuery.error && <p className="text-sm text-ink-soft">{progressQuery.error.message}</p>}
          <div className="flex flex-wrap gap-2">
            {progressQuery.error?.status !== 404 && (
              <Button type="button" variant="outline" size="sm" onPress={() => void progressQuery.refetch()}>
                <RefreshCw className="size-3.5" aria-hidden="true" />
                تلاش دوباره
              </Button>
            )}
            <Link
              to="/teams/$teamId"
              params={{teamId}}
              className="inline-flex h-9 items-center justify-center rounded-full bg-ink px-4 text-sm font-bold text-paper"
            >
              بازگشت به گروه
            </Link>
          </div>
        </Card>
      ) : (
        <section className="flex flex-col gap-6">
          {showPrivateSelfOnlyNote && (
            <div
              role="note"
              className="flex items-start gap-3 rounded-2xl border border-line bg-surface px-4 py-3.5 text-sm text-ink-soft"
            >
              <Info className="mt-0.5 size-4 shrink-0 text-accent" aria-hidden="true" />
              <p>
                مدیر گروه نمایش پیشرفت را فقط برای مدیران تنظیم کرده است؛ در این صفحه فقط پیشرفت خودتان نمایش
                داده می‌شود.
              </p>
            </div>
          )}

          {progress.members.length === 0 ? (
            <Card className="px-6 py-12 text-center text-sm text-ink-soft">
              هنوز عضوی در این پروژه پیشرفت ثبت نکرده است.
            </Card>
          ) : (
            <>
              <MemberProgressTable members={progress.members} currentUserId={currentUser.id} />
              <StepStatusMatrix members={progress.members} />
            </>
          )}

          {isManager && <GroupInsightsPanel teamId={teamId} teamProjectId={teamProjectId} />}
        </section>
      )}
    </>
  );
}
