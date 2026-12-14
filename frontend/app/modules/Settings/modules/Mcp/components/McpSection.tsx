import {useQueryClient} from '@tanstack/react-query';
import {
  AlertCircle,
  Cable,
  Clock,
  KeyRound,
  Layers,
  Loader2,
  Plus,
  RefreshCw,
  Trash2,
  Wifi,
  WifiOff
} from 'lucide-react';
import {useMemo, useState} from 'react';
import {cn} from 'tailwind-variants';

import {
  getGetMcpStatusQueryKey,
  getListAgentJobsQueryKey,
  getListMcpTokensQueryKey,
  useGetMcpStatus,
  useListAgentJobs,
  useListMcpTokens,
  useRevokeMcpToken,
  useUpdateMcpSettings
} from '@API/Proxy/endpoints/mcp/mcp';
import type {GenerationMode, McpToken} from '@API/Proxy/types';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Dialog} from '@components/ui/Dialog';
import {ApiError} from '@libs/Http';
import {formatJalaliDateFa, formatRelativeTimeFa, getUserTimeZone} from '@utils/date';
import {toFaNumber} from '@utils/number';

import {
  AGENT_JOB_KIND_LABELS,
  GENERATION_MODE_OPTIONS,
  MCP_SCOPE_META,
  PREPARE_NEXT_DAYS_PROMPT_FA
} from '../constants';
import {CopyButton} from './CopyButton';
import {CreateTokenDialog} from './CreateTokenDialog';

