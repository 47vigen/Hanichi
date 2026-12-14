import {useQueryClient} from '@tanstack/react-query';
import {useNavigate} from '@tanstack/react-router';
import {Loader2, LogOut, MessageCircle, Trash2} from 'lucide-react';
import {useState} from 'react';

import {getListConversationsQueryKey, useOpenDirectConversation} from '@API/Proxy/endpoints/chat/chat';
import {
  getGetTeamQueryKey,
  getListTeamsQueryKey,
  useRemoveTeamMember,
  useUpdateTeamMember
} from '@API/Proxy/endpoints/teams/teams';
import type {Team, TeamMember, TeamRole} from '@API/Proxy/types';
import {getChatErrorMessage} from '@Chat/utils';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Select} from '@components/ui/Select';
import {UserAvatar} from '@components/ui/UserAvatar';
import {useCurrentUser} from '@libs/Authentication';
import {formatJalaliDateFa} from '@utils/date';
import {toFaNumber} from '@utils/number';

import {ConfirmActionDialog} from '../../../../components/ConfirmActionDialog';
import {ASSIGNABLE_ROLE_OPTIONS, TEAM_ROLE_META} from '../../../../constants';
import {getTeamMutationErrorMessage, isTeamManagerRole} from '../../../../utils';

export type TeamMembersSectionProps = {
  team: Team;
};

