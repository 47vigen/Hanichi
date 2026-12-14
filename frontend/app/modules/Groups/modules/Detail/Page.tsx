import {useQueryClient} from '@tanstack/react-query';
import {createFileRoute, Link, useNavigate} from '@tanstack/react-router';
import {AlertCircle, BookOpen, CopyPlus, Globe, Lock, RefreshCw, Star, Users, X} from 'lucide-react';
import {useEffect, useMemo, useState} from 'react';

import {
  getGetGroupQueryKey,
  getListMyJoinRequestsQueryKey,
  useCancelMyJoinRequest,
  useCloneGroupProject,
  useGetGroup,
  useJoinGroup,
  useListGroupRatings
} from '@API/Proxy/endpoints/groups/groups';
import {getListProjectsQueryKey} from '@API/Proxy/endpoints/projects/projects';
import {getListTeamsQueryKey} from '@API/Proxy/endpoints/teams/teams';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {UserAvatar} from '@components/ui/UserAvatar';
import {HeaderBreadcrumb, PageHeader} from '@components/widget/AppBar';
import {toFaNumber} from '@utils/number';

import {GroupCodeCopy, GroupReviewsList, RequestJoinDialog} from '../../components';
import {GROUP_CATEGORY_LABELS} from '../../constants';
import {formatRatingFa, getGroupErrorMessage} from '../../utils';

export const Route = createFileRoute('/_protected/_page/groups/$teamId')({
  component: GroupDetailPage
});

