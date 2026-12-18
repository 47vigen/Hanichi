import {useQueryClient} from '@tanstack/react-query';
import {Link, useNavigate} from '@tanstack/react-router';
import {
  AlertCircle,
  ArrowLeft,
  Cable,
  CheckCircle2,
  ChevronDown,
  Compass,
  Cpu,
  FileText,
  Link2,
  Loader2,
  Map as MapIcon,
  Paperclip,
  RefreshCw,
  Sparkles,
  Upload,
  X
} from 'lucide-react';
import {
  type ClipboardEvent,
  type DragEvent,
  type FormEvent,
  type KeyboardEvent,
  useEffect,
  useMemo,
  useRef,
  useState
} from 'react';
import {cn} from 'tailwind-variants';

import {useFindSimilarGroups} from '@API/Proxy/endpoints/groups/groups';
import {useGetMcpStatus, useListMcpTokens} from '@API/Proxy/endpoints/mcp/mcp';
import {
  getListProjectsQueryKey,
  useAddSource,
  useCreateProject,
  useDiscoverSources,
  useUploadPdfSource
} from '@API/Proxy/endpoints/projects/projects';
import type {GroupCard, PriorityLevel, ProjectStarter, SuggestedSource} from '@API/Proxy/types';
import {RequestJoinDialog} from '@Groups/components';
import {normalizeHttpUrl, SuggestedSourcesList} from '@Projects/components/SuggestedSources';
import {IMPORTANCE_OPTIONS, PRIORITY_HINT, URGENCY_OPTIONS} from '@Projects/priorityMeta';
import {formatFileSizeFa, isSingleHttpUrl, stripPdfExtension, validatePdfFile} from '@Projects/utils/helpers';
import {CopyButton} from '@Settings/modules/Mcp/components/CopyButton';
import {McpGoalHint} from '@Settings/modules/Mcp/components/McpGoalHint';
import {buildCreateProjectPrompt} from '@Settings/modules/Mcp/constants';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Chip} from '@components/ui/Chip';
import {ProgressBar} from '@components/ui/ProgressBar';
import {ApiError} from '@libs/Http';
import {getUserTimeZone} from '@utils/date';
import {toFaNumber} from '@utils/number';

import {ProjectStartersSection} from './ProjectStartersSection';
import {SimilarGroupsPanel} from './SimilarGroupsPanel';

export type GoalIntakeProps = {
  /** Optional heading override; defaults to «چی می‌خوای یاد بگیری؟». */
  heading?: string;
  /** Optional subtitle under the heading. */
  subtitle?: string;
  className?: string;
};

type SubmitStage = 'idle' | 'creating' | 'uploadingPdf' | 'addingSources';

const looksLikeRoadmapText = (text: string): boolean => {
  const trimmed = text.trim();
  if (trimmed.length >= 400) return true;
  const lines = trimmed.split(/\r?\n/);
  if (lines.length < 4) return false;
  const headings = lines.filter(
    (l) => /^\s*#{1,6}\s+/.test(l) || /(فاز|مرحله|فصل|هفته|phase|module|week)\s*[۰-۹٠-٩0-9]+/i.test(l)
  ).length;
  const bullets = lines.filter((l) => /^\s*(?:[-*•]|\d+[.)])\s+/.test(l)).length;
  return headings >= 2 || bullets >= 5;
};

const deriveConciseGoal = (raw: string): string => {
  const lines = raw
    .split(/\r?\n/)
    .map((l) =>
      l
        .replace(/^\s*\[[^\]]{4,32}\]\s*[^:]{1,40}:\s*/, '')
        .replace(/^#+\s*/, '')
        .replace(/\*\*/g, '')
        .trim()
    )
    .filter((l) => l.length >= 6 && !/^[-*_]{3,}$/.test(l));
  const first = lines[0] ?? raw.trim();
  return first.length > 160 ? `${first.slice(0, 157).trim()}…` : first;
};