export const TeamMembersSection = ({team}: TeamMembersSectionProps) => {
  const currentUser = useCurrentUser();
  const queryClient = useQueryClient();
  const navigate = useNavigate();

  const isManager = isTeamManagerRole(team.myRole);
  const [updatingUserId, setUpdatingUserId] = useState<string | null>(null);
  const [messagingUserId, setMessagingUserId] = useState<string | null>(null);
  const [roleError, setRoleError] = useState<string | null>(null);
  const [removingMember, setRemovingMember] = useState<TeamMember | null>(null);

  const openDirect = useOpenDirectConversation({
    mutation: {
      onSuccess: async (res) => {
        if (res.status === 200) {
          setRoleError(null);
          await queryClient.invalidateQueries({queryKey: getListConversationsQueryKey()});
          await navigate({
            to: '/chat/$conversationId',
            params: {conversationId: res.data.id}
          });
        }
      },
      onError: (error) => {
        setRoleError(getChatErrorMessage(error, 'شروع گفتگو انجام نشد.'));
      },
      onSettled: () => {
        setMessagingUserId(null);
      }
    }
  });

  const updateMember = useUpdateTeamMember({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 200) {
          queryClient.setQueryData(getGetTeamQueryKey(team.id), {
            status: 200 as const,
            data: res.data,
            headers: res.headers
          });
        }
        setRoleError(null);
      },
      onError: (error) => {
        setRoleError(getTeamMutationErrorMessage(error, 'تغییر نقش انجام نشد.'));
      },
      onSettled: () => {
        setUpdatingUserId(null);
      }
    }
  });

  const removeMember = useRemoveTeamMember({
    mutation: {
      onSuccess: async (_res, variables) => {
        const isSelf = variables.userId === currentUser.id;
        setRemovingMember(null);
        await queryClient.invalidateQueries({queryKey: getListTeamsQueryKey()});
        if (isSelf) {
          await navigate({to: '/groups'});
        } else {
          await queryClient.invalidateQueries({queryKey: getGetTeamQueryKey(team.id)});
        }
      }
    }
  });

  const handleRoleChange = (member: TeamMember, nextRole: string) => {
    if (nextRole === member.role) return;
    setRoleError(null);
    setUpdatingUserId(member.userId);
    updateMember.mutate({
      teamId: team.id,
      userId: member.userId,
      data: {role: nextRole as TeamRole}
    });
  };

  const isRemovingSelf = removingMember?.userId === currentUser.id;

  return (
    <div className="flex flex-col gap-4">
      {roleError && (
        <p role="alert" className="rounded-xl bg-danger-soft px-4 py-3 text-sm font-medium text-danger">
          {roleError}
        </p>
      )}

      <Card className="overflow-hidden">
        <div className="flex items-center justify-between border-b border-line px-6 py-4">
          <h2 className="text-base font-black text-ink">اعضای گروه</h2>
          <span className="text-xs font-semibold text-ink-soft">{toFaNumber(team.members.length)} عضو</span>
        </div>

        <ul className="divide-y divide-line">
          {team.members.map((member) => {
            const isSelf = member.userId === currentUser.id;
            const roleMeta = TEAM_ROLE_META[member.role];
            const canEditRole = isManager && member.role !== 'owner' && !isSelf;
            const canRemove =
              (isManager && member.role !== 'owner' && !isSelf) || (isSelf && member.role !== 'owner');

            return (
              <li
                key={member.userId}
                className="flex flex-col gap-3 px-6 py-4 sm:flex-row sm:items-center sm:justify-between"
              >
                <div className="flex min-w-0 items-center gap-3.5">
                  <UserAvatar avatarKey={member.avatarKey} name={member.name} size="md" />
                  <div className="min-w-0">
                    <div className="flex flex-wrap items-center gap-2">
                      <p className="truncate text-sm font-bold text-ink">
                        <BidiText>{member.name}</BidiText>
                      </p>
                      {isSelf && <Badge variant="neutral">شما</Badge>}
                      {!canEditRole && <Badge variant={roleMeta.tone}>{roleMeta.label}</Badge>}
                    </div>
                    <div className="mt-0.5 flex flex-wrap items-center gap-x-3 gap-y-0.5 text-xs text-ink-soft">
                      {member.email && (
                        <span dir="ltr" className="truncate">
                          {member.email}
                        </span>
                      )}
                      <span>عضویت: {formatJalaliDateFa(member.joinedAt)}</span>
                    </div>
                  </div>
                </div>

                <div className="flex shrink-0 items-center gap-2 sm:justify-end">
                  {!isSelf && (
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      isDisabled={Boolean(messagingUserId)}
                      onPress={() => {
                        setRoleError(null);
                        setMessagingUserId(member.userId);
                        openDirect.mutate({data: {userId: member.userId}});
                      }}
                      className="h-9 border-line px-3 text-xs"
                    >
                      {messagingUserId === member.userId ? (
                        <Loader2 className="size-3.5 animate-spin" aria-hidden="true" />
                      ) : (
                        <MessageCircle className="size-3.5" aria-hidden="true" />
                      )}
                      پیام
                    </Button>
                  )}

                  {canEditRole && (
                    <div className="w-36">
                      <Select
                        label=""
                        options={ASSIGNABLE_ROLE_OPTIONS}
                        value={member.role}
                        isDisabled={updatingUserId === member.userId}
                        onChange={(val) => handleRoleChange(member, val)}
                        className="gap-0 [&_button]:h-9 [&_button]:rounded-full [&_button]:px-3 [&_button]:text-xs [&_label]:sr-only"
                      />
                    </div>
                  )}

                  {canRemove && (
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      onPress={() => {
                        removeMember.reset();
                        setRemovingMember(member);
                      }}
                      className="text-danger hover:bg-danger-soft hover:text-danger"
                    >
                      {isSelf ? (
                        <>
                          <LogOut className="size-3.5" aria-hidden="true" />
                          خروج از گروه
                        </>
                      ) : (
                        <>
                          <Trash2 className="size-3.5" aria-hidden="true" />
                          حذف
                        </>
                      )}
                    </Button>
                  )}
                </div>
              </li>
            );
          })}
        </ul>
      </Card>

      <ConfirmActionDialog
        isOpen={Boolean(removingMember)}
        onOpenChange={(open) => {
          if (!open) setRemovingMember(null);
        }}
        title={isRemovingSelf ? 'خروج از گروه' : 'حذف عضو از گروه'}
        description={
          isRemovingSelf ? (
            'مطمئنید می‌خواهید از این گروه خارج شوید؟ نسخه‌ی شخصی پروژه‌های شما همچنان باقی می‌ماند.'
          ) : (
            <>
              آیا از حذف <strong className="text-ink">{removingMember?.name}</strong> از گروه مطمئن هستید؟
              نسخه‌ی شخصی پروژه‌های او حفظ می‌شود.
            </>
          )
        }
        confirmLabel={isRemovingSelf ? 'خروج از گروه' : 'حذف عضو'}
        isPending={removeMember.isPending}
        errorMessage={
          removeMember.error
            ? getTeamMutationErrorMessage(
                removeMember.error,
                isRemovingSelf ? 'خروج از گروه انجام نشد.' : 'حذف عضو انجام نشد.'
              )
            : null
        }
        onConfirm={() => {
          if (!removingMember) return;
          removeMember.mutate({teamId: team.id, userId: removingMember.userId});
        }}
      />
    </div>
  );
};
