import type {AgentJobKind, GenerationMode, McpScope} from '@API/Proxy/types';

export const AWAITING_AGENT_MESSAGE = 'این کار منتظر مدل متصل از طریق MCP است';

export const PREPARE_NEXT_DAYS_PROMPT_FA = 'با ابزارهای hanichi، prompt «prepare_next_days» را اجرا کن';
export const PREPARE_NEXT_DAYS_PROMPT_EN = 'Using the hanichi MCP tools, run the "prepare_next_days" prompt.';

export const GENERATION_MODE_OPTIONS: ReadonlyArray<{
  value: GenerationMode;
  label: string;
  description: string;
}> = [
  {
    value: 'auto',
    label: 'خودکار',
    description:
      'اگر مدل سرور تنظیم شده باشد از آن استفاده می‌شود؛ وگرنه کارها در صف مدل متصل (MCP) قرار می‌گیرند.'
  },
  {
    value: 'server',
    label: 'فقط مدل سرور',
    description: 'همه‌ی درس‌ها و تمرین‌ها فقط با مدل‌های تنظیم‌شده روی سرور ساخته می‌شوند.'
  },
  {
    value: 'agent',
    label: 'فقط مدل متصل (MCP)',
    description: 'هیچ درخواستی به مدل سرور ارسال نمی‌شود و همه‌ی کارها منتظر مدل متصل تو می‌مانند.'
  }
];

export const MCP_SCOPE_ORDER: readonly McpScope[] = ['read', 'write', 'generate'] as const;

export const MCP_SCOPE_META: Record<McpScope, {label: string; description: string}> = {
  read: {
    label: 'خواندن',
    description: 'مشاهده‌ی پروژه‌ها، برنامه، کارهای امروز و حافظه‌ی یادگیرنده'
  },
  write: {
    label: 'نوشتن',
    description: 'ساخت پروژه، ثبت پیشرفت، افزودن فلش‌کارت و یادداشت حافظه'
  },
  generate: {
    label: 'تولید محتوا',
    description: 'برداشتن کارهای صف انتظار و ارسال درس، آزمون، تمرین و برنامه'
  }
};

export const AGENT_JOB_KIND_LABELS: Record<AgentJobKind, string> = {
  lesson: 'درس',
  plan: 'برنامه',
  assessment: 'تعیین سطح',
  quiz: 'آزمون',
  cards: 'فلش‌کارت',
  exercise: 'تمرین کد',
  review: 'بررسی کد',
  examples: 'مثال‌ها',
  memory: 'حافظه',
  plan_review: 'بازبینی برنامه',
  translation: 'ترجمه',
  other: 'سایر'
};

export const buildClaudeCodeCommand = (mcpUrl: string, secret: string): string =>
  `claude mcp add --transport http hanichi ${mcpUrl} --header "Authorization: Bearer ${secret}"`;

export const buildCodexCommand = (mcpUrl: string, secret: string): string =>
  [
    '# Codex reads the token from an environment variable; keep it in your shell profile',
    `echo 'export HANICHI_MCP_TOKEN="${secret}"' >> ~/.zshrc && source ~/.zshrc`,
    `codex mcp add hanichi --url ${mcpUrl} --bearer-token-env-var HANICHI_MCP_TOKEN`
  ].join('\n');

export const buildAntigravityCommand = (mcpUrl: string, secret: string): string =>
  `agy mcp add --header "Authorization: Bearer ${secret}" hanichi ${mcpUrl}`;

export const buildGrokCommand = (mcpUrl: string, secret: string): string =>
  `grok mcp add --transport http hanichi ${mcpUrl} --header "Authorization: Bearer ${secret}"`;

export type McpClientSetup = {
  id: string;
  label: string;
  copyLabel: string;
  build: (mcpUrl: string, secret: string) => string;
};

/** Ready-to-paste setup for each supported MCP client (order = tab order). */
export const MCP_CLIENT_SETUPS: McpClientSetup[] = [
  {
    id: 'claude',
    label: 'Claude Code',
    copyLabel: 'کپی دستور',
    build: (url, secret) => buildClaudeCodeCommand(url, secret)
  },
  {
    id: 'codex',
    label: 'Codex',
    copyLabel: 'کپی دستورها',
    build: (url, secret) => buildCodexCommand(url, secret)
  },
  {
    id: 'antigravity',
    label: 'Antigravity',
    copyLabel: 'کپی دستور',
    build: (url, secret) => buildAntigravityCommand(url, secret)
  },
  {id: 'grok', label: 'Grok', copyLabel: 'کپی دستور', build: (url, secret) => buildGrokCommand(url, secret)},
  {id: 'json', label: 'JSON', copyLabel: 'کپی JSON', build: (url, secret) => buildGenericMcpJson(url, secret)}
];

export const buildGenericMcpJson = (mcpUrl: string, secret: string): string =>
  JSON.stringify(
    {
      mcpServers: {
        hanichi: {
          type: 'http',
          url: mcpUrl,
          headers: {
            Authorization: `Bearer ${secret}`
          }
        }
      }
    },
    null,
    2
  );

export const buildCreateProjectPrompt = (goal: string): string => {
  const trimmed = goal.trim();
  const suffix =
    ' قبل از ساخت پروژه، فوریت زمانی و اهمیتش را از من بپرس، متن goal را کوتاه (۱ تا ۲ جمله) بنویس، و برای تعیین سطح و برنامه هر کار منتظری در list_agent_jobs بود با get_agent_job و submit_agent_job کامل کن.';
  if (trimmed) {
    return `با ابزارهای hanichi و فراخوانی create_project، یک پروژه‌ی یادگیری برای این هدف بساز و مراحل اولیه را آماده کن: «${trimmed}».${suffix}`;
  }
  return `با ابزارهای hanichi و فراخوانی create_project، یک پروژه‌ی یادگیری تازه برای من بساز و مراحل اولیه را آماده کن.${suffix}`;
};