export const GoalIntake = ({
  heading = 'چی می‌خوای یاد بگیری؟',
  subtitle = 'یک موضوع، یک جمله یا لینک مستندات بنویس — یا فایل PDF خودت را بکش و اینجا رها کن.',
  className
}: GoalIntakeProps) => {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const tz = useMemo(() => getUserTimeZone(), []);
  const mcpStatusQuery = useGetMcpStatus({tz}, {query: {staleTime: 60_000}});
  const mcpStatus = mcpStatusQuery.data?.status === 200 ? mcpStatusQuery.data.data : undefined;
  const hasServerGeneration = mcpStatus ? mcpStatus.serverModel && mcpStatus.mode !== 'agent' : true;
  const mcpTokensQuery = useListMcpTokens({
    query: {
      staleTime: 60_000,
      enabled: Boolean(mcpStatus && !hasServerGeneration)
    }
  });
  const hasMcpToken = (mcpTokensQuery.data?.status === 200 ? mcpTokensQuery.data.data.length : 0) > 0;
  const hasMcpConfigured = Boolean(mcpStatus?.connected) || hasMcpToken;
  const isCheckingMcp =
    (mcpStatusQuery.isPending && !mcpStatus) ||
    (Boolean(mcpStatus && !hasServerGeneration && !mcpStatus.connected) &&
      mcpTokensQuery.isPending &&
      !mcpTokensQuery.data);
  const isSetupRequired = Boolean(mcpStatus && !hasServerGeneration && !hasMcpConfigured);
  const isMcpOnlyMode = Boolean(mcpStatus && !hasServerGeneration && hasMcpConfigured);

  const fileInputRef = useRef<HTMLInputElement>(null);
  const discoverRequestIdRef = useRef(0);
  const uploadedPdfRef = useRef(false);
  const addedSourceUrlsRef = useRef<Set<string>>(new Set());

  const [goal, setGoal] = useState('');
  const [roadmapText, setRoadmapText] = useState('');
  const [roadmapOpen, setRoadmapOpen] = useState(false);
  const [roadmapAutoDetected, setRoadmapAutoDetected] = useState(false);
  const [urgency, setUrgency] = useState<PriorityLevel>('normal');
  const [importance, setImportance] = useState<PriorityLevel>('normal');
  const [pdfFile, setPdfFile] = useState<File | null>(null);
  const [isDragging, setIsDragging] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [createdProjectId, setCreatedProjectId] = useState<string | null>(null);
  const [submitStage, setSubmitStage] = useState<SubmitStage>('idle');

  const [showSuggestions, setShowSuggestions] = useState(false);
  const [suggestions, setSuggestions] = useState<SuggestedSource[]>([]);
  const [selectedUrls, setSelectedUrls] = useState<Set<string>>(() => new Set());
  const [discoveredForGoal, setDiscoveredForGoal] = useState<string | null>(null);
  const [discoverError, setDiscoverError] = useState<string | null>(null);
  const [isDiscovering, setIsDiscovering] = useState(false);

  const [similarQueryGoal, setSimilarQueryGoal] = useState('');
  const [dismissedSimilarGoal, setDismissedSimilarGoal] = useState<string | null>(null);
  const [requestJoinGroup, setRequestJoinGroup] = useState<GroupCard | null>(null);

  const createProject = useCreateProject();
  const uploadPdf = useUploadPdfSource();
  const addSource = useAddSource();
  const discoverSources = useDiscoverSources();

  useEffect(() => {
    const trimmed = goal.trim().slice(0, 400);
    if (trimmed.length < 6 || trimmed === similarQueryGoal) return;
    const timer = window.setTimeout(() => {
      setSimilarQueryGoal(trimmed);
    }, 600);
    return () => window.clearTimeout(timer);
  }, [goal, similarQueryGoal]);

  const similarGroupsQuery = useFindSimilarGroups(
    {goal: similarQueryGoal, limit: 3},
    {
      query: {
        enabled: hasServerGeneration && similarQueryGoal.length >= 3,
        retry: false
      }
    }
  );

  const similarGroups =
    similarGroupsQuery.data?.status === 200 ? similarGroupsQuery.data.data.slice(0, 3) : [];
  const showSimilarGroups =
    similarQueryGoal.length >= 3 && similarGroups.length > 0 && dismissedSimilarGoal !== similarQueryGoal;

  const handleSelectStarter = (starter: ProjectStarter) => {
    const nextGoal = starter.goal;
    if (goal.trim() !== nextGoal) {
      resetDiscovery();
    }
    setGoal(nextGoal);
    setErrorMessage(null);
    setDismissedSimilarGoal(null);
    const trimmed = nextGoal.trim();
    setSimilarQueryGoal(trimmed.length >= 3 ? trimmed : '');
  };

  const isUrl = isSingleHttpUrl(goal);
  const isPending =
    submitStage !== 'idle' || createProject.isPending || uploadPdf.isPending || addSource.isPending;
  const canSubmit =
    !isPending && (goal.trim().length > 0 || roadmapText.trim().length > 0 || pdfFile !== null);
  const canDiscover = goal.trim().length > 0 && !isPending && !isDiscovering;
  const hasStaleSuggestions =
    discoveredForGoal !== null && goal.trim().length > 0 && goal.trim() !== discoveredForGoal;

  const resetDiscovery = () => {
    discoverRequestIdRef.current += 1;
    setShowSuggestions(false);
    setSuggestions([]);
    setSelectedUrls(new Set());
    setDiscoveredForGoal(null);
    setDiscoverError(null);
    setIsDiscovering(false);
  };

  const handleDiscover = async () => {
    const trimmed = goal.trim();
    if (!trimmed || isPending || isDiscovering) return;

    const requestId = ++discoverRequestIdRef.current;
    setShowSuggestions(true);
    setIsDiscovering(true);
    setDiscoverError(null);

    try {
      const res = await discoverSources.mutateAsync({data: {query: trimmed.slice(0, 500)}});
      if (requestId !== discoverRequestIdRef.current) return;

      if (res.status !== 200) {
        setDiscoverError('پیدا کردن منابع پیشنهادی انجام نشد. دوباره تلاش کن.');
        return;
      }

      const nextSuggestions = res.data.suggestions ?? [];
      setSuggestions(nextSuggestions);
      setDiscoveredForGoal(trimmed);
      setSelectedUrls((prev) => {
        const available = new Set(nextSuggestions.map((item) => item.url));
        const next = new Set<string>();
        for (const url of prev) {
          if (available.has(url)) next.add(url);
        }
        return next;
      });
    } catch (err) {
      if (requestId !== discoverRequestIdRef.current) return;
      setDiscoverError(
        err instanceof ApiError ? err.message : 'جست‌وجوی منابع با خطا روبه‌رو شد. دوباره تلاش کن.'
      );
    } finally {
      if (requestId === discoverRequestIdRef.current) {
        setIsDiscovering(false);
      }
    }
  };

  const handleToggleSuggestion = (source: SuggestedSource) => {
    setSelectedUrls((prev) => {
      const next = new Set(prev);
      if (next.has(source.url)) {
        next.delete(source.url);
      } else {
        next.add(source.url);
      }
      return next;
    });
  };

  const handleSelectAllSuggestions = () => {
    setSelectedUrls(new Set(suggestions.filter((item) => !item.alreadyAdded).map((item) => item.url)));
  };

  const handleClearSuggestionSelection = () => {
    setSelectedUrls(new Set());
  };

  const handleSelectFile = (file: File | undefined) => {
    if (!file) return;
    const validationError = validatePdfFile(file);
    if (validationError) {
      setErrorMessage(validationError);
      return;
    }
    setErrorMessage(null);
    uploadedPdfRef.current = false;
    setPdfFile(file);
  };

  const handleDragOver = (event: DragEvent<HTMLDivElement>) => {
    event.preventDefault();
    if (!isPending) setIsDragging(true);
  };

  const handleDragLeave = (event: DragEvent<HTMLDivElement>) => {
    if (event.currentTarget.contains(event.relatedTarget as Node | null)) return;
    setIsDragging(false);
  };

  const handleDrop = (event: DragEvent<HTMLDivElement>) => {
    event.preventDefault();
    setIsDragging(false);
    if (isPending) return;
    const file = event.dataTransfer.files[0];
    handleSelectFile(file);
  };

  const submitGoal = async () => {
    if (!canSubmit) return;
    setErrorMessage(null);

    const trimmed = goal.trim();
    const trimmedRoadmap = roadmapText.trim();
    const effectiveGoal =
      trimmed ||
      (trimmedRoadmap ? deriveConciseGoal(trimmedRoadmap) : pdfFile ? stripPdfExtension(pdfFile.name) : '');
    if (!effectiveGoal) {
      setErrorMessage('یک موضوع، نقشهٔ راه، لینک یا فایل PDF وارد کن.');
      return;
    }

    try {
      let projectId = createdProjectId;

      if (!projectId) {
        setSubmitStage('creating');
        const created = await createProject.mutateAsync({
          data: {
            goal: effectiveGoal,
            roadmapText: trimmedRoadmap || undefined,
            urgency,
            importance
          }
        });
        if (created.status !== 201) {
          setErrorMessage('ساخت پروژه انجام نشد. دوباره تلاش کن.');
          return;
        }
        projectId = created.data.id;
        setCreatedProjectId(projectId);
      }

      if (pdfFile && !uploadedPdfRef.current) {
        setSubmitStage('uploadingPdf');
        await uploadPdf.mutateAsync({projectId, data: {file: pdfFile}});
        uploadedPdfRef.current = true;
      }

      const normalizedGoalUrl = isSingleHttpUrl(trimmed) ? normalizeHttpUrl(trimmed) : null;
      const selectedSuggestions = suggestions.filter((item) => {
        if (!selectedUrls.has(item.url)) return false;
        if (addedSourceUrlsRef.current.has(item.url)) return false;
        if (normalizedGoalUrl && normalizeHttpUrl(item.url) === normalizedGoalUrl) return false;
        return true;
      });

      if (selectedSuggestions.length > 0) {
        setSubmitStage('addingSources');
        for (const source of selectedSuggestions) {
          await addSource.mutateAsync({
            projectId,
            data: {
              kind: 'url',
              url: source.url,
              title: source.title,
              crawl: source.crawl
            }
          });
          addedSourceUrlsRef.current.add(source.url);
        }
      }

      await queryClient.invalidateQueries({queryKey: getListProjectsQueryKey()});
      await navigate({to: '/projects/$projectId', params: {projectId}});
    } catch (err) {
      setErrorMessage(err instanceof ApiError ? err.message : 'مشکلی پیش آمد. دوباره تلاش کن.');
    } finally {
      setSubmitStage('idle');
    }
  };

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    void submitGoal();
  };

  const handleGoalPaste = (event: ClipboardEvent<HTMLTextAreaElement>) => {
    const pasted = event.clipboardData.getData('text');
    if (!pasted || !looksLikeRoadmapText(pasted)) return;
    event.preventDefault();
    setRoadmapText(pasted.slice(0, 100000));
    setRoadmapOpen(true);
    setRoadmapAutoDetected(true);
    if (!goal.trim()) {
      setGoal(deriveConciseGoal(pasted));
    }
    if (errorMessage) setErrorMessage(null);
  };

  const handleTextareaKeyDown = (event: KeyboardEvent<HTMLTextAreaElement>) => {
    if (
      event.key === 'Enter' &&
      !event.shiftKey &&
      !goal.includes('\n') &&
      !roadmapOpen &&
      !roadmapText.trim()
    ) {
      event.preventDefault();
      void submitGoal();
    }
  };

  const pendingLabel =
    submitStage === 'uploadingPdf'
      ? 'در حال بارگذاری PDF…'
      : submitStage === 'addingSources'
        ? 'در حال افزودن منابع انتخاب‌شده…'
        : 'در حال ساخت پروژه…';

  if (isCheckingMcp) {
    return (
      <div className={cn('flex flex-col gap-6', className)}>
        <Card className="h-64 animate-pulse bg-surface/70" />
      </div>
    );
  }

  if (isSetupRequired) {
    return (
      <div className={cn('flex flex-col gap-6', className)}>
        <Card className="flex flex-col gap-6 border-accent/35 p-6 sm:p-8 md:p-10">
          <div className="flex flex-col gap-2">
            <span className="mb-1 grid size-12 place-items-center rounded-2xl bg-accent-soft text-accent">
              <Sparkles className="size-6" />
            </span>
            <h2 className="text-2xl font-black tracking-tight sm:text-3xl">
              <BidiText>قبل از ساخت پروژه، یک مدل AI یا اتصال MCP تنظیم کن</BidiText>
            </h2>
            <p className="max-w-prose text-sm leading-relaxed text-ink-soft sm:text-base">
              هنی‌چی برای ساختن مسیر یادگیری، درس‌ها، فلش‌کارت و تمرین‌ها به یک مدل هوش مصنوعی نیاز دارد. برای
              شروع یکی از دو روش زیر را فعال کن:
            </p>
          </div>

          <div className="grid gap-4 sm:grid-cols-2">
            <div className="flex flex-col justify-between gap-4 rounded-2xl border border-line bg-paper/55 p-5">
              <div className="flex flex-col gap-2">
                <span className="grid size-10 place-items-center rounded-xl bg-ink text-paper">
                  <Cpu className="size-5" aria-hidden="true" />
                </span>
                <h3 className="text-base font-black text-ink">
                  <BidiText>افزودن کلید API مدل</BidiText>
                </h3>
                <p className="text-xs leading-relaxed text-ink-soft">
                  کلید API خودت را از OpenAI، Anthropic، Google یا سرویس‌های سازگار وارد کن تا پروژه‌ها و درس‌ها
                  مستقیم داخل همین سایت ساخته شوند.
                </p>
              </div>

              <Link
                to="/settings/models"
                className="inline-flex h-11 w-full items-center justify-center gap-2 rounded-full bg-ink px-5 text-sm font-bold text-paper transition outline-none hover:bg-ink/90 focus-visible:ring-4 focus-visible:ring-accent/30"
              >
                <Cpu className="size-4" />
                تنظیمات مدل‌ها
                <ArrowLeft className="size-4" />
              </Link>
            </div>

            <div className="flex flex-col justify-between gap-4 rounded-2xl border border-line bg-paper/55 p-5">
              <div className="flex flex-col gap-2">
                <span className="grid size-10 place-items-center rounded-xl bg-accent-soft text-accent">
                  <Cable className="size-5" aria-hidden="true" />
                </span>
                <h3 className="text-base font-black text-ink">
                  <BidiText>اتصال مدل شخصی با MCP</BidiText>
                </h3>
                <p className="text-xs leading-relaxed text-ink-soft">
                  اگر کلید API نداری، مدل شخصی‌ات در Claude Code، Codex، Antigravity یا Grok را از طریق MCP به
                  هنی‌چی وصل کن تا پروژه‌ها را برایت بسازد.
                </p>
              </div>

              <Link
                to="/settings/mcp"
                className="inline-flex h-11 w-full items-center justify-center gap-2 rounded-full border-2 border-ink bg-surface px-5 text-sm font-bold text-ink transition outline-none hover:bg-ink/5 focus-visible:ring-4 focus-visible:ring-accent/30"
              >
                <Cable className="size-4" />
                راه‌اندازی اتصال MCP
                <ArrowLeft className="size-4" />
              </Link>
            </div>
          </div>
        </Card>
      </div>
    );
  }

  if (isMcpOnlyMode) {
    const mcpPrompt = buildCreateProjectPrompt(goal);
    const isConnected = Boolean(mcpStatus?.connected);

    return (
      <div className={cn('flex flex-col gap-6', className)}>
        <Card className="flex flex-col gap-6 border-accent/35 p-6 sm:p-8 md:p-10">
          <div className="flex flex-col gap-2">
            <div className="mb-1 flex flex-wrap items-center gap-2">
              <span className="grid size-12 place-items-center rounded-2xl bg-accent-soft text-accent">
                <Cable className="size-6" />
              </span>
              {isConnected ? (
                <Badge variant="success">
                  <CheckCircle2 className="size-3.5" />
                  <BidiText>متصل به MCP</BidiText>
                </Badge>
              ) : (
                <Badge variant="accent">
                  <Cable className="size-3.5" />
                  <BidiText>توکن MCP ساخته شد · منتظر اولین پیام از مدل AI تو</BidiText>
                </Badge>
              )}
            </div>
            <h2 className="text-2xl font-black tracking-tight sm:text-3xl">
              <BidiText>حالا برو داخل مدل AI انتخابی‌ات و این را بگو</BidiText>
            </h2>
            <p className="max-w-prose text-sm leading-relaxed text-ink-soft sm:text-base">
              چون کلید API مدل روی سرور تنظیم نشده، پروژه‌ها و درس‌ها را از طریق مدل هوش مصنوعی خودت (مثل{' '}
              <BidiText>Claude Code</BidiText>، <BidiText>Codex</BidiText>، <BidiText>Antigravity</BidiText>{' '}
              یا <BidiText>Grok</BidiText>) می‌سازی. موضوع یادگیری‌ات را بنویس، پرامپت آماده را کپی کن و برای
              مدلت بفرست:
            </p>
          </div>

          {!isConnected && (
            <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-line bg-paper/70 px-4 py-3 text-xs text-ink-soft">
              <span>
                هنوز اولین اتصال از سمت مدل ثبت نشده؛ مطمئن شو دستور اتصال MCP را در ابزار هوش مصنوعی خودت
                اجرا کرده‌ای، بعد پرامپت زیر را بفرست.
              </span>
              <Link
                to="/settings/mcp"
                className="shrink-0 font-bold text-ink underline underline-offset-4 transition hover:text-accent"
              >
                دیدن دستور اتصال MCP
              </Link>
            </div>
          )}

          <div className="flex flex-col gap-3">
            <input
              type="text"
              value={goal}
              onChange={(event) => setGoal(event.target.value)}
              maxLength={400}
              placeholder="اختیاری: موضوعی که می‌خواهی یاد بگیری بنویس (مثلاً: مکالمه انگلیسی B2)…"
              aria-label="هدف یادگیری برای پرامپت MCP"
              className="w-full rounded-2xl border-2 border-line bg-paper/50 px-4 py-3 text-sm text-ink transition outline-none placeholder:text-ink-soft/60 focus:border-ink focus:bg-surface"
            />

            <div className="flex flex-col gap-3 rounded-2xl border border-accent/35 bg-accent-soft/20 p-4">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <span className="text-xs font-black text-ink">
                  این پرامپت را در چت مدل AI خودت (Claude / Codex / Antigravity / Grok) بفرست:
                </span>
                <CopyButton value={mcpPrompt} label="کپی پرامپت" variant="primary" size="sm" />
              </div>

              <div className="rounded-xl border border-line bg-surface px-4 py-3 text-xs leading-relaxed text-ink select-all">
                <BidiText>{mcpPrompt}</BidiText>
              </div>
            </div>
          </div>

          <div className="flex flex-wrap items-center justify-between gap-3 border-t border-line/70 pt-4 text-xs">
            <Link
              to="/settings/mcp"
              className="inline-flex items-center gap-1.5 font-bold text-ink transition hover:text-accent"
            >
              <Cable className="size-3.5" />
              تنظیمات و دستور اتصال MCP
            </Link>

            <Link
              to="/settings/models"
              className="inline-flex items-center gap-1.5 font-bold text-ink-soft transition hover:text-ink"
            >
              <Cpu className="size-3.5" />
              می‌خواهی مستقیم در سایت بسازی؟ افزودن کلید API
              <ArrowLeft className="size-3.5" />
            </Link>
          </div>
        </Card>
      </div>
    );
  }

  return (
    <div className={cn('flex flex-col gap-6', className)}>
      <Card
        onDragOver={handleDragOver}
        onDragLeave={handleDragLeave}
        onDrop={handleDrop}
        className={cn(
          'relative flex flex-col gap-6 p-6 transition sm:p-8 md:p-10',
          isDragging && 'border-accent bg-accent-soft/20 ring-4 ring-accent/20'
        )}
      >
        <div className="flex flex-col gap-2">
          <span className="mb-1 grid size-12 place-items-center rounded-2xl bg-accent-soft text-accent">
            <Sparkles className="size-6" />
          </span>
          <h2 className="text-2xl font-black tracking-tight sm:text-3xl">{heading}</h2>
          <p className="max-w-prose text-sm leading-relaxed text-ink-soft sm:text-base">{subtitle}</p>
        </div>

        <form onSubmit={handleSubmit} className="flex flex-col gap-4">
          <div className="relative">
            <textarea
              value={goal}
              onChange={(event) => {
                const nextValue = event.target.value;
                setGoal(nextValue);
                if (errorMessage) setErrorMessage(null);
                if (nextValue.trim().length < 6 && similarQueryGoal) {
                  setSimilarQueryGoal('');
                }
                if (!nextValue.trim() && (showSuggestions || suggestions.length > 0)) {
                  resetDiscovery();
                }
              }}
              onPaste={handleGoalPaste}
              onKeyDown={handleTextareaKeyDown}
              disabled={isPending}
              rows={3}
              maxLength={2000}
              dir={isUrl ? 'ltr' : 'rtl'}
              aria-label={heading}
              placeholder="مثلاً: می‌خوام TanStack Query یاد بگیرم، یا نقشهٔ راهت را اینجا پیست کن، یا لینک مستندات بگذار…"
              className={cn(
                'w-full resize-none rounded-2xl border-2 border-line bg-paper/50 p-4 text-base leading-relaxed text-ink outline-none transition',
                'placeholder:text-ink-soft/60 focus:border-ink focus:bg-surface disabled:opacity-60',
                isUrl && 'text-left font-medium'
              )}
            />
            {isUrl && (
              <div className="mt-2 flex items-center gap-2">
                <Badge variant="accent">
                  <Link2 className="size-3.5" />
                  لینک
                </Badge>
                <span className="text-xs text-ink-soft">این صفحه به‌عنوان منبع پروژه خوانده می‌شود.</span>
              </div>
            )}
          </div>

          <div className="rounded-2xl border border-line bg-paper/45">
            <button
              type="button"
              disabled={isPending}
              onClick={() => setRoadmapOpen((prev) => !prev)}
              className="flex w-full cursor-pointer items-center justify-between gap-3 px-4 py-3 text-start text-sm font-bold text-ink transition hover:bg-paper/70"
            >
              <span className="flex items-center gap-2">
                <MapIcon className="size-4 text-accent" />
                نقشهٔ راه یا سرفصل آماده داری؟ (اختیاری)
                {roadmapText.trim() && (
                  <Badge variant="accent" className="text-[11px]">
                    ثبت شد
                  </Badge>
                )}
              </span>
              <ChevronDown
                className={cn('size-4 text-ink-soft transition-transform', roadmapOpen && 'rotate-180')}
              />
            </button>

            {roadmapOpen && (
              <div className="flex flex-col gap-2.5 border-t border-line px-4 py-3.5">
                {roadmapAutoDetected && (
                  <div className="flex items-start justify-between gap-2 rounded-xl border border-accent/25 bg-accent-soft/40 px-3 py-2 text-xs leading-relaxed text-ink">
                    <span>
                      متن طولانی به‌عنوان <strong>نقشهٔ راه پروژه</strong> جدا شد تا همهٔ فازها، سرفصل‌ها و منابع
                      آن کامل حفظ شود.
                    </span>
                    <button
                      type="button"
                      onClick={() => setRoadmapAutoDetected(false)}
                      aria-label="بستن پیام"
                      className="shrink-0 cursor-pointer text-ink-soft hover:text-ink"
                    >
                      <X className="size-3.5" />
                    </button>
                  </div>
                )}
                <textarea
                  value={roadmapText}
                  onChange={(event) => {
                    setRoadmapText(event.target.value);
                    if (errorMessage) setErrorMessage(null);
                  }}
                  disabled={isPending}
                  rows={6}
                  maxLength={100000}
                  dir="rtl"
                  aria-label="نقشهٔ راه یا سرفصل پروژه"
                  placeholder="فازها، سرفصل‌ها، پروژه‌های تمرینی یا منابع پیشنهادی‌ات را کامل اینجا بگذار (تا ۱۰۰ هزار کاراکتر)…"
                  className="w-full resize-y rounded-xl border-2 border-line bg-surface p-3.5 text-sm leading-relaxed text-ink outline-none transition placeholder:text-ink-soft/60 focus:border-ink disabled:opacity-60"
                />
                <div className="flex items-center justify-between gap-2 text-xs text-ink-soft">
                  <span>ترتیب فازها، سؤالات مرور و منابع این متن در برنامه حفظ می‌شود.</span>
                  {roadmapText.trim() && (
                    <button
                      type="button"
                      disabled={isPending}
                      onClick={() => {
                        setRoadmapText('');
                        setRoadmapAutoDetected(false);
                      }}
                      className="cursor-pointer font-semibold text-ink-soft hover:text-danger"
                    >
                      پاک کردن
                    </button>
                  )}
                </div>
              </div>
            )}
          </div>

          <input
            ref={fileInputRef}
            type="file"
            accept=".pdf,application/pdf"
            className="sr-only"
            disabled={isPending}
            onChange={(event) => {
              handleSelectFile(event.target.files?.[0]);
              event.target.value = '';
            }}
          />

          {pdfFile ? (
            <div className="flex items-center justify-between gap-3 rounded-2xl border border-line bg-paper/70 px-4 py-3">
              <div className="flex min-w-0 items-center gap-3">
                <span className="grid size-10 shrink-0 place-items-center rounded-xl bg-accent-soft text-accent">
                  <FileText className="size-5" />
                </span>
                <div className="min-w-0">
                  <p className="truncate text-sm font-bold text-ink">
                    <BidiText>{pdfFile.name}</BidiText>
                  </p>
                  <p className="text-xs text-ink-soft">{formatFileSizeFa(pdfFile.size)}</p>
                </div>
              </div>
              <button
                type="button"
                disabled={isPending}
                onClick={() => setPdfFile(null)}
                aria-label="حذف فایل پیوست"
                className="grid size-8 shrink-0 cursor-pointer place-items-center rounded-full text-ink-soft transition hover:bg-ink/5 hover:text-ink disabled:opacity-50"
              >
                <X className="size-4" />
              </button>
            </div>
          ) : (
            <div
              role="button"
              tabIndex={isPending ? -1 : 0}
              onClick={() => !isPending && fileInputRef.current?.click()}
              onKeyDown={(event) => {
                if ((event.key === 'Enter' || event.key === ' ') && !isPending) {
                  event.preventDefault();
                  fileInputRef.current?.click();
                }
              }}
              className={cn(
                'flex cursor-pointer flex-col items-center justify-center gap-1.5 rounded-2xl border-2 border-dashed border-line bg-paper/40 px-4 py-4 text-center transition hover:border-ink/40 hover:bg-paper/70',
                isDragging && 'border-accent bg-accent-soft/30',
                isPending && 'pointer-events-none opacity-60'
              )}
            >
              <Upload className="size-5 text-ink-soft" />
              <p className="text-sm font-semibold text-ink">فایل PDF را اینجا رها کن یا کلیک کن</p>
              <p className="text-xs text-ink-soft">حداکثر ۵۰ مگابایت</p>
            </div>
          )}

          <div className="flex flex-col gap-3 rounded-2xl border border-line/80 bg-paper/45 px-4 py-3.5">
            <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
              <span className="min-w-20 text-xs font-bold text-ink">فوریت زمانی</span>
              <div className="flex flex-wrap gap-1.5">
                {URGENCY_OPTIONS.map((option) => (
                  <Chip
                    key={option.value}
                    variant={urgency === option.value ? 'selected' : 'subtle'}
                    isDisabled={isPending}
                    onPress={() => setUrgency(option.value)}
                    className="px-3 py-1 text-xs"
                  >
                    {option.label}
                  </Chip>
                ))}
              </div>
            </div>

            <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
              <span className="min-w-20 text-xs font-bold text-ink">اهمیت</span>
              <div className="flex flex-wrap gap-1.5">
                {IMPORTANCE_OPTIONS.map((option) => (
                  <Chip
                    key={option.value}
                    variant={importance === option.value ? 'selected' : 'subtle'}
                    isDisabled={isPending}
                    onPress={() => setImportance(option.value)}
                    className="px-3 py-1 text-xs"
                  >
                    {option.label}
                  </Chip>
                ))}
              </div>
            </div>

            <p className="text-xs text-ink-soft">{PRIORITY_HINT}</p>
          </div>

          {showSimilarGroups && (
            <SimilarGroupsPanel
              groups={similarGroups}
              isDisabled={isPending}
              onDismiss={() => setDismissedSimilarGoal(similarQueryGoal)}
              onRequestJoin={setRequestJoinGroup}
            />
          )}

          {errorMessage && (
            <div
              role="alert"
              className="flex items-start gap-2 rounded-2xl border border-danger/20 bg-red-50 px-4 py-3 text-sm text-danger"
            >
              <AlertCircle className="mt-0.5 size-4 shrink-0" />
              <span>{errorMessage}</span>
            </div>
          )}

          <div className="flex flex-wrap items-center justify-between gap-3 pt-1">
            <div className="flex flex-wrap items-center gap-2">
              <Button
                type="button"
                variant="outline"
                size="md"
                isDisabled={isPending}
                onPress={() => fileInputRef.current?.click()}
              >
                <Paperclip className="size-4" />
                پیوست PDF
              </Button>

              <Button
                type="button"
                variant="outline"
                size="md"
                isDisabled={!canDiscover}
                onPress={() => void handleDiscover()}
              >
                {isDiscovering ? <Loader2 className="size-4 animate-spin" /> : <Compass className="size-4" />}
                پیشنهاد منابع
                {selectedUrls.size > 0 && (
                  <Badge variant="accent" className="mr-0.5">
                    {toFaNumber(selectedUrls.size)}
                  </Badge>
                )}
              </Button>
            </div>

            <Button type="submit" size="lg" isDisabled={!canSubmit}>
              {isPending ? (
                <>
                  <Loader2 className="size-5 animate-spin" />
                  {pendingLabel}
                </>
              ) : (
                <>
                  شروع کن
                  <ArrowLeft className="size-5" />
                </>
              )}
            </Button>
          </div>
        </form>

        <McpGoalHint goal={goal} />

        {showSuggestions && (
          <div className="flex flex-col gap-4 border-t border-line pt-5">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="flex flex-wrap items-center gap-2">
                <span className="inline-flex items-center gap-1.5 text-sm font-bold text-ink">
                  <Sparkles className="size-4 text-accent" />
                  منابع پیشنهادی
                </span>
                {selectedUrls.size > 0 && (
                  <Badge variant="accent">{toFaNumber(selectedUrls.size)} منبع انتخاب‌شده</Badge>
                )}
              </div>

              <div className="flex items-center gap-1.5">
                {hasStaleSuggestions && (
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    isDisabled={!canDiscover}
                    onPress={() => void handleDiscover()}
                  >
                    <RefreshCw className="size-3.5" />
                    به‌روزرسانی پیشنهادها
                  </Button>
                )}
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  isDisabled={isPending}
                  onPress={() => setShowSuggestions(false)}
                >
                  <X className="size-3.5" />
                  بستن
                </Button>
              </div>
            </div>

            {isDiscovering ? (
              <div className="flex flex-col items-center gap-3 rounded-2xl border border-line bg-paper/50 px-5 py-7 text-center">
                <span className="grid size-10 place-items-center rounded-2xl bg-accent-soft text-accent">
                  <Sparkles className="size-5 animate-pulse" />
                </span>
                <p className="text-sm font-bold text-ink">در حال جست‌وجو و بررسی منابع معتبر…</p>
                <ProgressBar
                  isIndeterminate
                  size="xs"
                  tone="accent"
                  aria-label="در حال جست‌وجو و بررسی منابع معتبر"
                  className="w-full max-w-xs"
                />
              </div>
            ) : discoverError ? (
              <div
                role="alert"
                className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-danger/20 bg-red-50 px-4 py-3 text-sm text-danger"
              >
                <div className="flex items-start gap-2">
                  <AlertCircle className="mt-0.5 size-4 shrink-0" />
                  <span>{discoverError}</span>
                </div>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  isDisabled={!canDiscover}
                  onPress={() => void handleDiscover()}
                >
                  <RefreshCw className="size-3.5" />
                  تلاش دوباره
                </Button>
              </div>
            ) : suggestions.length === 0 ? (
              <div className="flex flex-col items-center gap-1.5 rounded-2xl border border-line bg-paper/50 px-5 py-6 text-center">
                <p className="text-sm font-bold text-ink">منبع پیشنهادی تازه‌ای پیدا نشد</p>
                <p className="text-xs text-ink-soft">
                  می‌توانی موضوع را کمی دقیق‌تر بنویسی و دوباره روی «پیشنهاد منابع» کلیک کنی.
                </p>
              </div>
            ) : (
              <SuggestedSourcesList
                suggestions={suggestions}
                selectedUrls={selectedUrls}
                isDisabled={isPending}
                onToggleSelect={handleToggleSuggestion}
                onSelectAll={handleSelectAllSuggestions}
                onClearSelection={handleClearSuggestionSelection}
              />
            )}
          </div>
        )}
      </Card>

      <ProjectStartersSection
        selectedGoal={goal}
        isDisabled={isPending}
        onSelectStarter={handleSelectStarter}
      />

      <RequestJoinDialog group={requestJoinGroup} onClose={() => setRequestJoinGroup(null)} />
    </div>
  );
};