function GroupDetailPage() {
  const {teamId} = Route.useParams();
  const navigate = useNavigate();
  const queryClient = useQueryClient();

  const [isRequestOpen, setIsRequestOpen] = useState(false);
  const [actionError, setActionError] = useState<string | null>(null);
  const [cloningProjectId, setCloningProjectId] = useState<string | null>(null);
  const [cloneError, setCloneError] = useState<string | null>(null);

  const groupQuery = useGetGroup(teamId);
  const group = groupQuery.data?.status === 200 ? groupQuery.data.data : undefined;

  useEffect(() => {
    if (group?.myStatus === 'joined') {
      void navigate({to: '/teams/$teamId', params: {teamId: group.id}, replace: true});
    }
  }, [group?.myStatus, group?.id, navigate]);

  const canSeeRatings = Boolean(group && (group.access === 'public' || group.myStatus === 'joined'));
  const ratingsQuery = useListGroupRatings(teamId, {
    query: {enabled: canSeeRatings}
  });
  const reviews = useMemo(
    () => (ratingsQuery.data?.status === 200 ? ratingsQuery.data.data : []),
    [ratingsQuery.data]
  );

  const joinGroup = useJoinGroup({
    mutation: {
      onSuccess: async () => {
        setActionError(null);
        await Promise.all([
          queryClient.invalidateQueries({queryKey: ['/api/groups/explore']}),
          queryClient.invalidateQueries({queryKey: getGetGroupQueryKey(teamId)}),
          queryClient.invalidateQueries({queryKey: getListTeamsQueryKey()})
        ]);
        await navigate({to: '/teams/$teamId', params: {teamId}, replace: true});
      },
      onError: (err) => {
        setActionError(getGroupErrorMessage(err, 'پیوستن به گروه انجام نشد.'));
      }
    }
  });

  const cancelRequest = useCancelMyJoinRequest({
    mutation: {
      onSuccess: async () => {
        setActionError(null);
        await Promise.all([
          queryClient.invalidateQueries({queryKey: ['/api/groups/explore']}),
          queryClient.invalidateQueries({queryKey: getGetGroupQueryKey(teamId)}),
          queryClient.invalidateQueries({queryKey: getListMyJoinRequestsQueryKey()})
        ]);
      },
      onError: (err) => {
        setActionError(getGroupErrorMessage(err, 'لغو درخواست انجام نشد.'));
      }
    }
  });

  const cloneProject = useCloneGroupProject({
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
        setCloneError(getGroupErrorMessage(err, 'ساخت کپی از پروژه انجام نشد.'));
      }
    }
  });

  const isPrivate = group?.access === 'private';

  return (
    <>
      <PageHeader
        back={{to: '/groups', label: 'گروه‌ها'}}
        title={
          <HeaderBreadcrumb
            parent="گروه‌ها"
            parentLink={{to: '/groups'}}
            current={group?.name ?? 'گروه'}
            isCurrentBidi={Boolean(group)}
          />
        }
      />

      {groupQuery.isPending || group?.myStatus === 'joined' ? (
        <section className="flex flex-col gap-5">
          <Card className="h-44 animate-pulse bg-surface/70" />
          <Card className="h-56 animate-pulse bg-surface/70" />
        </section>
      ) : groupQuery.error || !group ? (
        <Card className="mx-auto flex max-w-xl flex-col items-start gap-4 p-6">
          <div className="flex items-center gap-2 text-danger">
            <AlertCircle className="size-5 shrink-0" aria-hidden="true" />
            <p className="font-bold">
              {groupQuery.error?.status === 404 ? 'این گروه پیدا نشد' : 'دریافت اطلاعات گروه انجام نشد'}
            </p>
          </div>
          {groupQuery.error && <p className="text-sm text-ink-soft">{groupQuery.error.message}</p>}
          <div className="flex flex-wrap gap-2">
            {groupQuery.error?.status !== 404 && (
              <Button type="button" variant="outline" size="sm" onPress={() => void groupQuery.refetch()}>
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
          {/* Header card */}
          <Card className="flex flex-col gap-5 p-6">
            <div className="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
              <div className="flex min-w-0 flex-col gap-3">
                <div className="flex flex-wrap items-center gap-2">
                  <Badge variant="accent">{GROUP_CATEGORY_LABELS[group.category]}</Badge>
                  {isPrivate ? (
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
                  <GroupCodeCopy code={group.code} />
                </div>

                <h1 className="text-2xl font-black tracking-tight text-ink sm:text-3xl">
                  <BidiText>{group.name}</BidiText>
                </h1>

                {group.description && (
                  <p className="max-w-3xl text-sm leading-relaxed text-ink-soft">
                    <BidiText>{group.description}</BidiText>
                  </p>
                )}

                <div className="flex flex-wrap items-center gap-4 pt-1 text-xs font-semibold text-ink-soft">
                  <span className="inline-flex items-center gap-1.5">
                    <Users className="size-4" aria-hidden="true" />
                    {toFaNumber(group.memberCount)} عضو
                  </span>
                  <span className="inline-flex items-center gap-1.5">
                    <BookOpen className="size-4" aria-hidden="true" />
                    {toFaNumber(group.projectCount)} پروژه
                  </span>
                  {group.ratingAvg != null && group.ratingCount > 0 && (
                    <span className="inline-flex items-center gap-1 text-ink">
                      <Star className="size-4 fill-amber-500 text-amber-500" aria-hidden="true" />
                      <span>{formatRatingFa(group.ratingAvg)}</span>
                      <span className="text-ink-soft">({toFaNumber(group.ratingCount)} رأی)</span>
                    </span>
                  )}
                  {group.owner && (
                    <span className="inline-flex items-center gap-2">
                      <UserAvatar
                        avatarKey={group.owner.avatarKey}
                        name={group.owner.displayName}
                        size="xs"
                      />
                      {group.owner.handle ? (
                        <Link
                          to="/u/$handle"
                          params={{handle: group.owner.handle}}
                          className="font-bold text-ink transition hover:text-accent"
                        >
                          <BidiText>{group.owner.displayName}</BidiText>
                        </Link>
                      ) : (
                        <span className="font-bold text-ink">
                          <BidiText>{group.owner.displayName}</BidiText>
                        </span>
                      )}
                    </span>
                  )}
                </div>
              </div>

              {/* Join / Request action */}
              <div className="flex shrink-0 flex-wrap items-center gap-2">
                {group.myStatus === 'requested' ? (
                  <>
                    <Button type="button" variant="outline" size="md" isDisabled>
                      درخواست ارسال شد
                    </Button>
                    {group.myRequestId && (
                      <Button
                        type="button"
                        variant="ghost"
                        size="md"
                        isPending={cancelRequest.isPending}
                        onPress={() => {
                          setActionError(null);
                          if (group.myRequestId) {
                            cancelRequest.mutate({requestId: group.myRequestId});
                          }
                        }}
                        className="text-danger hover:bg-danger-soft hover:text-danger"
                      >
                        <X className="size-4" aria-hidden="true" />
                        لغو
                      </Button>
                    )}
                  </>
                ) : isPrivate ? (
                  <Button
                    type="button"
                    variant="primary"
                    size="md"
                    onPress={() => {
                      setActionError(null);
                      setIsRequestOpen(true);
                    }}
                  >
                    درخواست عضویت
                  </Button>
                ) : (
                  <Button
                    type="button"
                    variant="accent"
                    size="md"
                    isPending={joinGroup.isPending}
                    onPress={() => {
                      setActionError(null);
                      joinGroup.mutate({teamId: group.id});
                    }}
                  >
                    پیوستن به گروه
                  </Button>
                )}
              </div>
            </div>

            {actionError && (
              <p role="alert" className="rounded-xl bg-danger-soft px-4 py-3 text-sm font-medium text-danger">
                {actionError}
              </p>
            )}
          </Card>

          {isPrivate ? (
            <Card className="flex flex-col items-center gap-3 px-6 py-12 text-center">
              <span className="grid size-12 place-items-center rounded-2xl bg-paper text-ink-soft">
                <Lock className="size-6" aria-hidden="true" />
              </span>
              <h2 className="text-base font-black text-ink">این گروه خصوصی است</h2>
              <p className="max-w-md text-sm leading-relaxed text-ink-soft">
                توضیحات کامل، پروژه‌های گروه و دیدگاه‌های اعضا پس از تأیید عضویت نمایش داده می‌شود.
              </p>
            </Card>
          ) : (
            <div className="grid items-start gap-6 lg:grid-cols-12">
              {/* Public project previews */}
              <Card className="overflow-hidden lg:col-span-7">
                <div className="flex items-center justify-between gap-3 border-b border-line px-6 py-4">
                  <h2 className="text-base font-black text-ink">پروژه‌های گروه</h2>
                  <span className="text-xs font-semibold text-ink-soft">
                    {toFaNumber(group.projects?.length ?? group.projectCount)} پروژه
                  </span>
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

                {!group.projects || group.projects.length === 0 ? (
                  <div className="flex flex-col items-center gap-2 px-6 py-10 text-center">
                    <BookOpen className="size-5 text-ink-soft" aria-hidden="true" />
                    <p className="text-sm text-ink-soft">
                      هنوز پروژه‌ای در این گروه به اشتراک گذاشته نشده است.
                    </p>
                  </div>
                ) : (
                  <ul className="divide-y divide-line">
                    {group.projects.map((project) => {
                      const isCloning = cloningProjectId === project.id && cloneProject.isPending;
                      return (
                        <li
                          key={project.id}
                          className="flex flex-col gap-3 px-6 py-4 sm:flex-row sm:items-center sm:justify-between"
                        >
                          <div className="min-w-0">
                            <p className="truncate text-base font-bold text-ink">
                              <BidiText>{project.title}</BidiText>
                            </p>
                            <p className="mt-0.5 text-xs text-ink-soft">
                              {toFaNumber(project.totalSteps)} قدم
                            </p>
                          </div>

                          <Button
                            type="button"
                            variant="outline"
                            size="sm"
                            isPending={isCloning}
                            onPress={() => {
                              setCloneError(null);
                              setCloningProjectId(project.id);
                              cloneProject.mutate({teamId: group.id, teamProjectId: project.id});
                            }}
                            className="shrink-0 text-xs"
                          >
                            <CopyPlus className="size-3.5" aria-hidden="true" />
                            ساخت کپی برای خودم
                          </Button>
                        </li>
                      );
                    })}
                  </ul>
                )}
              </Card>

              {/* Ratings list */}
              <Card className="overflow-hidden lg:col-span-5">
                <div className="flex items-center justify-between gap-3 border-b border-line px-6 py-4">
                  <h2 className="text-base font-black text-ink">امتیازها و دیدگاه‌ها</h2>
                  {group.ratingAvg != null && group.ratingCount > 0 && (
                    <span className="inline-flex items-center gap-1 text-xs font-bold text-ink">
                      <Star className="size-3.5 fill-amber-500 text-amber-500" aria-hidden="true" />
                      {formatRatingFa(group.ratingAvg)} ({toFaNumber(group.ratingCount)})
                    </span>
                  )}
                </div>

                <div className="p-6">
                  {ratingsQuery.error ? (
                    <p className="text-sm text-ink-soft">دریافت دیدگاه‌ها انجام نشد.</p>
                  ) : (
                    <GroupReviewsList reviews={reviews} isLoading={ratingsQuery.isPending} />
                  )}
                </div>
              </Card>
            </div>
          )}
        </section>
      )}

      <RequestJoinDialog
        group={isRequestOpen && group ? {id: group.id, name: group.name} : null}
        onClose={() => setIsRequestOpen(false)}
      />
    </>
  );
}
