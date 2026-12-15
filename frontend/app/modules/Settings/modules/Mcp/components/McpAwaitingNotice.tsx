import {Link} from '@tanstack/react-router';
import {Cable, Cpu} from 'lucide-react';
import {useMemo} from 'react';
import {cn} from 'tailwind-variants';

import {useGetMcpStatus, useListMcpTokens} from '@API/Proxy/endpoints/mcp/mcp';

import {BidiText} from '@components/ui/BidiText';
import {getUserTimeZone} from '@utils/date';

import {CopyButton} from './CopyButton';

export type McpAwaitingNoticeProps = {
  /** Short Persian label describing what is waiting (e.g. «تعیین سطح», «ساخت درس»). */
  taskLabel?: string;
  /** Compact layout for inline panels like Reader Ask, Podcast, Examples, or Code Review. */
  compact?: boolean;
  className?: string;
};

/**
 * Shown inside AI waiting/generating states when the learner has no active server AI model
 * (or forced MCP-only mode). Gives a one-click copyable prompt for their MCP client,
 * or links to configure an API key / MCP connection if neither is set up yet.
 */
export const McpAwaitingNotice = ({taskLabel, compact = false, className}: McpAwaitingNoticeProps) => {
  const tz = useMemo(() => getUserTimeZone(), []);
  const statusQuery = useGetMcpStatus({tz}, {query: {staleTime: 60_000}});
  const status = statusQuery.data?.status === 200 ? statusQuery.data.data : undefined;

  const hasServerGeneration = status ? status.serverModel && status.mode !== 'agent' : true;
  const tokensQuery = useListMcpTokens({
    query: {
      staleTime: 60_000,
      enabled: Boolean(status && !hasServerGeneration && !status.connected)
    }
  });

  if (!status || hasServerGeneration) return null;

  const hasMcpToken = (tokensQuery.data?.status === 200 ? tokensQuery.data.data.length : 0) > 0;
  const hasMcpConfigured = status.connected || hasMcpToken;

  const prompt = taskLabel
    ? `با ابزارهای hanichi، کار منتظر «${taskLabel}» در list_agent_jobs را با get_agent_job و submit_agent_job کامل کن.`
    : 'با ابزارهای hanichi، کارهای منتظر در list_agent_jobs را با get_agent_job و submit_agent_job کامل کن.';

  if (!hasMcpConfigured) {
    return (
      <div
        className={cn(
          'flex w-full flex-col gap-2.5 rounded-2xl border border-accent/35 bg-accent-soft/25 text-start',
          compact ? 'p-3 text-xs' : 'max-w-lg p-4 text-xs',
          className
        )}
      >
        <div className="flex items-center gap-2 font-black text-ink">
          <Cable className="size-4 shrink-0 text-accent" aria-hidden="true" />
          <span>مدل AI یا اتصال MCP تنظیم نشده است</span>
        </div>
        <p className="leading-relaxed text-ink-soft">
          برای تکمیل این مرحله لازم است یک کلید API در تنظیمات مدل‌ها اضافه کنی یا مدل شخصی‌ات را از طریق MCP وصل
          کنی.
        </p>
        <div className="flex flex-wrap items-center gap-2">
          <Link
            to="/settings/models"
            className="inline-flex h-8 items-center gap-1.5 rounded-full bg-ink px-3.5 text-xs font-bold text-paper transition hover:bg-ink/90"
          >
            <Cpu className="size-3.5" />
            تنظیمات مدل‌ها
          </Link>
          <Link
            to="/settings/mcp"
            className="inline-flex h-8 items-center gap-1.5 rounded-full border border-ink bg-surface px-3.5 text-xs font-bold text-ink transition hover:bg-ink/5"
          >
            <Cable className="size-3.5" />
            اتصال MCP
          </Link>
        </div>
      </div>
    );
  }

  return (
    <div
      className={cn(
        'flex w-full flex-col gap-2.5 rounded-2xl border border-accent/35 bg-accent-soft/25 text-start',
        compact ? 'p-3 text-xs' : 'max-w-lg p-4 text-xs',
        className
      )}
    >
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex items-center gap-2 font-black text-ink">
          <Cable className="size-4 shrink-0 text-accent" aria-hidden="true" />
          <span>منتظر مدل AI متصل از طریق MCP</span>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <CopyButton value={prompt} label="کپی پرامپت" variant="primary" size="sm" />
          <Link
            to="/settings/mcp"
            className="text-xs font-bold text-ink-soft underline underline-offset-4 transition hover:text-ink"
          >
            تنظیمات MCP
          </Link>
        </div>
      </div>

      <p className="leading-relaxed text-ink-soft">
        مدل سرور فعال نیست؛ این پرامپت را در چت مدل متصلت (Claude، Codex، Antigravity یا Grok) بفرست تا این
        مرحله انجام شود:
      </p>

      {!compact && (
        <div className="rounded-xl border border-line bg-surface px-3 py-2 text-xs leading-relaxed text-ink select-all">
          <BidiText>{prompt}</BidiText>
        </div>
      )}
    </div>
  );
};
