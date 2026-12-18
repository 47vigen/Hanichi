import {useQueryClient} from '@tanstack/react-query';
import {AlertCircle, CheckCircle2, Compass, Loader2, Plus, RefreshCw, Search, Sparkles} from 'lucide-react';
import {type FormEvent, useCallback, useEffect, useRef, useState} from 'react';

import {
  getGetProjectQueryKey,
  getListProjectsQueryKey,
  useAddSource,
  useDiscoverSources
} from '@API/Proxy/endpoints/projects/projects';
import type {SuggestedSource} from '@API/Proxy/types';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Dialog} from '@components/ui/Dialog';
import {ProgressBar} from '@components/ui/ProgressBar';
import {ApiError} from '@libs/Http';
import {toFaNumber} from '@utils/number';

import {SuggestedSourcesList} from './SuggestedSourcesList';

export type DiscoverSourcesDialogProps = {
  projectId: string;
  isOpen: boolean;
  onOpenChange: (open: boolean) => void;
  projectGoal?: string;
};

type DiscoverSourcesDialogBodyProps = {
  projectId: string;
  onClose: () => void;
};

const DiscoverSourcesDialogBody = ({projectId, onClose}: DiscoverSourcesDialogBodyProps) => {
  const queryClient = useQueryClient();
  const {mutateAsync: runDiscoverSources} = useDiscoverSources();
  const {mutateAsync: runAddSource} = useAddSource();

  const requestIdRef = useRef(0);

  const [queryInput, setQueryInput] = useState('');
  const [suggestions, setSuggestions] = useState<SuggestedSource[]>([]);
  const [selectedUrls, setSelectedUrls] = useState<Set<string>>(() => new Set());
  const [addedUrls, setAddedUrls] = useState<Set<string>>(() => new Set());

  const [isDiscovering, setIsDiscovering] = useState(true);
  const [hasLoaded, setHasLoaded] = useState(false);
  const [discoverError, setDiscoverError] = useState<string | null>(null);

  const [isBulkAdding, setIsBulkAdding] = useState(false);
  const [quickAddingUrl, setQuickAddingUrl] = useState<string | null>(null);
  const [addError, setAddError] = useState<string | null>(null);
  const [addedFeedback, setAddedFeedback] = useState<string | null>(null);

  const invalidateProjectQueries = useCallback(async () => {
    await Promise.all([
      queryClient.invalidateQueries({queryKey: getGetProjectQueryKey(projectId)}),
      queryClient.invalidateQueries({queryKey: getListProjectsQueryKey()})
    ]);
  }, [projectId, queryClient]);

  const fetchSuggestions = useCallback(
    async (requestId: number, customQuery?: string) => {
      try {
        const trimmed = customQuery?.trim();
        const res = await runDiscoverSources({
          data: {
            projectId,
            ...(trimmed ? {query: trimmed} : {})
          }
        });

        if (requestId !== requestIdRef.current) return;

        if (res.status !== 200) {
          setDiscoverError('پیدا کردن منابع پیشنهادی انجام نشد. دوباره تلاش کن.');
          setHasLoaded(true);
          return;
        }

        const nextSuggestions = res.data.suggestions ?? [];
        setSuggestions(nextSuggestions);
        setSelectedUrls(new Set());
        setHasLoaded(true);
      } catch (err) {
        if (requestId !== requestIdRef.current) return;
        setDiscoverError(
          err instanceof ApiError ? err.message : 'جست‌وجوی منابع با خطا روبه‌رو شد. دوباره تلاش کن.'
        );
        setHasLoaded(true);
      } finally {
        if (requestId === requestIdRef.current) {
          setIsDiscovering(false);
        }
      }
    },
    [projectId, runDiscoverSources]
  );

  const runSearch = (customQuery?: string) => {
    const requestId = ++requestIdRef.current;
    setIsDiscovering(true);
    setDiscoverError(null);
    setAddError(null);
    setAddedFeedback(null);
    void fetchSuggestions(requestId, customQuery);
  };

  useEffect(() => {
    const requestId = ++requestIdRef.current;
    void fetchSuggestions(requestId);
    return () => {
      requestIdRef.current += 1;
    };
  }, [fetchSuggestions]);

  const isBusy = isDiscovering || isBulkAdding || quickAddingUrl !== null;

  const toggleSelect = (source: SuggestedSource) => {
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

  const selectAll = () => {
    const next = new Set<string>();
    for (const item of suggestions) {
      if (!item.alreadyAdded && !addedUrls.has(item.url)) {
        next.add(item.url);
      }
    }
    setSelectedUrls(next);
  };

  const clearSelection = () => {
    setSelectedUrls(new Set());
  };

  const handleQuickAdd = async (source: SuggestedSource) => {
    if (isBusy || source.alreadyAdded || addedUrls.has(source.url)) return;
    setAddError(null);
    setAddedFeedback(null);
    setQuickAddingUrl(source.url);

    try {
      await runAddSource({
        projectId,
        data: {
          kind: 'url',
          url: source.url,
          title: source.title,
          crawl: source.crawl
        }
      });

      setAddedUrls((prev) => new Set(prev).add(source.url));
      setSelectedUrls((prev) => {
        if (!prev.has(source.url)) return prev;
        const next = new Set(prev);
        next.delete(source.url);
        return next;
      });
      await invalidateProjectQueries();
      setAddedFeedback('منبع به پروژه اضافه شد و در حال خواندن است.');
    } catch (err) {
      setAddError(err instanceof ApiError ? err.message : 'افزودن منبع انجام نشد.');
    } finally {
      setQuickAddingUrl(null);
    }
  };

  const handleBulkAdd = async () => {
    const targets = suggestions.filter(
      (item) => selectedUrls.has(item.url) && !item.alreadyAdded && !addedUrls.has(item.url)
    );
    if (targets.length === 0 || isBusy) return;

    setAddError(null);
    setAddedFeedback(null);
    setIsBulkAdding(true);

    let addedCount = 0;
    const newlyAdded = new Set<string>();
    let firstError: string | null = null;

    try {
      for (const item of targets) {
        try {
          await runAddSource({
            projectId,
            data: {
              kind: 'url',
              url: item.url,
              title: item.title,
              crawl: item.crawl
            }
          });
          newlyAdded.add(item.url);
          addedCount += 1;
        } catch (err) {
          if (!firstError) {
            firstError = err instanceof ApiError ? err.message : 'افزودن برخی از منابع انجام نشد.';
          }
        }
      }

      if (newlyAdded.size > 0) {
        setAddedUrls((prev) => {
          const next = new Set(prev);
          for (const url of newlyAdded) next.add(url);
          return next;
        });
        setSelectedUrls((prev) => {
          const next = new Set(prev);
          for (const url of newlyAdded) next.delete(url);
          return next;
        });
        await invalidateProjectQueries();
        setAddedFeedback(
          addedCount === 1
            ? '۱ منبع به پروژه اضافه شد و در حال خواندن است.'
            : `${toFaNumber(addedCount)} منبع به پروژه اضافه شد و در حال خواندن هستند.`
        );
      }

      if (firstError) {
        setAddError(firstError);
      }
    } finally {
      setIsBulkAdding(false);
    }
  };

  const handleRefineSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (isBusy) return;
    runSearch(queryInput);
  };

  const selectedCount = suggestions.filter(
    (item) => selectedUrls.has(item.url) && !item.alreadyAdded && !addedUrls.has(item.url)
  ).length;

  return (
    <>
      <form onSubmit={handleRefineSubmit} className="flex flex-wrap items-center gap-2">
        <div className="relative min-w-0 flex-1">
          <Search className="pointer-events-none absolute top-1/2 right-3.5 size-4 -translate-y-1/2 text-ink-soft/70" />
          <input
            type="text"
            value={queryInput}
            onChange={(event) => setQueryInput(event.target.value)}
            disabled={isBusy}
            maxLength={1000}
            placeholder="جست‌وجوی دقیق‌تر (اختیاری) — مثلاً: آموزش عملی یا مستندات رسمی"
            aria-label="جست‌وجوی دقیق‌تر"
            className="h-11 w-full rounded-full border-2 border-line bg-paper/60 pr-10 pl-4 text-sm text-ink transition outline-none placeholder:text-ink-soft/60 focus:border-ink focus:bg-surface disabled:opacity-60"
          />
        </div>
        <Button type="submit" variant="outline" size="sm" isDisabled={isBusy} className="h-11 px-4">
          <RefreshCw className={isDiscovering ? 'size-3.5 animate-spin' : 'size-3.5'} />
          جست‌وجوی دوباره
        </Button>
      </form>

      {addedFeedback && (
        <div
          role="status"
          className="flex items-center gap-2 rounded-2xl border border-success/25 bg-success-soft px-4 py-3 text-sm font-semibold text-success"
        >
          <CheckCircle2 className="size-4 shrink-0" />
          <span>{addedFeedback}</span>
        </div>
      )}

      {addError && (
        <div
          role="alert"
          className="flex items-start gap-2 rounded-2xl border border-danger/20 bg-red-50 px-4 py-3 text-sm text-danger"
        >
          <AlertCircle className="mt-0.5 size-4 shrink-0" />
          <span>{addError}</span>
        </div>
      )}

      <div className="max-h-[46vh] overflow-y-auto pl-1">
        {isDiscovering ? (
          <div className="flex flex-col items-center gap-4 rounded-2xl border border-line bg-paper/50 px-6 py-10 text-center">
            <span className="grid size-12 place-items-center rounded-2xl bg-accent-soft text-accent">
              <Sparkles className="size-6 animate-pulse" />
            </span>
            <div className="flex flex-col gap-1">
              <p className="text-sm font-bold text-ink">در حال جست‌وجو و بررسی منابع معتبر…</p>
              <p className="text-xs text-ink-soft">
                لینک‌ها را بررسی می‌کنیم تا مطمئن شویم در دسترس و مناسب یادگیری هستند.
              </p>
            </div>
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
            className="flex flex-col items-center gap-3 rounded-2xl border border-danger/20 bg-red-50/70 px-6 py-8 text-center"
          >
            <AlertCircle className="size-6 text-danger" />
            <p className="text-sm font-semibold text-danger">{discoverError}</p>
            <Button type="button" variant="outline" size="sm" onPress={() => runSearch(queryInput)}>
              <RefreshCw className="size-3.5" />
              تلاش دوباره
            </Button>
          </div>
        ) : hasLoaded && suggestions.length === 0 ? (
          <div className="flex flex-col items-center gap-2 rounded-2xl border border-line bg-paper/50 px-6 py-10 text-center">
            <Compass className="size-6 text-ink-soft" />
            <p className="text-sm font-bold text-ink">منبع پیشنهادی تازه‌ای پیدا نشد</p>
            <p className="max-w-sm text-xs leading-relaxed text-ink-soft">
              می‌توانی عبارت دقیق‌تری در کادر بالا بنویسی و دوباره جست‌وجو کنی.
            </p>
          </div>
        ) : (
          <SuggestedSourcesList
            suggestions={suggestions}
            selectedUrls={selectedUrls}
            addedUrls={addedUrls}
            isDisabled={isBusy}
            onToggleSelect={toggleSelect}
            onSelectAll={selectAll}
            onClearSelection={clearSelection}
            onQuickAdd={(source) => void handleQuickAdd(source)}
            quickAddingUrl={quickAddingUrl}
          />
        )}
      </div>

      <div className="flex flex-wrap items-center justify-between gap-3 border-t border-line pt-4">
        <Button
          type="button"
          variant="ghost"
          size="md"
          isDisabled={isBulkAdding || quickAddingUrl !== null}
          onPress={onClose}
        >
          بستن
        </Button>

        <Button
          type="button"
          variant="primary"
          size="md"
          isDisabled={isBusy || selectedCount === 0}
          onPress={() => void handleBulkAdd()}
        >
          {isBulkAdding ? <Loader2 className="size-4 animate-spin" /> : <Plus className="size-4" />}
          {selectedCount > 0
            ? `افزودن منابع انتخاب‌شده (${toFaNumber(selectedCount)})`
            : 'افزودن منابع انتخاب‌شده'}
        </Button>
      </div>
    </>
  );
};

export const DiscoverSourcesDialog = ({
  projectId,
  isOpen,
  onOpenChange,
  projectGoal
}: DiscoverSourcesDialogProps) => (
  <Dialog
    isOpen={isOpen}
    onOpenChange={onOpenChange}
    title="پیشنهاد منابع معتبر"
    description={
      projectGoal ? (
        <>
          منابع پیشنهادی بر اساس هدف پروژه: «<BidiText>{projectGoal}</BidiText>»
        </>
      ) : (
        'منابع معتبر و بررسی‌شده برای این پروژه را انتخاب کن تا به منبع‌هایت اضافه شوند.'
      )
    }
    className="sm:max-w-2xl"
  >
    {isOpen && <DiscoverSourcesDialogBody projectId={projectId} onClose={() => onOpenChange(false)} />}
  </Dialog>
);
