import {useQueryClient} from '@tanstack/react-query';
import {Link} from '@tanstack/react-router';
import {AlertCircle, Clock, RefreshCw, X} from 'lucide-react';
import {useMemo, useState} from 'react';

import {
  getListMyJoinRequestsQueryKey,
  useCancelMyJoinRequest,
  useListMyJoinRequests
} from '@API/Proxy/endpoints/groups/groups';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {formatJalaliDateFa} from '@utils/date';

import {JOIN_REQUEST_STATUS_META} from '../constants';
import {getGroupErrorMessage} from '../utils';

export const MyJoinRequestsTab = () => {
  const queryClient = useQueryClient();
  const requestsQuery = useListMyJoinRequests();
  const [cancellingId, setCancellingId] = useState<string | null>(null);
  const [cancelError, setCancelError] = useState<string | null>(null);

  const requests = useMemo(
    () => (requestsQuery.data?.status === 200 ? requestsQuery.data.data : []),
    [requestsQuery.data]
  );

  const cancelRequest = useCancelMyJoinRequest({
    mutation: {
      onSuccess: async () => {
        setCancelError(null);
        setCancellingId(null);
        await Promise.all([
          queryClient.invalidateQueries({queryKey: getListMyJoinRequestsQueryKey()}),
          queryClient.invalidateQueries({queryKey: ['/api/groups/explore']})
        ]);
      },
      onError: (err) => {
        setCancellingId(null);
        setCancelError(getGroupErrorMessage(err, 'لغو درخواست انجام نشد.'));
      }
    }
  });

  if (requestsQuery.isPending) {
    return (
      <div className="flex flex-col gap-3">
        {[1, 2, 3].map((i) => (
          <Card key={i} className="h-24 animate-pulse bg-surface/70" />
        ))}
      </div>
    );
  }

  if (requestsQuery.error) {
    return (
      <Card className="flex flex-col items-start gap-4 p-6">
        <div className="flex items-center gap-2 text-danger">
          <AlertCircle className="size-5 shrink-0" aria-hidden="true" />
          <p className="font-bold">دریافت فهرست درخواست‌ها انجام نشد</p>
        </div>
        <p className="text-sm text-ink-soft">{requestsQuery.error.message}</p>
        <Button type="button" variant="outline" size="sm" onPress={() => void requestsQuery.refetch()}>
          <RefreshCw className="size-3.5" aria-hidden="true" />
          تلاش دوباره
        </Button>
      </Card>
    );
  }

  if (requests.length === 0) {
    return (
      <Card className="flex flex-col items-center gap-4 px-6 py-14 text-center">
        <span className="grid size-14 place-items-center rounded-2xl bg-accent-soft text-accent">
          <Clock className="size-7" aria-hidden="true" />
        </span>
        <div className="flex max-w-md flex-col gap-1.5">
          <h2 className="text-lg font-black text-ink">درخواست عضویتی ثبت نکرده‌اید</h2>
          <p className="text-sm leading-relaxed text-ink-soft">
            وقتی برای پیوستن به یک گروه خصوصی درخواست بفرستید، وضعیت آن اینجا نمایش داده می‌شود.
          </p>
        </div>
      </Card>
    );
  }

  return (
    <div className="flex flex-col gap-4">
      {cancelError && (
        <p role="alert" className="rounded-xl bg-danger-soft px-4 py-3 text-sm font-medium text-danger">
          {cancelError}
        </p>
      )}

      <Card className="overflow-hidden">
        <ul className="divide-y divide-line">
          {requests.map((req) => {
            const statusMeta = JOIN_REQUEST_STATUS_META[req.status];
            const isPending = req.status === 'pending';
            const isCancelling = cancellingId === req.id && cancelRequest.isPending;
            const targetTo = req.status === 'approved' ? '/teams/$teamId' : '/groups/$teamId';

            return (
              <li
                key={req.id}
                className="flex flex-col gap-3 px-5 py-4 sm:flex-row sm:items-center sm:justify-between"
              >
                <div className="flex min-w-0 flex-col gap-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <Link
                      to={targetTo}
                      params={{teamId: req.teamId}}
                      className="truncate text-base font-bold text-ink transition hover:text-accent"
                    >
                      <BidiText>{req.teamName}</BidiText>
                    </Link>
                    <Badge variant={statusMeta.variant}>{statusMeta.label}</Badge>
                  </div>

                  {req.message && (
                    <p className="text-sm text-ink-soft">
                      <BidiText>{req.message}</BidiText>
                    </p>
                  )}

                  <p className="text-xs text-ink-soft">ارسال‌شده در {formatJalaliDateFa(req.createdAt)}</p>
                </div>

                <div className="flex shrink-0 items-center gap-2">
                  {req.status === 'approved' && (
                    <Link
                      to="/teams/$teamId"
                      params={{teamId: req.teamId}}
                      className="inline-flex h-9 items-center justify-center rounded-full bg-ink px-4 text-xs font-bold text-paper transition hover:bg-ink/90"
                    >
                      ورود به گروه
                    </Link>
                  )}

                  {isPending && (
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      isPending={isCancelling}
                      onPress={() => {
                        setCancelError(null);
                        setCancellingId(req.id);
                        cancelRequest.mutate({requestId: req.id});
                      }}
                      className="text-danger hover:bg-danger-soft hover:text-danger"
                    >
                      <X className="size-3.5" aria-hidden="true" />
                      لغو درخواست
                    </Button>
                  )}
                </div>
              </li>
            );
          })}
        </ul>
      </Card>
    </div>
  );
};
