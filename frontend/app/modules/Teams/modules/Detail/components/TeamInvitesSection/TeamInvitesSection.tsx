import {useQueryClient} from '@tanstack/react-query';
import {Check, Copy, Link2, Plus, Trash2} from 'lucide-react';
import {type FormEvent, useState} from 'react';

import {getGetTeamQueryKey, useCreateTeamInvite, useRevokeTeamInvite} from '@API/Proxy/endpoints/teams/teams';
import type {Team, TeamInvite, TeamRole} from '@API/Proxy/types';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Dialog} from '@components/ui/Dialog';
import {Select} from '@components/ui/Select';
import {TextField} from '@components/ui/TextField';
import {formatJalaliDateFa} from '@utils/date';
import {toFaNumber} from '@utils/number';

import {ASSIGNABLE_ROLE_OPTIONS, INVITE_EXPIRY_OPTIONS, TEAM_ROLE_META} from '../../../../constants';
import {getTeamMutationErrorMessage} from '../../../../utils';

export type TeamInvitesSectionProps = {
  team: Team;
};

export const TeamInvitesSection = ({team}: TeamInvitesSectionProps) => {
  const queryClient = useQueryClient();
  const [isDialogOpen, setIsDialogOpen] = useState(false);
  const [role, setRole] = useState<TeamRole>('member');
  const [label, setLabel] = useState('');
  const [expiresInDays, setExpiresInDays] = useState('7');
  const [createdInvite, setCreatedInvite] = useState<TeamInvite | null>(null);
  const [copied, setCopied] = useState(false);
  const [revokingId, setRevokingId] = useState<string | null>(null);
  const [revokeError, setRevokeError] = useState<string | null>(null);
  const [now] = useState(() => Date.now());

  const invites = team.invites ?? [];

  const createInvite = useCreateTeamInvite({
    mutation: {
      onSuccess: async (res) => {
        if (res.status === 201) {
          setCreatedInvite(res.data);
          setCopied(false);
        }
        await queryClient.invalidateQueries({queryKey: getGetTeamQueryKey(team.id)});
      }
    }
  });

  const revokeInvite = useRevokeTeamInvite({
    mutation: {
      onSuccess: async () => {
        setRevokeError(null);
        await queryClient.invalidateQueries({queryKey: getGetTeamQueryKey(team.id)});
      },
      onError: (error) => {
        setRevokeError(getTeamMutationErrorMessage(error, 'لغو لینک دعوت انجام نشد.'));
      },
      onSettled: () => {
        setRevokingId(null);
      }
    }
  });

  const handleOpenCreate = () => {
    setRole('member');
    setLabel('');
    setExpiresInDays('7');
    setCreatedInvite(null);
    setCopied(false);
    createInvite.reset();
    setIsDialogOpen(true);
  };

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const trimmedLabel = label.trim();
    const days = Number(expiresInDays);
    createInvite.mutate({
      teamId: team.id,
      data: {
        role,
        label: trimmedLabel || null,
        expiresInDays: Number.isFinite(days) && days >= 1 ? days : 7
      }
    });
  };

  const handleCopyLink = async () => {
    const url = createdInvite?.url;
    if (!url) return;
    try {
      await navigator.clipboard.writeText(url);
      setCopied(true);
    } catch {
      setCopied(false);
    }
  };

  const handleRevoke = (inviteId: string) => {
    setRevokeError(null);
    setRevokingId(inviteId);
    revokeInvite.mutate({teamId: team.id, inviteId});
  };

  return (
    <div className="flex flex-col gap-4">
      {revokeError && (
        <p role="alert" className="rounded-xl bg-danger-soft px-4 py-3 text-sm font-medium text-danger">
          {revokeError}
        </p>
      )}

      <Card className="overflow-hidden">
        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-line px-6 py-4">
          <div className="flex items-center gap-2.5">
            <h2 className="text-base font-black text-ink">لینک‌های دعوت</h2>
            <span className="text-xs font-semibold text-ink-soft">{toFaNumber(invites.length)} مورد</span>
          </div>
          <Button type="button" size="sm" onPress={handleOpenCreate}>
            <Plus className="size-4" aria-hidden="true" />
            ساخت لینک دعوت
          </Button>
        </div>

        {invites.length === 0 ? (
          <div className="flex flex-col items-center gap-3 px-6 py-10 text-center">
            <span className="grid size-11 place-items-center rounded-2xl bg-paper text-ink-soft">
              <Link2 className="size-5" aria-hidden="true" />
            </span>
            <p className="text-sm font-semibold text-ink">هنوز لینک دعوت فعالی نساخته‌اید</p>
            <p className="max-w-sm text-xs leading-relaxed text-ink-soft">
              یک لینک دعوت بسازید و برای هم‌گروهی‌تان بفرستید تا با یک کلیک عضو گروه شود.
            </p>
          </div>
        ) : (
          <ul className="divide-y divide-line">
            {invites.map((invite) => {
              const roleMeta = TEAM_ROLE_META[invite.role];
              const isUsed = Boolean(invite.usedAt);
              const isExpired = !isUsed && Date.parse(invite.expiresAt) < now;

              return (
                <li
                  key={invite.id}
                  className="flex flex-col gap-3 px-6 py-4 sm:flex-row sm:items-center sm:justify-between"
                >
                  <div className="min-w-0">
                    <div className="flex flex-wrap items-center gap-2">
                      <p className="truncate text-sm font-bold text-ink">
                        {invite.label ? <BidiText>{invite.label}</BidiText> : 'لینک دعوت'}
                      </p>
                      <Badge variant={roleMeta.tone}>{roleMeta.label}</Badge>
                      {isUsed ? (
                        <Badge variant="success">استفاده‌شده</Badge>
                      ) : isExpired ? (
                        <Badge variant="danger">منقضی‌شده</Badge>
                      ) : (
                        <Badge variant="neutral">فعال</Badge>
                      )}
                    </div>
                    <p className="mt-1 text-xs text-ink-soft">
                      ساخت: {formatJalaliDateFa(invite.createdAt)} · انقضا:{' '}
                      {formatJalaliDateFa(invite.expiresAt)}
                    </p>
                  </div>

                  {!isUsed && (
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      isPending={revokingId === invite.id}
                      onPress={() => handleRevoke(invite.id)}
                      className="self-start text-danger hover:bg-danger-soft hover:text-danger sm:self-center"
                    >
                      <Trash2 className="size-3.5" aria-hidden="true" />
                      لغو دعوت
                    </Button>
                  )}
                </li>
              );
            })}
          </ul>
        )}
      </Card>

      <Dialog
        isOpen={isDialogOpen}
        onOpenChange={setIsDialogOpen}
        title={createdInvite ? 'لینک دعوت آماده است' : 'ساخت لینک دعوت'}
        description={
          createdInvite
            ? 'این لینک فقط همین یک‌بار نمایش داده می‌شود. آن را کپی کنید و برای دعوت‌شده بفرستید.'
            : 'نقش و مدت اعتبار لینک را انتخاب کنید.'
        }
      >
        {createdInvite?.url ? (
          <div className="flex flex-col gap-4">
            <div className="rounded-2xl border border-line bg-paper p-3.5">
              <p dir="ltr" className="break-all font-mono text-xs leading-relaxed text-ink select-all">
                {createdInvite.url}
              </p>
            </div>
            <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-ink-soft">
              <span>نقش: {TEAM_ROLE_META[createdInvite.role].label}</span>
              <span>انقضا: {formatJalaliDateFa(createdInvite.expiresAt)}</span>
            </div>
            <div className="flex items-center justify-end gap-2">
              <Button type="button" variant="ghost" size="sm" onPress={() => setIsDialogOpen(false)}>
                بستن
              </Button>
              <Button type="button" variant="accent" size="sm" onPress={() => void handleCopyLink()}>
                {copied ? (
                  <>
                    <Check className="size-4" aria-hidden="true" />
                    کپی شد
                  </>
                ) : (
                  <>
                    <Copy className="size-4" aria-hidden="true" />
                    کپی لینک
                  </>
                )}
              </Button>
            </div>
          </div>
        ) : (
          <form onSubmit={handleSubmit} className="flex flex-col gap-4" noValidate>
            <Select
              label="نقش دعوت‌شده"
              options={ASSIGNABLE_ROLE_OPTIONS}
              value={role}
              onChange={(val) => setRole(val as TeamRole)}
            />

            <TextField
              label="برچسب یا یادداشت (اختیاری)"
              placeholder="مثلاً نام یا ایمیل فرد دعوت‌شده"
              value={label}
              onChange={setLabel}
              maxLength={120}
            />

            <Select
              label="مدت اعتبار لینک"
              options={INVITE_EXPIRY_OPTIONS}
              value={expiresInDays}
              onChange={setExpiresInDays}
            />

            {createInvite.error && (
              <p
                role="alert"
                className="rounded-xl bg-danger-soft px-3.5 py-2.5 text-sm font-medium text-danger"
              >
                {getTeamMutationErrorMessage(createInvite.error, 'ساخت لینک دعوت انجام نشد.')}
              </p>
            )}

            <div className="flex items-center justify-end gap-2 pt-1">
              <Button
                type="button"
                variant="ghost"
                size="sm"
                isDisabled={createInvite.isPending}
                onPress={() => setIsDialogOpen(false)}
              >
                انصراف
              </Button>
              <Button type="submit" size="sm" isPending={createInvite.isPending}>
                ساخت لینک
              </Button>
            </div>
          </form>
        )}
      </Dialog>
    </div>
  );
};
