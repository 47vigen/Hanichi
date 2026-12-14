import {useQueryClient} from '@tanstack/react-query';
import {Link, useNavigate} from '@tanstack/react-router';
import {ArrowLeft, BookOpen, Globe, Lock, Star, Users, X} from 'lucide-react';
import {useState} from 'react';

import {
  getGetGroupQueryKey,
  getListMyJoinRequestsQueryKey,
  useCancelMyJoinRequest,
  useJoinGroup
} from '@API/Proxy/endpoints/groups/groups';
import {getListTeamsQueryKey} from '@API/Proxy/endpoints/teams/teams';
import type {GroupCard} from '@API/Proxy/types';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {UserAvatar} from '@components/ui/UserAvatar';
import {stagger} from '@utils/motion';
import {toFaNumber} from '@utils/number';

import {GROUP_CATEGORY_LABELS} from '../constants';
import {formatRatingFa, getGroupErrorMessage} from '../utils';

export type GroupExploreCardProps = {
  group: GroupCard;
  onRequestJoin: (group: GroupCard) => void;
  index?: number;
};

export const GroupExploreCard = ({group, onRequestJoin, index = 0}: GroupExploreCardProps) => {
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const [actionError, setActionError] = useState<string | null>(null);

  const joinGroup = useJoinGroup({
    mutation: {
      onSuccess: async () => {
        setActionError(null);
        await Promise.all([
          queryClient.invalidateQueries({queryKey: ['/api/groups/explore']}),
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

  const cancelRequest = useCancelMyJoinRequest({
    mutation: {
      onSuccess: async () => {
        setActionError(null);
        await Promise.all([
          queryClient.invalidateQueries({queryKey: ['/api/groups/explore']}),
          queryClient.invalidateQueries({queryKey: getGetGroupQueryKey(group.id)}),
          queryClient.invalidateQueries({queryKey: getListMyJoinRequestsQueryKey()})
        ]);
      },
      onError: (err) => {
        setActionError(getGroupErrorMessage(err, 'لغو درخواست انجام نشد.'));
      }
    }
  });

  const detailTo = group.myStatus === 'joined' ? '/teams/$teamId' : '/groups/$teamId';
  const isPrivate = group.access === 'private';

  return (
    <Card
      style={stagger(index)}
      className="motion-stagger flex h-full flex-col justify-between gap-4 p-5 transition-[border-color,box-shadow] hover:border-ink/25 hover:shadow-md"
    >
      <div className="flex flex-col gap-3">
        {/* Top row: badges */}
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex flex-wrap items-center gap-1.5">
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
          </div>

          {group.ratingAvg != null && group.ratingCount > 0 && (
            <span
              className="inline-flex items-center gap-1 text-xs font-bold text-ink"
              title={`میانگین امتیاز از ${toFaNumber(group.ratingCount)} رأی`}
            >
              <Star className="size-3.5 fill-amber-500 text-amber-500" aria-hidden="true" />
              <span>{formatRatingFa(group.ratingAvg)}</span>
              <span className="font-medium text-ink-soft">({toFaNumber(group.ratingCount)})</span>
            </span>
          )}
        </div>

        {/* Title */}
        <Link
          to={detailTo}
          params={{teamId: group.id}}
          className="group/title rounded-lg outline-none focus-visible:ring-4 focus-visible:ring-accent/30"
        >
          <h3 className="line-clamp-1 text-lg font-black text-ink transition group-hover/title:text-accent">
            <BidiText>{group.name}</BidiText>
          </h3>
        </Link>

        {/* Description */}
        {group.description && (
          <p className="line-clamp-2 text-sm leading-relaxed text-ink-soft">
            <BidiText>{group.description}</BidiText>
          </p>
        )}

        {/* Owner */}
        {group.owner && (
          <div className="flex items-center gap-2 pt-0.5">
            <UserAvatar avatarKey={group.owner.avatarKey} name={group.owner.displayName} size="xs" />
            {group.owner.handle ? (
              <Link
                to="/u/$handle"
                params={{handle: group.owner.handle}}
                className="truncate text-xs font-semibold text-ink-soft transition hover:text-accent"
              >
                <BidiText>{group.owner.displayName}</BidiText>
              </Link>
            ) : (
              <span className="truncate text-xs font-semibold text-ink-soft">
                <BidiText>{group.owner.displayName}</BidiText>
              </span>
            )}
          </div>
        )}
      </div>

      {/* Footer: stats + action */}
      <div className="flex flex-col gap-2.5 border-t border-line/70 pt-3.5">
        {actionError && (
          <p role="alert" className="rounded-xl bg-danger-soft px-3 py-2 text-xs font-medium text-danger">
            {actionError}
          </p>
        )}

        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex items-center gap-3 text-xs font-semibold text-ink-soft">
            <span className="inline-flex items-center gap-1">
              <Users className="size-3.5" aria-hidden="true" />
              {toFaNumber(group.memberCount)} عضو
            </span>
            <span className="inline-flex items-center gap-1">
              <BookOpen className="size-3.5" aria-hidden="true" />
              {toFaNumber(group.projectCount)} پروژه
            </span>
          </div>

          <div className="flex items-center gap-1.5">
            {group.myStatus === 'joined' ? (
              <Link
                to="/teams/$teamId"
                params={{teamId: group.id}}
                className="inline-flex h-9 items-center gap-1.5 rounded-full bg-ink px-4 text-xs font-bold text-paper transition outline-none hover:bg-ink/90 focus-visible:ring-4 focus-visible:ring-accent/30"
              >
                ورود
                <ArrowLeft className="size-3.5" aria-hidden="true" />
              </Link>
            ) : group.myStatus === 'requested' ? (
              <>
                <Button type="button" size="sm" variant="outline" isDisabled className="h-8 px-3 text-xs">
                  درخواست ارسال شد
                </Button>
                {group.myRequestId && (
                  <Button
                    type="button"
                    size="sm"
                    variant="ghost"
                    isPending={cancelRequest.isPending}
                    onPress={() => {
                      setActionError(null);
                      if (group.myRequestId) {
                        cancelRequest.mutate({requestId: group.myRequestId});
                      }
                    }}
                    className="h-8 px-2.5 text-xs text-danger hover:bg-danger-soft hover:text-danger"
                  >
                    <X className="size-3.5" aria-hidden="true" />
                    لغو
                  </Button>
                )}
              </>
            ) : isPrivate ? (
              <Button
                type="button"
                size="sm"
                variant="outline"
                onPress={() => {
                  setActionError(null);
                  onRequestJoin(group);
                }}
                className="h-9 px-3.5 text-xs"
              >
                درخواست عضویت
              </Button>
            ) : (
              <Button
                type="button"
                size="sm"
                variant="accent"
                isPending={joinGroup.isPending}
                onPress={() => {
                  setActionError(null);
                  joinGroup.mutate({teamId: group.id});
                }}
                className="h-9 px-4 text-xs"
              >
                پیوستن
              </Button>
            )}
          </div>
        </div>
      </div>
    </Card>
  );
};
