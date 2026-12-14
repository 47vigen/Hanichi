import {Link} from '@tanstack/react-router';
import {Cable} from 'lucide-react';
import {useMemo} from 'react';

import {useGetMcpStatus} from '@API/Proxy/endpoints/mcp/mcp';

import {BidiText} from '@components/ui/BidiText';
import {getUserTimeZone} from '@utils/date';

import {buildCreateProjectPrompt} from '../constants';
import {CopyButton} from './CopyButton';

export type McpGoalHintProps = {
  goal: string;
};

/**
 * Shown in GoalIntake when no server AI model is configured, offering a copyable
 * MCP prompt so the user's connected agent can call `create_project`.
 */
export const McpGoalHint = ({goal}: McpGoalHintProps) => {
  const tz = useMemo(() => getUserTimeZone(), []);
  const statusQuery = useGetMcpStatus({tz}, {query: {staleTime: 60_000}});
  const status = statusQuery.data?.status === 200 ? statusQuery.data.data : undefined;

  if (!status || status.serverModel) return null;

  const prompt = buildCreateProjectPrompt(goal);

  return (
    <div className="flex flex-col gap-3 rounded-2xl border border-accent/35 bg-accent-soft/25 p-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <Cable className="size-4 shrink-0 text-accent" aria-hidden="true" />
          <span className="text-sm font-black text-ink">
            <BidiText>با MCP بساز</BidiText>
          </span>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <CopyButton value={prompt} label="کپی پرامپت" variant="outline" size="sm" />
          {!status.connected && (
            <Link
              to="/settings/mcp"
              className="text-xs font-bold text-ink underline underline-offset-4 transition hover:text-accent"
            >
              راه‌اندازی اتصال MCP
            </Link>
          )}
        </div>
      </div>

      <p className="text-xs leading-relaxed text-ink-soft">
        مدل سرور فعال نیست؛ می‌توانی این پرامپت را به مدل متصلت بدهی تا پروژه و مراحل اولیه را مستقیم برایت
        بسازد:
      </p>

      <div className="rounded-xl border border-line bg-surface px-3.5 py-2.5 text-xs leading-relaxed text-ink select-all">
        <BidiText>{prompt}</BidiText>
      </div>
    </div>
  );
};
