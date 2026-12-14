import {Link} from '@tanstack/react-router';
import {AlertCircle, ArrowLeft, BookOpen, Globe, Lock, Plus, RefreshCw, Users} from 'lucide-react';
import {useMemo} from 'react';

import {useListTeams} from '@API/Proxy/endpoints/teams/teams';
import {TEAM_ROLE_META} from '@Teams/constants';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {stagger} from '@utils/motion';
import {toFaNumber} from '@utils/number';

import {GROUP_CATEGORY_LABELS} from '../constants';

export type MyGroupsTabProps = {
  onCreateGroup: () => void;
};

export const MyGroupsTab = ({onCreateGroup}: MyGroupsTabProps) => {
  const teamsQuery = useListTeams();

  const teams = useMemo(
    () => (teamsQuery.data?.status === 200 ? teamsQuery.data.data : []),
    [teamsQuery.data]
  );

  if (teamsQuery.isPending) {
    return (
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {[1, 2, 3].map((i) => (
          <Card key={i} className="h-44 animate-pulse bg-surface/70" />
        ))}
      </div>
    );
  }

  if (teamsQuery.error) {
    return (
      <Card className="flex flex-col items-start gap-4 p-6">
        <div className="flex items-center gap-2 text-danger">
          <AlertCircle className="size-5 shrink-0" aria-hidden="true" />
          <p className="font-bold">دریافت فهرست گروه‌ها انجام نشد</p>
        </div>
        <p className="text-sm text-ink-soft">{teamsQuery.error.message}</p>
        <Button type="button" variant="outline" size="sm" onPress={() => void teamsQuery.refetch()}>
          <RefreshCw className="size-3.5" aria-hidden="true" />
          تلاش دوباره
        </Button>
      </Card>
    );
  }

  if (teams.length === 0) {
    return (
      <Card className="flex flex-col items-center gap-4 px-6 py-14 text-center">
        <span className="grid size-14 place-items-center rounded-2xl bg-accent-soft text-accent">
          <Users className="size-7" aria-hidden="true" />
        </span>
        <div className="flex max-w-md flex-col gap-1.5">
          <h2 className="text-lg font-black text-ink">هنوز عضو هیچ گروهی نیستید</h2>
          <p className="text-sm leading-relaxed text-ink-soft">
            گروه خودتان را بسازید، هم‌گروهی‌ها را دعوت کنید یا در تب کاوش به گروه‌های یادگیری بپیوندید.
          </p>
        </div>
        <Button type="button" onPress={onCreateGroup}>
          <Plus className="size-4" aria-hidden="true" />
          ساخت گروه
        </Button>
      </Card>
    );
  }

  return (
    <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
      {teams.map((team, index) => {
        const roleMeta = TEAM_ROLE_META[team.myRole];
        const isPrivate = team.access === 'private';
        return (
          <Link
            key={team.id}
            to="/teams/$teamId"
            params={{teamId: team.id}}
            style={stagger(index)}
            className="group motion-stagger block rounded-card outline-none focus-visible:ring-4 focus-visible:ring-accent/30"
          >
            <Card className="flex h-full flex-col justify-between gap-4 p-5 transition group-hover:border-ink/30 group-hover:shadow-md">
              <div className="flex flex-col gap-2.5">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="flex flex-wrap items-center gap-1.5">
                    <Badge variant="accent">{GROUP_CATEGORY_LABELS[team.category]}</Badge>
                    <Badge variant="neutral">
                      {isPrivate ? (
                        <>
                          <Lock className="size-3" aria-hidden="true" />
                          خصوصی
                        </>
                      ) : (
                        <>
                          <Globe className="size-3" aria-hidden="true" />
                          عمومی
                        </>
                      )}
                    </Badge>
                  </div>
                  <Badge variant={roleMeta.tone}>{roleMeta.label}</Badge>
                </div>

                <h2 className="min-w-0 truncate text-lg font-black text-ink group-hover:text-accent">
                  <BidiText>{team.name}</BidiText>
                </h2>

                <p className="text-xs font-semibold text-ink-soft">
                  کد گروه:{' '}
                  <span dir="ltr" className="font-mono tracking-wider text-ink">
                    {team.code}
                  </span>
                </p>
              </div>

              <div className="flex items-center justify-between gap-3 border-t border-line/70 pt-3.5 text-xs font-semibold text-ink-soft">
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
  );
};
