import {useQueryClient} from '@tanstack/react-query';
import {AlertCircle, Check, KeyRound, Loader2, ShieldAlert, Terminal} from 'lucide-react';
import {type FormEvent, useState} from 'react';
import {Tab, TabList, TabPanel, Tabs} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import {
  getGetMcpStatusQueryKey,
  getListMcpTokensQueryKey,
  useCreateMcpToken
} from '@API/Proxy/endpoints/mcp/mcp';
import type {McpScope, McpTokenCreated} from '@API/Proxy/types';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Dialog} from '@components/ui/Dialog';
import {TextField} from '@components/ui/TextField';
import {ApiError} from '@libs/Http';

import {
  buildClaudeCodeCommand,
  buildGenericMcpJson,
  MCP_SCOPE_META,
  MCP_SCOPE_ORDER,
  PREPARE_NEXT_DAYS_PROMPT_EN,
  PREPARE_NEXT_DAYS_PROMPT_FA
} from '../constants';
import {CopyButton} from './CopyButton';

export type CreateTokenDialogProps = {
  isOpen: boolean;
  onOpenChange: (isOpen: boolean) => void;
};

export const CreateTokenDialog = ({isOpen, onOpenChange}: CreateTokenDialogProps) => {
  const queryClient = useQueryClient();
  const createToken = useCreateMcpToken();

  const [name, setName] = useState('');
  const [scopes, setScopes] = useState<McpScope[]>(() => [...MCP_SCOPE_ORDER]);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [created, setCreated] = useState<McpTokenCreated | null>(null);

  const resetForm = () => {
    setName('');
    setScopes([...MCP_SCOPE_ORDER]);
    setErrorMessage(null);
    setCreated(null);
    createToken.reset();
  };

  const handleOpenChange = (open: boolean) => {
    if (!open) {
      resetForm();
    }
    onOpenChange(open);
  };

  const toggleScope = (scope: McpScope) => {
    setScopes((prev) => {
      if (prev.includes(scope)) {
        if (prev.length <= 1) return prev;
        return prev.filter((item) => item !== scope);
      }
      return [...prev, scope];
    });
  };

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const trimmed = name.trim();
    if (!trimmed) {
      setErrorMessage('یک نام برای توکن بنویس.');
      return;
    }
    if (scopes.length === 0) {
      setErrorMessage('حداقل یک دسترسی انتخاب کن.');
      return;
    }

    setErrorMessage(null);
    try {
      const res = await createToken.mutateAsync({data: {name: trimmed, scopes}});
      if (res.status !== 201) {
        setErrorMessage('ساخت توکن انجام نشد. دوباره تلاش کن.');
        return;
      }
      setCreated(res.data);
      await Promise.all([
        queryClient.invalidateQueries({queryKey: getListMcpTokensQueryKey()}),
        queryClient.invalidateQueries({queryKey: getGetMcpStatusQueryKey()})
      ]);
    } catch (err) {
      setErrorMessage(err instanceof ApiError ? err.message : 'ساخت توکن با خطا روبه‌رو شد.');
    }
  };

  const claudeCommand = created ? buildClaudeCodeCommand(created.mcpUrl, created.secret) : '';
  const genericJson = created ? buildGenericMcpJson(created.mcpUrl, created.secret) : '';

  return (
    <Dialog
      isOpen={isOpen}
      onOpenChange={handleOpenChange}
      title={created ? 'توکن آماده است' : 'ساخت توکن اتصال MCP'}
      description={
        created ? (
          <span>
            توکن «<BidiText>{created.token.name}</BidiText>» ساخته شد. دستور اتصال را همین الان کپی کن.
          </span>
        ) : (
          'یک نام و سطح دسترسی برای مدل متصل انتخاب کن.'
        )
      }
      className={created ? 'max-w-2xl' : 'max-w-lg'}
    >
      {!created ? (
        <form onSubmit={(event) => void handleSubmit(event)} className="flex flex-col gap-5">
          <TextField
            label="نام توکن"
            placeholder="مثلاً: Claude Code لپ‌تاپ"
            value={name}
            onChange={(value) => {
              setName(value);
              if (errorMessage) setErrorMessage(null);
            }}
            maxLength={60}
            isDisabled={createToken.isPending}
            autoFocus
          />

          <div className="flex flex-col gap-2">
            <span className="text-sm font-semibold text-ink-soft">دسترسی‌ها</span>
            <div className="flex flex-col gap-2">
              {MCP_SCOPE_ORDER.map((scope) => {
                const meta = MCP_SCOPE_META[scope];
                const isSelected = scopes.includes(scope);
                const isOnlySelected = isSelected && scopes.length === 1;
                return (
                  <button
                    key={scope}
                    type="button"
                    disabled={createToken.isPending || isOnlySelected}
                    onClick={() => toggleScope(scope)}
                    aria-pressed={isSelected}
                    className={cn(
                      'flex cursor-pointer items-start gap-3 rounded-2xl border px-4 py-3 text-start transition outline-none focus-visible:ring-4 focus-visible:ring-accent/30 disabled:cursor-not-allowed',
                      isSelected ? 'border-ink bg-ink/[0.04]' : 'border-line bg-paper/50 hover:border-ink/40'
                    )}
                  >
                    <span
                      className={cn(
                        'mt-0.5 grid size-5 shrink-0 place-items-center rounded-md border transition',
                        isSelected
                          ? 'border-ink bg-ink text-paper'
                          : 'border-line bg-surface text-transparent'
                      )}
                    >
                      <Check className="size-3.5" />
                    </span>
                    <span className="flex flex-col gap-0.5">
                      <span className="text-sm font-bold text-ink">
                        {meta.label}{' '}
                        <bdi dir="ltr" className="font-mono text-xs font-normal text-ink-soft">
                          ({scope})
                        </bdi>
                      </span>
                      <span className="text-xs text-ink-soft">{meta.description}</span>
                    </span>
                  </button>
                );
              })}
            </div>
          </div>

          {errorMessage && (
            <div
              role="alert"
              className="flex items-start gap-2 rounded-2xl border border-danger/25 bg-danger-soft px-4 py-3 text-sm text-danger"
            >
              <AlertCircle className="mt-0.5 size-4 shrink-0" />
              <span>{errorMessage}</span>
            </div>
          )}

          <div className="flex items-center justify-end gap-2 pt-1">
            <Button
              type="button"
              variant="ghost"
              size="sm"
              isDisabled={createToken.isPending}
              onPress={() => handleOpenChange(false)}
            >
              انصراف
            </Button>
            <Button type="submit" size="sm" isDisabled={createToken.isPending || !name.trim()}>
              {createToken.isPending ? (
                <>
                  <Loader2 className="size-4 animate-spin" />
                  در حال ساخت…
                </>
              ) : (
                <>
                  <KeyRound className="size-4" />
                  ساخت توکن
                </>
              )}
            </Button>
          </div>
        </form>
      ) : (
        <div className="flex max-h-[75dvh] flex-col gap-5 overflow-y-auto pe-1">
          <div
            role="status"
            className="flex items-start gap-2.5 rounded-2xl border border-accent/35 bg-accent-soft/50 px-4 py-3 text-xs leading-relaxed text-ink"
          >
            <ShieldAlert className="mt-0.5 size-4 shrink-0 text-accent" />
            <span>
              این توکن <strong>فقط همین یک بار</strong> نمایش داده می‌شود و بعد از بستن پنجره دیگر قابل مشاهده
              نیست.
            </span>
          </div>

          {/* Raw secret */}
          <div className="flex flex-col gap-2">
            <div className="flex items-center justify-between gap-2">
              <span className="text-xs font-bold text-ink-soft">توکن شخصی (Secret)</span>
              <CopyButton value={created.secret} label="کپی توکن" />
            </div>
            <div className="overflow-x-auto rounded-2xl border border-line bg-paper px-4 py-3">
              <bdi dir="ltr" className="block font-mono text-xs font-semibold text-ink select-all">
                {created.secret}
              </bdi>
            </div>
          </div>

          {/* Setup tabs */}
          <Tabs defaultSelectedKey="claude" className="flex flex-col gap-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <span className="inline-flex items-center gap-1.5 text-xs font-bold text-ink-soft">
                <Terminal className="size-3.5" />
                راه‌اندازی کلاینت
              </span>
              <TabList
                aria-label="روش‌های اتصال MCP"
                className="inline-flex items-center gap-1 rounded-full border border-line bg-paper p-0.5"
              >
                <Tab
                  id="claude"
                  className={({isSelected, isFocusVisible}) =>
                    cn(
                      'inline-flex h-8 cursor-pointer items-center rounded-full px-3 text-xs font-bold transition outline-none',
                      isSelected ? 'bg-ink text-paper' : 'text-ink-soft hover:text-ink',
                      isFocusVisible && 'ring-2 ring-accent/40'
                    )
                  }
                >
                  <bdi dir="ltr">Claude Code</bdi>
                </Tab>
                <Tab
                  id="json"
                  className={({isSelected, isFocusVisible}) =>
                    cn(
                      'inline-flex h-8 cursor-pointer items-center rounded-full px-3 text-xs font-bold transition outline-none',
                      isSelected ? 'bg-ink text-paper' : 'text-ink-soft hover:text-ink',
                      isFocusVisible && 'ring-2 ring-accent/40'
                    )
                  }
                >
                  <bdi dir="ltr">JSON</bdi> عمومی
                </Tab>
              </TabList>
            </div>

            <TabPanel id="claude" className="flex flex-col gap-2 outline-none">
              <div className="overflow-x-auto rounded-2xl border border-line bg-paper p-4">
                <pre className="m-0 font-mono text-xs leading-relaxed text-ink">
                  <bdi dir="ltr" className="block whitespace-pre-wrap break-all select-all">
                    {claudeCommand}
                  </bdi>
                </pre>
              </div>
              <div className="flex justify-end">
                <CopyButton value={claudeCommand} label="کپی دستور" />
              </div>
            </TabPanel>

            <TabPanel id="json" className="flex flex-col gap-2 outline-none">
              <div className="overflow-x-auto rounded-2xl border border-line bg-paper p-4">
                <pre className="m-0 font-mono text-xs leading-relaxed text-ink">
                  <bdi dir="ltr" className="block whitespace-pre select-all">
                    {genericJson}
                  </bdi>
                </pre>
              </div>
              <div className="flex justify-end">
                <CopyButton value={genericJson} label="کپی JSON" />
              </div>
            </TabPanel>
          </Tabs>

          {/* First prompt to paste */}
          <div className="flex flex-col gap-3 rounded-2xl border border-line bg-paper/60 p-4">
            <div className="flex flex-col gap-0.5">
              <span className="text-xs font-bold text-ink">اولین پرامپت برای شروع</span>
              <span className="text-xs text-ink-soft">
                بعد از اتصال، یکی از این پرامپت‌ها را برای مدل خودت بفرست تا محتوای روزهای آینده را آماده کند:
              </span>
            </div>

            <div className="flex flex-col gap-2">
              <div className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-line bg-surface px-3.5 py-2.5">
                <p className="min-w-0 flex-1 text-xs leading-relaxed font-semibold text-ink">
                  <BidiText>{PREPARE_NEXT_DAYS_PROMPT_FA}</BidiText>
                </p>
                <CopyButton value={PREPARE_NEXT_DAYS_PROMPT_FA} label="کپی فارسی" />
              </div>

              <div className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-line bg-surface px-3.5 py-2.5">
                <p className="min-w-0 flex-1 font-mono text-xs leading-relaxed text-ink">
                  <bdi dir="ltr" className="block text-start">
                    {PREPARE_NEXT_DAYS_PROMPT_EN}
                  </bdi>
                </p>
                <CopyButton value={PREPARE_NEXT_DAYS_PROMPT_EN} label="کپی انگلیسی" />
              </div>
            </div>
          </div>

          <div className="flex justify-end pt-1">
            <Button type="button" size="sm" onPress={() => handleOpenChange(false)}>
              کپی کردم، بستن
            </Button>
          </div>
        </div>
      )}
    </Dialog>
  );
};
