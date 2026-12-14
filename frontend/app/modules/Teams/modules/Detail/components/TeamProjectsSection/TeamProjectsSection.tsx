import {useQueryClient} from '@tanstack/react-query';
import {Link, useNavigate} from '@tanstack/react-router';
import {BarChart3, BookOpen, CopyPlus, ExternalLink, Plus, Trash2} from 'lucide-react';
import {useMemo, useState} from 'react';
import {cn} from 'tailwind-variants';

import {useCloneGroupProject} from '@API/Proxy/endpoints/groups/groups';
import {getListProjectsQueryKey, useListProjects} from '@API/Proxy/endpoints/projects/projects';
import {
  getGetTeamQueryKey,
  getListTeamsQueryKey,
  useAddTeamProject,
  useRemoveTeamProject
} from '@API/Proxy/endpoints/teams/teams';
import type {ProjectSummary, Team, TeamProject} from '@API/Proxy/types';
import {getGroupErrorMessage} from '@Groups/utils';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Dialog} from '@components/ui/Dialog';
import {formatJalaliDateFa} from '@utils/date';
import {toFaNumber} from '@utils/number';

import {ConfirmActionDialog} from '../../../../components/ConfirmActionDialog';
import {getTeamMutationErrorMessage, getTeamProjectErrorMessage, isTeamManagerRole} from '../../../../utils';

export type TeamProjectsSectionProps = {
  team: Team;
};

const READY_PROJECT_STATUSES = new Set<ProjectSummary['status']>(['planned', 'active']);

