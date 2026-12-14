import {useQueryClient} from '@tanstack/react-query';
import {Link, useNavigate} from '@tanstack/react-router';
import {ArrowLeft, BookOpen, Copy, Globe, Lock, Star, Users} from 'lucide-react';
import {useState} from 'react';

import {getGetGroupQueryKey, useCloneGroupProject, useJoinGroup} from '@API/Proxy/endpoints/groups/groups';
import {getListProjectsQueryKey} from '@API/Proxy/endpoints/projects/projects';
import {getListTeamsQueryKey} from '@API/Proxy/endpoints/teams/teams';
import type {GroupCard, SimilarGroup} from '@API/Proxy/types';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {toFaNumber} from '@utils/number';

import {GROUP_CATEGORY_LABELS} from '../constants';
import {formatRatingFa, getGroupErrorMessage} from '../utils';

export type SimilarGroupCardProps = {
  similar: SimilarGroup;
  onRequestJoin: (group: GroupCard) => void;
  isDisabled?: boolean;
};

export const SimilarGroupCard = ({similar, onRequestJoin, isDisabled = false}: SimilarGroupCardProps) => {
  const {group, matchedProject} = similar;
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const [actionError, setActionError] = useState<string | null>(null);

  const joinGroup = useJoinGroup({
    mutation: {
      onSuccess: async () => {
        setActionError(null);
        await Promise.all([
          queryClient.invalidateQueries({queryKey: ['/api/groups/explore']}),
          queryClient.invalidateQueries({queryKey: ['/api/groups/similar']}),
          queryClient.invalidateQueries({queryKey: getGetGroupQueryKey(group.id)}),
          queryClient.invalidateQueries({queryKey: getListTeamsQueryKey()})
        ]);
        await navigate({to: '/teams/$teamId', params: {teamId: group.id}});
      },
      onError: (err) => {
        setActionError(getGroupErrorMessage(err, 'پیوستن به گروه انجام نشد.'));
      }
    }
  });

  const cloneProject = useCloneGroupProject({
    mutation: {
      onSuccess: async (res) => {
        setActionError(null);
        await queryClient.invalidateQueries({queryKey: getListProjectsQueryKey()});
        if (res.status === 201) {
          await navigate({to: '/projects/$projectId', params: {projectId: res.data.projectId}});
        }
      },
      onError: (err) => {
        setActionError(getGroupErrorMessage(err, 'ساخت کپی از پروژه انجام نشد.'));
      }
    }
  });

  const isPrivate = group.access === 'private';
  const detailTo = group.myStatus === 'joined' ? '/teams/$teamId' : '/groups/$teamId';
  const isBusy = isDisabled || joinGroup.isPending || cloneProject.isPending;

  return (
    <div className="flex flex-col gap-2.5 rounded-2xl border border-line bg-surface p-3.5 transition hover:border-ink/25">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex min-w-0 flex-1 flex-col gap-1.5">
          <div className="flex flex-wrap items-center gap-1.5">
            <Link
              to={detailTo}
              params={{teamId: group.id}}
              className="group/title min-w-0 rounded-md outline-none focus-visible:ring-4 focus-visible:ring-accent/30"
            >
              <span className="line-clamp-1 text-sm font-black text-ink transition group-hover/title:text-accent">
                <BidiText>{group.name}</BidiText>
              </span>
            </Link>

            <Badge variant="accent" className="px-2 py-0.5 text-[11px]">
              {GROUP_CATEGORY_LABELS[group.category]}
            </Badge>

            {isPrivate ? (
              <Badge variant="neutral" className="px-2 py-0.5 text-[11px]">
                <Lock className="size-3" aria-hidden="true" />
                خصوصی
              </Badge>
            ) : (
              <Badge variant="neutral" className="px-2 py-0.5 text-[11px]">
                <Globe className="size-3" aria-hidden="true" />
                عمومی
              </Badge>
            )}
          </div>

          <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-ink-soft">
            <span className="inline-flex items-center gap-1 font-semibold">
              <Users className="size-3.5" aria-hidden="true" />
              {toFaNumber(group.memberCount)} عضو
            </span>

            {group.ratingAvg != null && group.ratingCount > 0 && (
              <span
                className="inline-flex items-center gap-1 font-bold text-ink"
                title={`میانگین امتیاز از ${toFaNumber(group.ratingCount)} رأی`}
              >
                <Star className="size-3.5 fill-amber-500 text-amber-500" aria-hidden="true" />
                <span>{formatRatingFa(group.ratingAvg)}</span>
                <span className="font-medium text-ink-soft">({toFaNumber(group.ratingCount)})</span>
              </span>
            )}

            {matchedProject && (
              <span className="inline-flex min-w-0 items-center gap-1">
                <BookOpen className="size-3.5 shrink-0 text-accent" aria-hidden="true" />
                <span className="truncate font-medium text-ink">
                  <BidiText>{matchedProject.title}</BidiText>
                </span>
              </span>
            )}
          </div>
        </div>

        <div className="flex shrink-0 flex-wrap items-center gap-1.5">
          {group.myStatus === 'joined' ? (
            <Link
              to="/teams/$teamId"
              params={{teamId: group.id}}
              className="inline-flex h-8 items-center gap-1.5 rounded-full bg-ink px-3.5 text-xs font-bold text-paper transition outline-none hover:bg-ink/90 focus-visible:ring-4 focus-visible:ring-accent/30"
            >
              ورود به گروه
              <ArrowLeft className="size-3.5" aria-hidden="true" />
            </Link>
          ) : group.myStatus === 'requested' ? (
            <Button type="button" size="sm" variant="outline" isDisabled className="h-8 px-3 text-xs">
              درخواست ارسال شد
            </Button>
          ) : isPrivate ? (
            <Button
              type="button"
              size="sm"
              variant="outline"
              isDisabled={isBusy}
              onPress={() => {
                setActionError(null);
                onRequestJoin(group);
              }}
              className="h-8 px-3 text-xs"
            >
              درخواست عضویت
            </Button>
          ) : (
            <>
              <Button
                type="button"
                size="sm"
                variant="accent"
                isDisabled={isBusy}
                isPending={joinGroup.isPending}
                onPress={() => {
                  setActionError(null);
                  joinGroup.mutate({teamId: group.id});
                }}
                className="h-8 px-3.5 text-xs"
              >
                پیوستن
              </Button>
              {matchedProject && (
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  isDisabled={isBusy}
                  isPending={cloneProject.isPending}
                  onPress={() => {
                    setActionError(null);
                    cloneProject.mutate({teamId: group.id, teamProjectId: matchedProject.id});
                  }}
                  className="h-8 px-3 text-xs"
                >
                  <Copy className="size-3.5" aria-hidden="true" />
                  ساخت کپی برای خودم
                </Button>
              )}
            </>
          )}
        </div>
      </div>

      {actionError && (
        <p role="alert" className="rounded-xl bg-danger-soft px-3 py-1.5 text-xs font-medium text-danger">
          {actionError}
        </p>
      )}
    </div>
  );
};
