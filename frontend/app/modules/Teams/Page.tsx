import {createFileRoute, Link} from '@tanstack/react-router';
import {AlertCircle, ArrowLeft, BookOpen, Plus, RefreshCw, Users} from 'lucide-react';
import {useMemo, useState} from 'react';

import {useListTeams} from '@API/Proxy/endpoints/teams/teams';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {HeaderBreadcrumb, PageHeader} from '@components/widget/AppBar';
import {toFaNumber} from '@utils/number';

import {CreateTeamDialog} from './components/CreateTeamDialog';
import {TEAM_ROLE_META} from './constants';

export const Route = createFileRoute('/_protected/_page/teams')({
  component: TeamsPage
});

function TeamsPage() {
  const [isCreateOpen, setIsCreateOpen] = useState(false);
  const teamsQuery = useListTeams();

  const teams = useMemo(
    () => (teamsQuery.data?.status === 200 ? teamsQuery.data.data : []),
    [teamsQuery.data]
  );

  const headerActions = useMemo(
    () => (
      <Button type="button" size="sm" onPress={() => setIsCreateOpen(true)}>
        <Plus className="size-4" aria-hidden="true" />
        ساخت تیم
      </Button>
    ),
    []
  );

  return (
    <>
      <PageHeader title={<HeaderBreadcrumb current="تیم‌ها" />} actions={headerActions} />

      <section className="flex flex-col gap-6">
        {teamsQuery.isPending ? (
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {[1, 2, 3].map((i) => (
              <Card key={i} className="h-40 animate-pulse bg-surface/70" />
            ))}
          </div>
        ) : teamsQuery.error ? (
          <Card className="flex flex-col items-start gap-4 p-6">
            <div className="flex items-center gap-2 text-danger">
              <AlertCircle className="size-5 shrink-0" aria-hidden="true" />
              <p className="font-bold">دریافت فهرست تیم‌ها انجام نشد</p>
            </div>
            <p className="text-sm text-ink-soft">{teamsQuery.error.message}</p>
            <Button type="button" variant="outline" size="sm" onPress={() => void teamsQuery.refetch()}>
              <RefreshCw className="size-3.5" aria-hidden="true" />
              تلاش دوباره
            </Button>
          </Card>
        ) : teams.length === 0 ? (
          <Card className="flex flex-col items-center gap-4 px-6 py-14 text-center">
            <span className="grid size-14 place-items-center rounded-2xl bg-accent-soft text-accent">
              <Users className="size-7" aria-hidden="true" />
            </span>
            <div className="flex max-w-md flex-col gap-1.5">
              <h2 className="text-lg font-black text-ink">هنوز عضو هیچ تیمی نیستید</h2>
              <p className="text-sm leading-relaxed text-ink-soft">
                تیم خودتان را بسازید، هم‌تیمی‌ها را با لینک دعوت کنید و برنامه‌های یادگیری مشترک تعریف کنید.
              </p>
            </div>
            <Button type="button" onPress={() => setIsCreateOpen(true)}>
              <Plus className="size-4" aria-hidden="true" />
              ساخت تیم
            </Button>
          </Card>
        ) : (
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {teams.map((team) => {
              const roleMeta = TEAM_ROLE_META[team.myRole];
              return (
                <Link
                  key={team.id}
                  to="/teams/$teamId"
                  params={{teamId: team.id}}
                  className="group block rounded-card outline-none focus-visible:ring-4 focus-visible:ring-accent/30"
                >
                  <Card className="flex h-full flex-col justify-between gap-5 p-6 transition group-hover:border-ink/30 group-hover:shadow-md">
                    <div className="flex items-start justify-between gap-3">
                      <h2 className="min-w-0 truncate text-lg font-black text-ink group-hover:text-accent">
                        <BidiText>{team.name}</BidiText>
                      </h2>
                      <Badge variant={roleMeta.tone}>{roleMeta.label}</Badge>
                    </div>

                    <div className="flex items-center justify-between gap-3 border-t border-line/70 pt-4 text-xs font-semibold text-ink-soft">
                      <div className="flex items-center gap-4">
                        <span className="inline-flex items-center gap-1.5">
                          <Users className="size-3.5" aria-hidden="true" />
                          {toFaNumber(team.memberCount)} عضو
                        </span>
                        <span className="inline-flex items-center gap-1.5">
                          <BookOpen className="size-3.5" aria-hidden="true" />
                          {toFaNumber(team.projectCount)} پروژه
                        </span>
                      </div>
                      <ArrowLeft
                        className="size-4 text-ink-soft transition-transform group-hover:-translate-x-0.5 group-hover:text-ink"
                        aria-hidden="true"
                      />
                    </div>
                  </Card>
                </Link>
              );
            })}
          </div>
        )}
      </section>

      <CreateTeamDialog isOpen={isCreateOpen} onOpenChange={setIsCreateOpen} />
    </>
  );
}
