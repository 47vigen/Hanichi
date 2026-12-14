import {Link} from '@tanstack/react-router';
import {ArrowLeft, Cable, CheckCircle2, Cpu, RefreshCw, Sparkles} from 'lucide-react';
import {cn} from 'tailwind-variants';

import {useGetMcpStatus} from '@API/Proxy/endpoints/mcp/mcp';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Card} from '@components/ui/Card';
import {formatJalaliDateFa} from '@utils/date';
import {toFaNumber} from '@utils/number';

import {PREPARE_NEXT_DAYS_PROMPT_FA} from '../constants';
import {CopyButton} from './CopyButton';

export type McpRunwayBannerProps = {
  tz: string;
  className?: string;
};

/**
 * Displays the learner's prepared-days runway and AI/MCP readiness state on the Today page.
 */
export const McpRunwayBanner = ({tz, className}: McpRunwayBannerProps) => {
  const statusQuery = useGetMcpStatus({tz}, {query: {staleTime: 60_000}});
  const status = statusQuery.data?.status === 200 ? statusQuery.data.data : undefined;

  if (!status) return null;

  if (status.state === 'ok' && (status.serverModel || status.connected)) {
    const sourceText =
      status.serverModel && status.connected
        ? 'مدل AI و MCP روشن'
        : status.serverModel
          ? 'مدل AI'
          : 'MCP روشن';
    const untilText = status.readyUntil ? ` (تا ${formatJalaliDateFa(status.readyUntil)})` : '';

    return (
      <div
        className={cn(
          'flex flex-wrap items-center justify-between gap-2 rounded-2xl border border-line bg-surface/75 px-4 py-2.5 text-xs text-ink-soft',
          className
        )}
      >
        <div className="flex items-center gap-2">
          <CheckCircle2 className="size-4 shrink-0 text-success" aria-hidden="true" />
          <span>
            <BidiText>
              {`با توجه به ${sourceText} تا ${toFaNumber(status.readyDays)} روز آینده آماده‌ای${untilText}`}
            </BidiText>
          </span>
        </div>

        <Link
          to="/settings/mcp"
          className="inline-flex items-center gap-1 font-bold text-ink transition outline-none hover:text-accent focus-visible:ring-2 focus-visible:ring-accent/40"
        >
          اتصال MCP
          <ArrowLeft className="size-3.5" />
        </Link>
      </div>
    );
  }

  if (status.state === 'refresh_needed') {
    return (
      <Card
        className={cn(
          'flex flex-wrap items-center justify-between gap-4 border-accent/40 bg-accent-soft/35 p-5',
          className
        )}
      >
        <div className="flex items-start gap-3">
          <span className="grid size-10 shrink-0 place-items-center rounded-2xl bg-accent-soft text-accent">
            <RefreshCw className="size-5" aria-hidden="true" />
          </span>
          <div className="flex flex-col gap-1.5">
            <h2 className="text-base font-black text-ink">من هم باید به‌روز شوم — دوباره وصلم کن</h2>
            <div className="flex flex-wrap items-center gap-2 text-xs text-ink-soft">
              <Badge variant="neutral">محتوای آماده: {toFaNumber(status.readyDays)} روز</Badge>
              {status.awaitingAgentJobs > 0 && (
                <Badge variant="accent">{toFaNumber(status.awaitingAgentJobs)} کار در صف انتظار</Badge>
              )}
            </div>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <CopyButton value={PREPARE_NEXT_DAYS_PROMPT_FA} label="کپی پرامپت" variant="primary" size="sm" />
          <Link
            to="/settings/mcp"
            className="inline-flex h-9 items-center gap-1.5 rounded-full border border-line bg-surface px-4 text-xs font-bold text-ink transition outline-none hover:border-ink/40 focus-visible:ring-4 focus-visible:ring-accent/30"
          >
            <Cable className="size-3.5" />
            تنظیمات MCP
          </Link>
        </div>
      </Card>
    );
  }

  if (status.state === 'setup_needed') {
    return (
      <Card
        className={cn(
          'flex flex-wrap items-center justify-between gap-4 border-accent/35 bg-surface p-5',
          className
        )}
      >
        <div className="flex items-start gap-3">
          <span className="grid size-10 shrink-0 place-items-center rounded-2xl bg-accent-soft text-accent">
            <Sparkles className="size-5" aria-hidden="true" />
          </span>
          <div className="flex flex-col gap-1">
            <h2 className="text-base font-black text-ink">
              <BidiText>برای ساختن درس‌ها یک مدل AI اضافه کن یا MCP را روشن کن</BidiText>
            </h2>
            <p className="text-xs text-ink-soft">
              می‌توانی کلید مدل خودت را اضافه کنی یا از طریق MCP با مدل شخصی‌ات به هنی‌چی وصل شوی.
            </p>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <Link
            to="/settings/models"
            className="inline-flex h-9 items-center gap-1.5 rounded-full bg-ink px-4 text-xs font-bold text-paper transition outline-none hover:bg-ink/90 focus-visible:ring-4 focus-visible:ring-accent/30"
          >
            <Cpu className="size-3.5" />
            تنظیمات مدل‌ها
          </Link>
          <Link
            to="/settings/mcp"
            className="inline-flex h-9 items-center gap-1.5 rounded-full border-2 border-ink px-4 text-xs font-bold text-ink transition outline-none hover:bg-ink/5 focus-visible:ring-4 focus-visible:ring-accent/30"
          >
            <Cable className="size-3.5" />
            اتصال MCP
          </Link>
        </div>
      </Card>
    );
  }

  return null;
};
