import {useQuery, useQueryClient} from '@tanstack/react-query';
import {createFileRoute, Link, useNavigate} from '@tanstack/react-router';
import {AlertCircle, ArrowLeft, CheckCircle2, LogIn, UserPlus, Users} from 'lucide-react';

import {getListTeamsQueryKey, useAcceptInvite, useGetInvite} from '@API/Proxy/endpoints/teams/teams';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Logo} from '@components/ui/Logo';
import {meQueryOptions} from '@libs/Authentication';
import {ApiError} from '@libs/Http';
import {formatJalaliDateFa} from '@utils/date';

import {TEAM_ROLE_META} from '../../constants';
import {getInviteErrorMessage} from '../../utils';

export const Route = createFileRoute('/invites/$token')({
  component: InviteLandingPage
});

function InviteLandingPage() {
  const {token} = Route.useParams();
  const queryClient = useQueryClient();
  const navigate = useNavigate();

  const meQuery = useQuery({
    ...meQueryOptions(),
    retry: false
  });
  const currentUser = meQuery.data?.status === 200 ? meQuery.data.data : null;
  const isAuthResolved = !meQuery.isPending;

  const inviteQuery = useGetInvite(token, {
    query: {
      retry: false
    }
  });

  const acceptInvite = useAcceptInvite({
    mutation: {
      onSuccess: async (res) => {
        await queryClient.invalidateQueries({queryKey: getListTeamsQueryKey()});
        if (res.status === 200) {
          await navigate({to: '/teams/$teamId', params: {teamId: res.data.id}});
        }
      }
    }
  });

  const invite = inviteQuery.data?.status === 200 ? inviteQuery.data.data : undefined;
  const redirectTarget = `/invites/${token}`;
  const isInviteAuthRequired = inviteQuery.error instanceof ApiError && inviteQuery.error.status === 401;
  const acceptErrorCode = acceptInvite.error instanceof ApiError ? acceptInvite.error.code : undefined;

  return (
    <div className="flex min-h-dvh flex-col items-center justify-center bg-paper px-4 py-12">
      <div className="mb-8">
        <Link
          to="/"
          className="inline-flex rounded-xl p-1 transition outline-none hover:opacity-85 focus-visible:ring-4 focus-visible:ring-accent/30"
        >
          <Logo variant="full" size="lg" />
        </Link>
      </div>

      <Card className="w-full max-w-md p-8">
        {inviteQuery.isPending || !isAuthResolved ? (
          <div className="flex flex-col items-center gap-4 py-6">
            <div className="size-12 animate-pulse rounded-2xl bg-line/60" />
            <div className="h-5 w-48 animate-pulse rounded-full bg-line/60" />
            <div className="h-4 w-64 animate-pulse rounded-full bg-line/40" />
          </div>
        ) : isInviteAuthRequired && !currentUser ? (
          <div className="flex flex-col items-center gap-5 text-center">
            <span className="grid size-14 place-items-center rounded-2xl bg-accent-soft text-accent">
              <Users className="size-7" aria-hidden="true" />
            </span>
            <div className="flex flex-col gap-1.5">
              <h1 className="text-xl font-black text-ink">دعوت به گروه</h1>
              <p className="text-sm leading-relaxed text-ink-soft">
                برای دیدن جزئیات دعوت و پیوستن به گروه، ابتدا وارد حساب خود شوید یا ثبت‌نام کنید.
              </p>
            </div>
            <div className="flex w-full flex-col gap-2.5 pt-2">
              <Link
                to="/login"
                search={{redirect: redirectTarget}}
                className="inline-flex h-12 w-full items-center justify-center gap-2 rounded-full bg-ink px-6 text-base font-bold text-paper transition outline-none hover:bg-ink/90 focus-visible:ring-4 focus-visible:ring-accent/30"
              >
                <LogIn className="size-4" aria-hidden="true" />
                ورود به حساب
              </Link>
              <Link
                to="/register"
                search={{redirect: redirectTarget}}
                className="inline-flex h-12 w-full items-center justify-center gap-2 rounded-full border-2 border-ink px-6 text-base font-bold text-ink transition outline-none hover:bg-ink/5 focus-visible:ring-4 focus-visible:ring-accent/30"
              >
                <UserPlus className="size-4" aria-hidden="true" />
                ساخت حساب تازه
              </Link>
            </div>
          </div>
        ) : inviteQuery.error || !invite ? (
          <div className="flex flex-col items-center gap-4 text-center">
            <span className="grid size-14 place-items-center rounded-2xl bg-danger-soft text-danger">
              <AlertCircle className="size-7" aria-hidden="true" />
            </span>
            <h1 className="text-xl font-black text-ink">دعوت‌نامه معتبر نیست</h1>
            <p className="text-sm leading-relaxed text-ink-soft">
              {getInviteErrorMessage(inviteQuery.error)}
            </p>
            <Link
              to={currentUser ? '/groups' : '/login'}
              className="mt-2 inline-flex h-11 items-center justify-center gap-2 rounded-full bg-ink px-6 text-sm font-bold text-paper transition outline-none hover:bg-ink/90 focus-visible:ring-4 focus-visible:ring-accent/30"
            >
              {currentUser ? 'رفتن به گروه‌ها' : 'ورود به هنی‌چی'}
              <ArrowLeft className="size-4" aria-hidden="true" />
            </Link>
          </div>
        ) : (
          <div className="flex flex-col items-center gap-5 text-center">
            <span className="grid size-14 place-items-center rounded-2xl bg-accent-soft text-accent">
              <Users className="size-7" aria-hidden="true" />
            </span>

            <div className="flex flex-col items-center gap-2">
              <Badge variant={TEAM_ROLE_META[invite.role].tone}>
                نقش: {TEAM_ROLE_META[invite.role].label}
              </Badge>
              <h1 className="text-xl leading-snug font-black text-ink">
                <BidiText>{invite.inviterName}</BidiText> تو را به گروه{' '}
                <span className="text-accent">
                  <BidiText>{invite.teamName}</BidiText>
                </span>{' '}
                دعوت کرده است
              </h1>
              <p className="text-xs text-ink-soft">
                اعتبار این دعوت تا {formatJalaliDateFa(invite.expiresAt)}
              </p>
            </div>

            {invite.alreadyMember || acceptErrorCode === 'already_member' ? (
              <div className="flex w-full flex-col items-center gap-3 rounded-2xl border border-line bg-paper p-4">
                <span className="inline-flex items-center gap-1.5 text-sm font-bold text-success">
                  <CheckCircle2 className="size-4" aria-hidden="true" />
                  شما هم‌اکنون عضو این گروه هستید
                </span>
                <Link
                  to="/groups"
                  className="inline-flex h-10 items-center justify-center gap-2 rounded-full bg-ink px-5 text-sm font-bold text-paper transition outline-none hover:bg-ink/90 focus-visible:ring-4 focus-visible:ring-accent/30"
                >
                  مشاهده‌ی گروه‌ها
                  <ArrowLeft className="size-4" aria-hidden="true" />
                </Link>
              </div>
            ) : currentUser ? (
              <div className="flex w-full flex-col gap-3 pt-1">
                {acceptInvite.error && (
                  <p
                    role="alert"
                    className="rounded-xl bg-danger-soft px-3.5 py-2.5 text-sm font-medium text-danger"
                  >
                    {getInviteErrorMessage(acceptInvite.error)}
                  </p>
                )}

                <Button
                  type="button"
                  size="lg"
                  block
                  isPending={acceptInvite.isPending}
                  onPress={() => acceptInvite.mutate({token})}
                >
                  پذیرفتن دعوت و پیوستن به گروه
                </Button>

                <Link to="/groups" className="text-xs font-semibold text-ink-soft transition hover:text-ink">
                  بازگشت به گروه‌ها
                </Link>
              </div>
            ) : (
              <div className="flex w-full flex-col gap-2.5 pt-1">
                <p className="mb-1 text-xs text-ink-soft">
                  برای پیوستن به این گروه، وارد حسابتان شوید یا حساب تازه بسازید.
                </p>
                <Link
                  to="/login"
                  search={{redirect: redirectTarget}}
                  className="inline-flex h-12 w-full items-center justify-center gap-2 rounded-full bg-ink px-6 text-base font-bold text-paper transition outline-none hover:bg-ink/90 focus-visible:ring-4 focus-visible:ring-accent/30"
                >
                  <LogIn className="size-4" aria-hidden="true" />
                  ورود و پذیرش دعوت
                </Link>
                <Link
                  to="/register"
                  search={{redirect: redirectTarget}}
                  className="inline-flex h-12 w-full items-center justify-center gap-2 rounded-full border-2 border-ink px-6 text-base font-bold text-ink transition outline-none hover:bg-ink/5 focus-visible:ring-4 focus-visible:ring-accent/30"
                >
                  <UserPlus className="size-4" aria-hidden="true" />
                  ساخت حساب و پذیرش دعوت
                </Link>
              </div>
            )}
          </div>
        )}
      </Card>
    </div>
  );
}
