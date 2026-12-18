import {useQueryClient} from '@tanstack/react-query';
import {
  AlertCircle,
  AlignRight,
  CheckCircle2,
  ChevronDown,
  Clock,
  FileText,
  Link2,
  Loader2,
  Plus,
  RefreshCw,
  Sparkles,
  Trash2
} from 'lucide-react';
import {useState} from 'react';
import {Button as AriaButton, Disclosure, DisclosurePanel} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import {
  getGetProjectQueryKey,
  getListProjectsQueryKey,
  useDeleteSource,
  useRetrySource
} from '@API/Proxy/endpoints/projects/projects';
import type {Source, SourceKind} from '@API/Proxy/types';
import {DiscoverSourcesDialog} from '@Projects/components/SuggestedSources';
import {SOURCE_STATUS_META} from '@Projects/utils/statusMeta';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Dialog} from '@components/ui/Dialog';
import {ProgressBar} from '@components/ui/ProgressBar';
import {ApiError} from '@libs/Http';
import {toFaNumber} from '@utils/number';

import {AddSource} from '../AddSource';

const KIND_ICON: Record<SourceKind, typeof Link2> = {
  url: Link2,
  pdf: FileText,
  text: AlignRight
};

export type SourcesSidePanelProps = {
  projectId: string;
  projectGoal?: string;
  sources: Source[];
  hasProcessingSources: boolean;
};

/**
 * Secondary, collapsed-by-default side panel listing the project's sources
 * and tucking the add-source form inside a disclosure.
 */
