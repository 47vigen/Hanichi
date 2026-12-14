import {useQueryClient} from '@tanstack/react-query';
import {Link} from '@tanstack/react-router';
import {AlertCircle, Check, Inbox, RefreshCw, X} from 'lucide-react';
import {useMemo, useState} from 'react';

import {
  getListTeamJoinRequestsQueryKey,
  useApproveTeamJoinRequest,
  useListTeamJoinRequests,
  useRejectTeamJoinRequest
} from '@API/Proxy/endpoints/groups/groups';
import {getGetTeamQueryKey, getListTeamsQueryKey} from '@API/Proxy/endpoints/teams/teams';
import type {Team} from '@API/Proxy/types';
import {getGroupErrorMessage} from '@Groups/utils';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {UserAvatar} from '@components/ui/UserAvatar';
import {formatJalaliDateFa} from '@utils/date';
import {toFaNumber} from '@utils/number';

export type TeamJoinRequestsSectionProps = {
  team: Team;
};

export const TeamJoinRequestsSection = ({team}: TeamJoinRequestsSectionProps) => {
  const queryClient = useQueryClient();
  const requestsQuery = useListTeamJoinRequests(team.id);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);

  const requests = useMemo(
    () => (requestsQuery.data?.status === 200 ? requestsQuery.data.data : []),
    [requestsQuery.data]
  );

  const invalidate = async () => {
    await Promise.all([
      queryClient.invalidateQueries({queryKey: getListTeamJoinRequestsQueryKey(team.id)}),
      queryClient.invalidateQueries({queryKey: getGetTeamQueryKey(team.id)}),
      queryClient.invalidateQueries({queryKey: getListTeamsQueryKey()})
    ]);
  };

  const approveRequest = useApproveTeamJoinRequest({
    mutation: {
      onSuccess: async () => {
        setActionError(null);
        setBusyId(null);
        await invalidate();
      },
      onError: (err) => {
        setBusyId(null);
        setActionError(getGroupErrorMessage(err, 'تأیید درخواست انجام نشد.'));
      }
    }
  });

  const rejectRequest = useRejectTeamJoinRequest({
    mutation: {
      onSuccess: async () => {
        setActionError(null);
        setBusyId(null);
        await invalidate();
      },
      onError: (err) => {
        setBusyId(null);
        setActionError(getGroupErrorMessage(err, 'رد درخواست انجام نشد.'));
      }
    }
  });

  return (
    <Card className="overflow-hidden">
      <div className="flex flex-wrap items-center justify-between gap-3 border-b border-line px-6 py-4">
        <div className="flex items-center gap-2.5">
          <h2 className="text-base font-black text-ink">درخواست‌های عضویت</h2>
          <span className="text-xs font-semibold text-ink-soft">
            {toFaNumber(requests.length)} درخواست در انتظار
          </span>
        </div>
      </div>

      {actionError && (
        <div className="border-b border-line px-6 py-3">
          <p role="alert" className="rounded-xl bg-danger-soft px-3.5 py-2.5 text-sm font-medium text-danger">
            {actionError}
          </p>
        </div>
      )}

      {requestsQuery.isPending ? (
        <div className="flex flex-col gap-3 p-6">
          {[1, 2].map((i) => (
            <div key={i} className="h-16 animate-pulse rounded-2xl bg-paper" />
          ))}
        </div>
      ) : requestsQuery.error ? (
        <div className="flex flex-col items-start gap-3 p-6">
          <div className="flex items-center gap-2 text-danger">
            <AlertCircle className="size-4 shrink-0" aria-hidden="true" />
            <p className="text-sm font-bold">دریافت درخواست‌های عضویت انجام نشد</p>
          </div>
          <p className="text-xs text-ink-soft">{requestsQuery.error.message}</p>
          <Button type="button" variant="outline" size="sm" onPress={() => void requestsQuery.refetch()}>
            <RefreshCw className="size-3.5" aria-hidden="true" />
            تلاش دوباره
          </Button>
        </div>
      ) : requests.length === 0 ? (
        <div className="flex flex-col items-center gap-3 px-6 py-10 text-center">
          <span className="grid size-11 place-items-center rounded-2xl bg-paper text-ink-soft">
            <Inbox className="size-5" aria-hidden="true" />
          </span>
          <p className="text-sm font-semibold text-ink">درخواست عضویتی در انتظار بررسی نیست</p>
          <p className="max-w-md text-xs leading-relaxed text-ink-soft">
            وقتی کاربری برای پیوستن به این گروه درخواست بفرستد، اینجا می‌توانید آن را تأیید یا رد کنید.
          </p>
        </div>
      ) : (
        <ul className="divide-y divide-line">
          {requests.map((req) => {
            const isBusy = busyId === req.id && (approveRequest.isPending || rejectRequest.isPending);
            return (
              <li
                key={req.id}
                className="flex flex-col gap-3 px-6 py-4 sm:flex-row sm:items-center sm:justify-between"
              >
                <div className="flex min-w-0 items-start gap-3">
                  <UserAvatar avatarKey={req.user.avatarKey} name={req.user.displayName} size="md" />
                  <div className="min-w-0">
                    {req.user.handle ? (
                      <Link
                        to="/u/$handle"
                        params={{handle: req.user.handle}}
                        className="truncate text-sm font-bold text-ink transition hover:text-accent"
                      >
                        <BidiText>{req.user.displayName}</BidiText>
                      </Link>
                    ) : (
                      <p className="truncate text-sm font-bold text-ink">
                        <BidiText>{req.user.displayName}</BidiText>
                      </p>
                    )}

                    {req.message && (
                      <p className="mt-1 text-sm leading-relaxed text-ink-soft">
                        <BidiText>{req.message}</BidiText>
                      </p>
                    )}

                    <p className="mt-1 text-xs text-ink-soft">
                      ارسال‌شده در {formatJalaliDateFa(req.createdAt)}
                    </p>
                  </div>
                </div>

                <div className="flex shrink-0 flex-wrap items-center gap-2">
                  <Button
                    type="button"
                    size="sm"
                    variant="primary"
                    isDisabled={isBusy}
                    isPending={busyId === req.id && approveRequest.isPending}
                    onPress={() => {
                      setActionError(null);
                      setBusyId(req.id);
                      approveRequest.mutate({teamId: team.id, requestId: req.id});
                    }}
                  >
                    <Check className="size-3.5" aria-hidden="true" />
                    تأیید
                  </Button>

                  <Button
                    type="button"
                    size="sm"
                    variant="ghost"
                    isDisabled={isBusy}
                    isPending={busyId === req.id && rejectRequest.isPending}
                    onPress={() => {
                      setActionError(null);
                      setBusyId(req.id);
                      rejectRequest.mutate({teamId: team.id, requestId: req.id});
                    }}
                    className="text-danger hover:bg-danger-soft hover:text-danger"
                  >
                    <X className="size-3.5" aria-hidden="true" />
                    رد
                  </Button>
                </div>
              </li>
            );
          })}
        </ul>
      )}
    </Card>
  );
};