export const McpSection = () => {
  const queryClient = useQueryClient();
  const tz = useMemo(() => getUserTimeZone(), []);

  const statusQuery = useGetMcpStatus({tz});
  const tokensQuery = useListMcpTokens();
  const jobsQuery = useListAgentJobs();

  const updateSettings = useUpdateMcpSettings();
  const revokeToken = useRevokeMcpToken();

  const [createOpen, setCreateOpen] = useState(false);
  const [revokeTarget, setRevokeTarget] = useState<McpToken | null>(null);
  const [modeError, setModeError] = useState<string | null>(null);
  const [revokeError, setRevokeError] = useState<string | null>(null);

  const status = statusQuery.data?.status === 200 ? statusQuery.data.data : undefined;
  const tokens = tokensQuery.data?.status === 200 ? tokensQuery.data.data : [];
  const jobs = jobsQuery.data?.status === 200 ? jobsQuery.data.data : [];

  const isLoading = statusQuery.isPending || tokensQuery.isPending;
  const fetchError = statusQuery.error ?? tokensQuery.error;

  const selectedMode: GenerationMode = status?.mode ?? 'auto';
  const activeModeMeta =
    GENERATION_MODE_OPTIONS.find((item) => item.value === selectedMode) ?? GENERATION_MODE_OPTIONS[0];

  const handleSelectMode = async (mode: GenerationMode) => {
    if (mode === selectedMode || updateSettings.isPending) return;
    setModeError(null);
    try {
      await updateSettings.mutateAsync({data: {mode}});
      await queryClient.invalidateQueries({queryKey: getGetMcpStatusQueryKey()});
    } catch (err) {
      setModeError(err instanceof ApiError ? err.message : 'ذخیره‌ی حالت تولید محتوا انجام نشد.');
    }
  };

  const handleConfirmRevoke = async () => {
    if (!revokeTarget) return;
    setRevokeError(null);
    try {
      await revokeToken.mutateAsync({tokenId: revokeTarget.id});
      setRevokeTarget(null);
      await Promise.all([
        queryClient.invalidateQueries({queryKey: getListMcpTokensQueryKey()}),
        queryClient.invalidateQueries({queryKey: getGetMcpStatusQueryKey()})
      ]);
    } catch (err) {
      setRevokeError(err instanceof ApiError ? err.message : 'لغو توکن انجام نشد. دوباره تلاش کن.');
    }
  };

  const handleRefreshAll = () => {
    void Promise.all([
      queryClient.invalidateQueries({queryKey: getGetMcpStatusQueryKey()}),
      queryClient.invalidateQueries({queryKey: getListAgentJobsQueryKey()}),
      queryClient.invalidateQueries({queryKey: getListMcpTokensQueryKey()})
    ]);
  };

  return (
    <div className="flex flex-col gap-6">
      {/* Intro banner */}
      <Card className="flex flex-wrap items-start justify-between gap-4 p-6 sm:p-7">
        <div className="flex items-start gap-3">
          <span className="grid size-10 shrink-0 place-items-center rounded-2xl bg-accent-soft text-accent">
            <Cable className="size-5" aria-hidden="true" />
          </span>
          <div className="flex flex-col gap-1">
            <h2 className="text-lg font-black text-ink">اتصال MCP</h2>
            <p className="max-w-prose text-sm leading-relaxed text-ink-soft">
              <BidiText>
                با مدل خودت (Claude Code، Codex، Antigravity، Grok و…) به هنی‌چی وصل شو؛ مدل تو درس‌ها، سؤال‌ها و
                مراحل باقی‌مانده را می‌سازد.
              </BidiText>
            </p>
          </div>
        </div>

        <Button
          type="button"
          variant="outline"
          size="sm"
          onPress={handleRefreshAll}
          isDisabled={statusQuery.isFetching || jobsQuery.isFetching}
        >
          <RefreshCw
            className={cn('size-3.5', (statusQuery.isFetching || jobsQuery.isFetching) && 'animate-spin')}
          />
          به‌روزرسانی وضعیت
        </Button>
      </Card>

      {isLoading && (
        <div className="grid gap-6 lg:grid-cols-2">
          <Card className="h-52 animate-pulse bg-surface/70" />
          <Card className="h-52 animate-pulse bg-surface/70" />
        </div>
      )}

      {!isLoading && fetchError && (
        <Card className="flex flex-col items-start gap-4 p-6">
          <div className="flex items-center gap-2 text-danger">
            <AlertCircle className="size-5 shrink-0" />
            <h3 className="font-bold">دریافت اطلاعات اتصال MCP انجام نشد</h3>
          </div>
          <p className="text-sm text-ink-soft">{fetchError.message}</p>
          <Button type="button" variant="outline" size="sm" onPress={handleRefreshAll}>
            <RefreshCw className="size-3.5" />
            تلاش دوباره
          </Button>
        </Card>
      )}

      {!isLoading && !fetchError && status && (
        <>
          {/* Mode segmented control */}
          <Card className="flex flex-col gap-4 p-6">
            <div className="flex flex-col gap-1">
              <h3 className="text-base font-black text-ink">روش ساخت درس‌ها و تمرین‌ها</h3>
              <p className="text-sm text-ink-soft">
                انتخاب کن کارهای هوش مصنوعی با مدل سرور انجام شوند یا منتظر مدل متصل تو بمانند.
              </p>
            </div>

            <div role="radiogroup" aria-label="حالت تولید محتوا" className="grid gap-2.5 sm:grid-cols-3">
              {GENERATION_MODE_OPTIONS.map((option) => {
                const isSelected = option.value === selectedMode;
                return (
                  <button
                    key={option.value}
                    type="button"
                    role="radio"
                    aria-checked={isSelected}
                    disabled={updateSettings.isPending}
                    onClick={() => void handleSelectMode(option.value)}
                    className={cn(
                      'flex cursor-pointer flex-col items-start gap-1.5 rounded-2xl border-2 px-4 py-3.5 text-start transition outline-none focus-visible:ring-4 focus-visible:ring-accent/30 disabled:cursor-not-allowed disabled:opacity-60',
                      isSelected
                        ? 'border-ink bg-ink text-paper'
                        : 'border-line bg-paper/50 text-ink hover:border-ink/40'
                    )}
                  >
                    <span className="text-sm font-black">
                      <BidiText>{option.label}</BidiText>
                    </span>
                    <span
                      className={cn(
                        'text-xs leading-relaxed',
                        isSelected ? 'text-paper/80' : 'text-ink-soft'
                      )}
                    >
                      <BidiText>{option.description}</BidiText>
                    </span>
                  </button>
                );
              })}
            </div>

            <p className="text-xs text-ink-soft">
              حالت فعلی: <strong className="text-ink">{activeModeMeta.label}</strong>
              {updateSettings.isPending && ' — در حال ذخیره…'}
            </p>

            {modeError && (
              <div
                role="alert"
                className="flex items-start gap-2 rounded-2xl border border-danger/25 bg-danger-soft px-4 py-3 text-sm text-danger"
              >
                <AlertCircle className="mt-0.5 size-4 shrink-0" />
                <span>{modeError}</span>
              </div>
            )}
          </Card>

          {/* Status & pending jobs card */}
          <Card className="flex flex-col gap-5 p-6">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div className="flex flex-wrap items-center gap-2.5">
                <h3 className="text-base font-black text-ink">وضعیت اتصال و صف کارها</h3>
                <Badge variant={status.connected ? 'success' : 'neutral'}>
                  {status.connected ? <Wifi className="size-3.5" /> : <WifiOff className="size-3.5" />}
                  {status.connected ? 'متصل' : 'متصل نیست'}
                </Badge>
              </div>

              <div className="flex flex-wrap items-center gap-2 text-xs text-ink-soft">
                <Clock className="size-3.5" aria-hidden="true" />
                <span>
                  آخرین فعالیت:{' '}
                  <strong className="text-ink">
                    {status.lastSeenAt ? formatRelativeTimeFa(status.lastSeenAt) : 'هنوز اتصالی ثبت نشده'}
                  </strong>
                </span>
              </div>
            </div>

            <div className="grid gap-3 sm:grid-cols-3">
              <div className="flex flex-col gap-1 rounded-2xl border border-line bg-paper/55 px-4 py-3">
                <span className="text-xs font-semibold text-ink-soft">کارهای در انتظار مدل</span>
                <span className="text-xl font-black text-ink">
                  {toFaNumber(status.awaitingAgentJobs)} کار
                </span>
              </div>

              <div className="flex flex-col gap-1 rounded-2xl border border-line bg-paper/55 px-4 py-3">
                <span className="text-xs font-semibold text-ink-soft">محتوای آماده</span>
                <span className="text-xl font-black text-ink">{toFaNumber(status.readyDays)} روز آینده</span>
                {status.readyUntil && (
                  <span className="text-xs text-ink-soft">تا {formatJalaliDateFa(status.readyUntil)}</span>
                )}
              </div>

              <div className="flex flex-col gap-1 rounded-2xl border border-line bg-paper/55 px-4 py-3">
                <span className="text-xs font-semibold text-ink-soft">نشانی سرور MCP</span>
                <div className="flex items-center justify-between gap-2">
                  <bdi dir="ltr" className="truncate font-mono text-xs font-semibold text-ink">
                    {status.mcpUrl}
                  </bdi>
                  <CopyButton
                    value={status.mcpUrl}
                    label="کپی"
                    variant="ghost"
                    size="sm"
                    className="h-7 px-2 text-xs"
                  />
                </div>
              </div>
            </div>

            {/* Pending jobs list */}
            <div className="flex flex-col gap-3 border-t border-line/70 pt-4">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="flex items-center gap-2">
                  <Layers className="size-4 text-ink-soft" aria-hidden="true" />
                  <h4 className="text-sm font-bold text-ink">کارهای در صف انتظار</h4>
                  <Badge variant={jobs.length > 0 ? 'accent' : 'neutral'}>{toFaNumber(jobs.length)}</Badge>
                </div>

                {jobs.length > 0 && (
                  <CopyButton
                    value={PREPARE_NEXT_DAYS_PROMPT_FA}
                    label="کپی پرامپت آماده‌سازی"
                    variant="outline"
                    size="sm"
                  />
                )}
              </div>

              {jobsQuery.isPending ? (
                <div className="h-16 animate-pulse rounded-2xl bg-paper/60" />
              ) : jobs.length === 0 ? (
                <p className="rounded-2xl border border-dashed border-line bg-paper/40 px-4 py-4 text-xs text-ink-soft">
                  در حال حاضر کاری در صف انتظار مدل متصل نیست.
                </p>
              ) : (
                <ul className="flex flex-col divide-y divide-line/60 rounded-2xl border border-line bg-paper/40">
                  {jobs.map((job) => (
                    <li key={job.id} className="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
                      <div className="flex min-w-0 flex-1 flex-col gap-0.5">
                        <div className="flex flex-wrap items-center gap-2">
                          <span className="text-sm font-bold text-ink">
                            <BidiText>{job.title}</BidiText>
                          </span>
                          <Badge variant="neutral">{AGENT_JOB_KIND_LABELS[job.kind] ?? job.kind}</Badge>
                          {job.claimedAt && <Badge variant="accent">در حال انجام</Badge>}
                        </div>
                        {job.projectTitle && (
                          <span className="text-xs text-ink-soft">
                            پروژه: <BidiText>{job.projectTitle}</BidiText>
                          </span>
                        )}
                      </div>

                      <span className="shrink-0 text-xs text-ink-soft">
                        {formatRelativeTimeFa(job.createdAt)}
                      </span>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          </Card>

          {/* Tokens card */}
          <Card className="flex flex-col gap-5 p-6">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div className="flex flex-col gap-0.5">
                <h3 className="text-base font-black text-ink">توکن‌های شخصی</h3>
                <p className="text-sm text-ink-soft">
                  برای هر ابزار یا دستگاه یک توکن جدا بساز تا هر وقت خواستی بتوانی آن را لغو کنی.
                </p>
              </div>

              <Button type="button" size="sm" onPress={() => setCreateOpen(true)}>
                <Plus className="size-4" />
                ساخت توکن
              </Button>
            </div>

            {tokens.length === 0 ? (
              <div className="flex flex-col items-start gap-3 rounded-2xl border border-dashed border-line bg-paper/40 p-5">
                <div className="flex items-center gap-2 text-sm font-bold text-ink">
                  <KeyRound className="size-4 text-accent" />
                  هنوز توکنی نساخته‌ای
                </div>
                <p className="max-w-prose text-xs leading-relaxed text-ink-soft">
                  یک توکن بساز و دستور اتصال را در{' '}
                  <bdi dir="ltr" className="font-semibold">
                    Claude Code, Codex, Antigravity, Grok
                  </bdi>{' '}
                  یا هر کلاینت MCP دیگری وارد کن.
                </p>
                <Button type="button" size="sm" onPress={() => setCreateOpen(true)}>
                  <Plus className="size-4" />
                  ساخت اولین توکن
                </Button>
              </div>
            ) : (
              <ul className="flex flex-col divide-y divide-line/70 rounded-2xl border border-line bg-paper/35">
                {tokens.map((token) => (
                  <li
                    key={token.id}
                    className="flex flex-wrap items-center justify-between gap-4 px-4 py-4 sm:px-5"
                  >
                    <div className="flex min-w-0 flex-1 flex-col gap-2">
                      <div className="flex flex-wrap items-center gap-2">
                        <span className="text-sm font-black text-ink">
                          <BidiText>{token.name}</BidiText>
                        </span>
                        <span className="rounded-lg border border-line bg-surface px-2 py-0.5 font-mono text-xs text-ink-soft">
                          <bdi dir="ltr">{token.prefix}…</bdi>
                        </span>
                      </div>

                      <div className="flex flex-wrap items-center gap-1.5">
                        {token.scopes.map((scope) => (
                          <Badge key={scope} variant="neutral">
                            {MCP_SCOPE_META[scope]?.label ?? scope}
                          </Badge>
                        ))}
                      </div>

                      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-ink-soft">
                        <span>ساخته‌شده: {formatJalaliDateFa(token.createdAt)}</span>
                        <span aria-hidden="true" className="text-ink-soft/40">
                          ·
                        </span>
                        <span>
                          آخرین استفاده:{' '}
                          {token.lastUsedAt ? formatRelativeTimeFa(token.lastUsedAt) : 'هنوز استفاده نشده'}
                        </span>
                      </div>
                    </div>

                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      onPress={() => {
                        setRevokeError(null);
                        setRevokeTarget(token);
                      }}
                      className="text-danger hover:bg-danger-soft hover:text-danger"
                    >
                      <Trash2 className="size-4" />
                      لغو توکن
                    </Button>
                  </li>
                ))}
              </ul>
            )}
          </Card>
        </>
      )}

      <CreateTokenDialog isOpen={createOpen} onOpenChange={setCreateOpen} />

      {/* Revoke confirmation dialog */}
      <Dialog
        isOpen={Boolean(revokeTarget)}
        onOpenChange={(open) => {
          if (!open) {
            setRevokeTarget(null);
            setRevokeError(null);
          }
        }}
        title="لغو توکن اتصال؟"
        description={
          revokeTarget ? (
            <span>
              توکن «<BidiText>{revokeTarget.name}</BidiText>» بلافاصله از کار می‌افتد و کلاینتی که با آن وصل بوده
              دیگر دسترسی نخواهد داشت.
            </span>
          ) : undefined
        }
      >
        <div className="flex flex-col gap-4">
          {revokeError && (
            <div
              role="alert"
              className="flex items-start gap-2 rounded-2xl border border-danger/25 bg-danger-soft px-4 py-3 text-sm text-danger"
            >
              <AlertCircle className="mt-0.5 size-4 shrink-0" />
              <span>{revokeError}</span>
            </div>
          )}

          <div className="flex items-center justify-end gap-2">
            <Button
              type="button"
              variant="ghost"
              size="sm"
              isDisabled={revokeToken.isPending}
              onPress={() => setRevokeTarget(null)}
            >
              انصراف
            </Button>
            <Button
              type="button"
              variant="primary"
              size="sm"
              isDisabled={revokeToken.isPending}
              onPress={() => void handleConfirmRevoke()}
              className="bg-danger text-white hover:bg-danger/90"
            >
              {revokeToken.isPending ? (
                <>
                  <Loader2 className="size-4 animate-spin" />
                  در حال لغو…
                </>
              ) : (
                'بله، لغو کن'
              )}
            </Button>
          </div>
        </div>
      </Dialog>
    </div>
  );
};