export const SourcesSidePanel = ({
  projectId,
  projectGoal,
  sources,
  hasProcessingSources
}: SourcesSidePanelProps) => {
  const queryClient = useQueryClient();
  const [sourceToDelete, setSourceToDelete] = useState<Source | null>(null);
  const [discoverOpen, setDiscoverOpen] = useState(false);
  const [actionError, setActionError] = useState<string | null>(null);
  const [retryingId, setRetryingId] = useState<string | null>(null);

  const retrySource = useRetrySource();
  const deleteSource = useDeleteSource();

  const invalidate = async () => {
    await Promise.all([
      queryClient.invalidateQueries({queryKey: getGetProjectQueryKey(projectId)}),
      queryClient.invalidateQueries({queryKey: getListProjectsQueryKey()})
    ]);
  };

  const handleRetry = async (sourceId: string) => {
    setActionError(null);
    setRetryingId(sourceId);
    try {
      await retrySource.mutateAsync({projectId, sourceId});
      await invalidate();
    } catch (err) {
      setActionError(err instanceof ApiError ? err.message : 'تلاش دوباره انجام نشد.');
    } finally {
      setRetryingId(null);
    }
  };

  const handleDeleteConfirm = async () => {
    if (!sourceToDelete) return;
    setActionError(null);
    try {
      await deleteSource.mutateAsync({projectId, sourceId: sourceToDelete.id});
      await invalidate();
      setSourceToDelete(null);
    } catch (err) {
      setActionError(err instanceof ApiError ? err.message : 'حذف منبع انجام نشد.');
    }
  };

  return (
    <aside aria-label="منابع پروژه" className="min-w-0">
      <Disclosure className="rounded-card border border-line bg-surface/80">
        {({isExpanded}) => (
          <>
            <AriaButton
              slot="trigger"
              className="flex w-full cursor-pointer items-center justify-between gap-3 px-5 py-4 text-start transition outline-none hover:bg-paper/60 focus-visible:ring-4 focus-visible:ring-inset focus-visible:ring-accent/30"
            >
              <div className="flex items-center gap-2">
                <h2 className="text-sm font-bold text-ink">
                  منابع <span className="font-semibold text-ink-soft">({toFaNumber(sources.length)})</span>
                </h2>
                {hasProcessingSources && (
                  <Badge variant="accent">
                    <Loader2 className="size-3 animate-spin" />
                    در حال خواندن
                  </Badge>
                )}
              </div>
              <ChevronDown
                className={cn(
                  'size-4 text-ink-soft transition-transform duration-200',
                  isExpanded && 'rotate-180'
                )}
              />
            </AriaButton>

            <DisclosurePanel className="border-t border-line px-5 py-4">
              <div className="flex flex-col gap-4">
                {actionError && !sourceToDelete && (
                  <div
                    role="alert"
                    className="flex items-start gap-2 rounded-2xl border border-danger/20 bg-red-50 px-3.5 py-2.5 text-xs text-danger"
                  >
                    <AlertCircle className="mt-0.5 size-4 shrink-0" />
                    <span>{actionError}</span>
                  </div>
                )}

                {sources.length === 0 ? (
                  <p className="text-xs leading-relaxed text-ink-soft">
                    هنوز منبعی اضافه نشده است. می‌توانی لینک، متن یا فایل PDF به پروژه اضافه کنی.
                  </p>
                ) : (
                  <ul className="flex flex-col divide-y divide-line/60">
                    {sources.map((source) => {
                      const KindIcon = KIND_ICON[source.kind];
                      const statusMeta = SOURCE_STATUS_META[source.status];
                      const isRetrying = retryingId === source.id && retrySource.isPending;

                      return (
                        <li key={source.id} className="flex flex-col gap-2 py-3 first:pt-0 last:pb-0">
                          <div className="flex items-start justify-between gap-2">
                            <div className="flex min-w-0 flex-1 items-start gap-2.5">
                              <KindIcon className="mt-0.5 size-4 shrink-0 text-ink-soft" />
                              <div className="min-w-0 flex-1">
                                <p className="truncate text-sm font-semibold text-ink">
                                  <BidiText>{source.title}</BidiText>
                                </p>
                                <div className="mt-1 flex flex-wrap items-center gap-1.5">
                                  {source.role === 'roadmap' && <Badge variant="accent">نقشهٔ راه</Badge>}
                                  <Badge variant={statusMeta.variant}>
                                    {source.status === 'queued' && <Clock className="size-3" />}
                                    {source.status === 'processing' && (
                                      <Loader2 className="size-3 animate-spin" />
                                    )}
                                    {source.status === 'ready' && <CheckCircle2 className="size-3" />}
                                    {source.status === 'failed' && <AlertCircle className="size-3" />}
                                    {statusMeta.label}
                                  </Badge>
                                </div>
                              </div>
                            </div>

                            <button
                              type="button"
                              onClick={() => {
                                setActionError(null);
                                setSourceToDelete(source);
                              }}
                              aria-label={`حذف منبع ${source.title}`}
                              className="grid size-7 shrink-0 cursor-pointer place-items-center rounded-full text-ink-soft/70 transition outline-none hover:bg-red-50 hover:text-danger focus-visible:ring-4 focus-visible:ring-accent/30"
                            >
                              <Trash2 className="size-3.5" />
                            </button>
                          </div>

                          {source.status === 'processing' && (
                            <div className="flex flex-col gap-1.5">
                              {source.progress && (
                                <p className="text-xs text-ink-soft">
                                  <BidiText>{source.progress}</BidiText>
                                </p>
                              )}
                              <ProgressBar
                                isIndeterminate
                                size="xs"
                                tone="accent"
                                aria-label="در حال خواندن منبع"
                              />
                            </div>
                          )}

                          {source.status === 'failed' && (
                            <div className="flex flex-col items-start gap-2 rounded-xl bg-red-50/80 px-3 py-2 text-xs text-danger">
                              <p>
                                {source.error ? (
                                  <BidiText>{source.error}</BidiText>
                                ) : (
                                  'خواندن این منبع با خطا روبه‌رو شد.'
                                )}
                              </p>
                              <Button
                                type="button"
                                variant="outline"
                                size="sm"
                                isDisabled={isRetrying}
                                onPress={() => void handleRetry(source.id)}
                              >
                                <RefreshCw className={cn('size-3', isRetrying && 'animate-spin')} />
                                تلاش دوباره
                              </Button>
                            </div>
                          )}
                        </li>
                      );
                    })}
                  </ul>
                )}

                <Disclosure className="border-t border-line pt-3">
                  {({isExpanded: addOpen}) => (
                    <>
                      <div className="flex flex-wrap items-center gap-2">
                        <AriaButton
                          slot="trigger"
                          className="inline-flex flex-1 cursor-pointer items-center justify-center gap-1.5 rounded-full border border-line bg-paper/70 px-3.5 py-2 text-xs font-bold text-ink transition outline-none hover:border-ink/40 focus-visible:ring-4 focus-visible:ring-accent/30"
                        >
                          <Plus className={cn('size-3.5 transition-transform', addOpen && 'rotate-45')} />
                          {addOpen ? 'بستن فرم افزودن' : 'افزودن منبع تازه'}
                        </AriaButton>

                        <button
                          type="button"
                          onClick={() => setDiscoverOpen(true)}
                          className="inline-flex cursor-pointer items-center justify-center gap-1.5 rounded-full border border-accent/40 bg-accent-soft/40 px-3.5 py-2 text-xs font-bold text-accent transition outline-none hover:border-accent hover:bg-accent-soft/70 focus-visible:ring-4 focus-visible:ring-accent/30"
                        >
                          <Sparkles className="size-3.5" />
                          پیشنهاد منابع
                        </button>
                      </div>
                      <DisclosurePanel className="mt-3">
                        <AddSource projectId={projectId} flat />
                      </DisclosurePanel>
                    </>
                  )}
                </Disclosure>
              </div>
            </DisclosurePanel>
          </>
        )}
      </Disclosure>

      <Dialog
        isOpen={sourceToDelete !== null}
        onOpenChange={(open) => {
          if (!open) setSourceToDelete(null);
        }}
        title="حذف منبع؟"
        description={
          sourceToDelete ? (
            <>
              منبع «<BidiText>{sourceToDelete.title}</BidiText>» و محتوای استخراج‌شده از آن حذف خواهند شد.
            </>
          ) : undefined
        }
      >
        {actionError && (
          <div className="flex items-start gap-2 rounded-2xl border border-danger/20 bg-red-50 px-4 py-3 text-sm text-danger">
            <AlertCircle className="mt-0.5 size-4 shrink-0" />
            <span>{actionError}</span>
          </div>
        )}
        <div className="flex flex-wrap justify-end gap-2">
          <Button
            type="button"
            variant="ghost"
            size="md"
            isDisabled={deleteSource.isPending}
            onPress={() => setSourceToDelete(null)}
          >
            انصراف
          </Button>
          <Button
            type="button"
            size="md"
            isDisabled={deleteSource.isPending}
            onPress={() => void handleDeleteConfirm()}
            className="bg-danger text-white hover:bg-danger/90"
          >
            {deleteSource.isPending && <Loader2 className="size-4 animate-spin" />}
            حذف منبع
          </Button>
        </div>
      </Dialog>
      <DiscoverSourcesDialog
        projectId={projectId}
        projectGoal={projectGoal}
        isOpen={discoverOpen}
        onOpenChange={setDiscoverOpen}
      />
    </aside>
  );
};