export const TeamProjectsSection = ({team}: TeamProjectsSectionProps) => {
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const isManager = isTeamManagerRole(team.myRole);
  const [isPickerOpen, setIsPickerOpen] = useState(false);
  const [selectedProjectId, setSelectedProjectId] = useState<string | null>(null);
  const [removingProject, setRemovingProject] = useState<TeamProject | null>(null);
  const [cloningProjectId, setCloningProjectId] = useState<string | null>(null);
  const [cloneError, setCloneError] = useState<string | null>(null);

  const myProjectsQuery = useListProjects({query: {enabled: isManager && isPickerOpen}});
  const myProjects = useMemo(
    () => (myProjectsQuery.data?.status === 200 ? myProjectsQuery.data.data : []),
    [myProjectsQuery.data]
  );

  const sharedSourceIds = useMemo(
    () => new Set(team.projects.map((p) => p.managerProjectId)),
    [team.projects]
  );

  const readyProjects = useMemo(
    () => myProjects.filter((p) => READY_PROJECT_STATUSES.has(p.status)),
    [myProjects]
  );

  const addTeamProject = useAddTeamProject({
    mutation: {
      onSuccess: async () => {
        setIsPickerOpen(false);
        setSelectedProjectId(null);
        await Promise.all([
          queryClient.invalidateQueries({queryKey: getGetTeamQueryKey(team.id)}),
          queryClient.invalidateQueries({queryKey: getListTeamsQueryKey()})
        ]);
      }
    }
  });

  const removeTeamProject = useRemoveTeamProject({
    mutation: {
      onSuccess: async () => {
        setRemovingProject(null);
        await Promise.all([
          queryClient.invalidateQueries({queryKey: getGetTeamQueryKey(team.id)}),
          queryClient.invalidateQueries({queryKey: getListTeamsQueryKey()})
        ]);
      }
    }
  });

  const cloneGroupProject = useCloneGroupProject({
    mutation: {
      onSuccess: async (res) => {
        setCloneError(null);
        setCloningProjectId(null);
        await queryClient.invalidateQueries({queryKey: getListProjectsQueryKey()});
        if (res.status === 201) {
          await navigate({to: '/projects/$projectId', params: {projectId: res.data.projectId}});
        }
      },
      onError: (err) => {
        setCloningProjectId(null);
        setCloneError(getGroupErrorMessage(err, 'ساخت کپی مستقل انجام نشد.'));
      }
    }
  });

  const handleOpenPicker = () => {
    setSelectedProjectId(null);
    addTeamProject.reset();
    setIsPickerOpen(true);
  };

  const handleConfirmAdd = () => {
    if (!selectedProjectId) return;
    addTeamProject.mutate({teamId: team.id, data: {projectId: selectedProjectId}});
  };

  return (
    <div className="flex flex-col gap-4">
      <Card className="overflow-hidden">
        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-line px-6 py-4">
          <div className="flex items-center gap-2.5">
            <h2 className="text-base font-black text-ink">پروژه‌های گروه</h2>
            <span className="text-xs font-semibold text-ink-soft">
              {toFaNumber(team.projects.length)} پروژه
            </span>
          </div>
          {isManager && (
            <Button type="button" size="sm" onPress={handleOpenPicker}>
              <Plus className="size-4" aria-hidden="true" />
              افزودن پروژه
            </Button>
          )}
        </div>

        {cloneError && (
          <div className="border-b border-line px-6 py-3">
            <p
              role="alert"
              className="rounded-xl bg-danger-soft px-3.5 py-2.5 text-sm font-medium text-danger"
            >
              {cloneError}
            </p>
          </div>
        )}

        {team.projects.length === 0 ? (
          <div className="flex flex-col items-center gap-3 px-6 py-10 text-center">
            <span className="grid size-11 place-items-center rounded-2xl bg-paper text-ink-soft">
              <BookOpen className="size-5" aria-hidden="true" />
            </span>
            <p className="text-sm font-semibold text-ink">
              هنوز پروژه‌ای با این گروه به اشتراک گذاشته نشده است
            </p>
            <p className="max-w-md text-xs leading-relaxed text-ink-soft">
              {isManager
                ? 'یکی از پروژه‌هایتان را که برنامه‌ی آماده دارد انتخاب کنید تا هر عضو نسخه‌ی شخصی خودش را دریافت کند.'
                : 'وقتی مدیر گروه پروژه‌ای اضافه کند، نسخه‌ی شخصی آن برای شما ساخته می‌شود و اینجا نمایش داده می‌شود.'}
            </p>
          </div>
        ) : (
          <ul className="divide-y divide-line">
            {team.projects.map((project) => (
              <li
                key={project.id}
                className="flex flex-col gap-3 px-6 py-4 sm:flex-row sm:items-center sm:justify-between"
              >
                <div className="min-w-0">
                  <p className="truncate text-base font-bold text-ink">
                    <BidiText>{project.title}</BidiText>
                  </p>
                  <p className="mt-0.5 text-xs text-ink-soft">
                    {toFaNumber(project.totalSteps)} قدم · افزوده‌شده در{' '}
                    {formatJalaliDateFa(project.createdAt)}
                  </p>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                  {project.myProjectId && (
                    <Link
                      to="/projects/$projectId"
                      params={{projectId: project.myProjectId}}
                      className="inline-flex h-9 items-center gap-1.5 rounded-full border border-line bg-surface px-3.5 text-xs font-bold text-ink transition outline-none hover:border-ink/40 hover:bg-paper focus-visible:ring-4 focus-visible:ring-accent/30"
                    >
                      <ExternalLink className="size-3.5 text-ink-soft" aria-hidden="true" />
                      پروژه‌ی من
                    </Link>
                  )}

                  <Link
                    to="/teams/$teamId/projects/$teamProjectId"
                    params={{teamId: team.id, teamProjectId: project.id}}
                    className="inline-flex h-9 items-center gap-1.5 rounded-full bg-ink px-4 text-xs font-bold text-paper transition outline-none hover:bg-ink/90 focus-visible:ring-4 focus-visible:ring-accent/30"
                  >
                    <BarChart3 className="size-3.5" aria-hidden="true" />
                    داشبورد پیشرفت
                  </Link>

                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    isPending={cloningProjectId === project.id && cloneGroupProject.isPending}
                    onPress={() => {
                      setCloneError(null);
                      setCloningProjectId(project.id);
                      cloneGroupProject.mutate({teamId: team.id, teamProjectId: project.id});
                    }}
                    className="text-xs"
                  >
                    <CopyPlus className="size-3.5" aria-hidden="true" />
                    ساخت کپی مستقل برای خودم
                  </Button>

                  {isManager && (
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      onPress={() => {
                        removeTeamProject.reset();
                        setRemovingProject(project);
                      }}
                      className="text-danger hover:bg-danger-soft hover:text-danger"
                    >
                      <Trash2 className="size-3.5" aria-hidden="true" />
                      توقف اشتراک
                    </Button>
                  )}
                </div>
              </li>
            ))}
          </ul>
        )}
      </Card>

      <Dialog
        isOpen={isPickerOpen}
        onOpenChange={setIsPickerOpen}
        title="افزودن پروژه به گروه"
        description="پروژه‌ای را که برنامه‌ی آن آماده است انتخاب کنید. برای هر عضو یک نسخه‌ی شخصی ساخته می‌شود و تغییرات بعدی شما در قدم‌ها برای همه اعمال می‌شود."
      >
        <div className="flex flex-col gap-4">
          {myProjectsQuery.isPending ? (
            <div className="flex flex-col gap-2">
              {[1, 2, 3].map((i) => (
                <div key={i} className="h-14 animate-pulse rounded-2xl bg-paper" />
              ))}
            </div>
          ) : readyProjects.length === 0 ? (
            <div className="rounded-2xl border border-line bg-paper p-4 text-center text-sm text-ink-soft">
              پروژه‌ای با برنامه‌ی آماده ندارید. ابتدا برای یکی از پروژه‌هایتان برنامه بسازید.
            </div>
          ) : (
            <div
              role="radiogroup"
              aria-label="انتخاب پروژه"
              className="flex max-h-72 flex-col gap-2 overflow-y-auto"
            >
              {readyProjects.map((project) => {
                const alreadyShared = sharedSourceIds.has(project.id);
                const isSelected = selectedProjectId === project.id;
                return (
                  <button
                    key={project.id}
                    type="button"
                    role="radio"
                    aria-checked={isSelected}
                    disabled={alreadyShared}
                    onClick={() => setSelectedProjectId(project.id)}
                    className={cn(
                      'flex w-full cursor-pointer items-center justify-between gap-3 rounded-2xl border-2 px-4 py-3 text-start transition outline-none focus-visible:ring-4 focus-visible:ring-accent/30 disabled:cursor-not-allowed disabled:opacity-50',
                      isSelected
                        ? 'border-accent bg-accent-soft/40'
                        : 'border-line bg-surface hover:border-ink/30'
                    )}
                  >
                    <div className="min-w-0">
                      <p className="truncate text-sm font-bold text-ink">
                        <BidiText>{project.title}</BidiText>
                      </p>
                      <p className="truncate text-xs text-ink-soft">
                        <BidiText>{project.goal}</BidiText>
                      </p>
                    </div>
                    {alreadyShared && <Badge variant="neutral">اشتراک‌گذاشته‌شده</Badge>}
                  </button>
                );
              })}
            </div>
          )}

          {addTeamProject.error && (
            <p
              role="alert"
              className="rounded-xl bg-danger-soft px-3.5 py-2.5 text-sm font-medium text-danger"
            >
              {getTeamProjectErrorMessage(addTeamProject.error)}
            </p>
          )}

          <div className="flex items-center justify-end gap-2">
            <Button
              type="button"
              variant="ghost"
              size="sm"
              isDisabled={addTeamProject.isPending}
              onPress={() => setIsPickerOpen(false)}
            >
              انصراف
            </Button>
            <Button
              type="button"
              size="sm"
              isDisabled={!selectedProjectId}
              isPending={addTeamProject.isPending}
              onPress={handleConfirmAdd}
            >
              افزودن به گروه
            </Button>
          </div>
        </div>
      </Dialog>

      <ConfirmActionDialog
        isOpen={Boolean(removingProject)}
        onOpenChange={(open) => {
          if (!open) setRemovingProject(null);
        }}
        title="توقف اشتراک پروژه"
        description={
          <>
            اشتراک پروژه‌ی <strong className="text-ink">{removingProject?.title}</strong> از این گروه برداشته
            می‌شود. اعضای گروه نسخه‌ی شخصی خودشان را حفظ می‌کنند.
          </>
        }
        confirmLabel="توقف اشتراک"
        isPending={removeTeamProject.isPending}
        errorMessage={
          removeTeamProject.error
            ? getTeamMutationErrorMessage(removeTeamProject.error, 'توقف اشتراک انجام نشد.')
            : null
        }
        onConfirm={() => {
          if (!removingProject) return;
          removeTeamProject.mutate({teamId: team.id, teamProjectId: removingProject.id});
        }}
      />
    </div>
  );
};
