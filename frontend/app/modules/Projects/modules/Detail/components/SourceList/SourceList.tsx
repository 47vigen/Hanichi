import {useQueryClient} from '@tanstack/react-query';
import {
  AlertCircle,
  AlignRight,
  CheckCircle2,
  Clock,
  ExternalLink,
  FileText,
  Link2,
  Loader2,
  RefreshCw,
  Trash2
} from 'lucide-react';
import {useState} from 'react';

import {
  getGetProjectQueryKey,
  getListDocumentsQueryKey,
  getListProjectsQueryKey,
  useDeleteSource,
  useRetrySource
} from '@API/Proxy/endpoints/projects/projects';
import type {Source, SourceKind} from '@API/Proxy/types';
import {SOURCE_STATUS_META} from '@Projects/utils/statusMeta';

import {Badge} from '@components/ui/Badge';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Dialog} from '@components/ui/Dialog';
import {ProgressBar} from '@components/ui/ProgressBar';
import {ApiError} from '@libs/Http';
import {toFaNumber} from '@utils/number';

const KIND_ICON: Record<SourceKind, typeof Link2> = {
  url: Link2,
  pdf: FileText,
  text: AlignRight
};

export type SourceListProps = {
  projectId: string;
  sources: Source[];
};

export const SourceList = ({projectId, sources}: SourceListProps) => {
  const queryClient = useQueryClient();
  const [sourceToDelete, setSourceToDelete] = useState<Source | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);
  const [retryingId, setRetryingId] = useState<string | null>(null);

  const retrySource = useRetrySource();
  const deleteSource = useDeleteSource();

  const invalidateProjectData = async () => {
    await Promise.all([
      queryClient.invalidateQueries({queryKey: getGetProjectQueryKey(projectId)}),
      queryClient.invalidateQueries({queryKey: getListDocumentsQueryKey(projectId)}),
      queryClient.invalidateQueries({queryKey: getListProjectsQueryKey()})
    ]);
  };

  const handleRetry = async (sourceId: string) => {
    setActionError(null);
    setRetryingId(sourceId);
    try {
      await retrySource.mutateAsync({projectId, sourceId});
      await invalidateProjectData();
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
      await invalidateProjectData();
      setSourceToDelete(null);
    } catch (err) {
      setActionError(err instanceof ApiError ? err.message : 'حذف منبع انجام نشد.');
    }
  };

  if (sources.length === 0) {
    return (
      <Card className="p-6 text-center text-sm text-ink-soft">
        هنوز منبعی اضافه نشده است. از بخش زیر لینک، متن یا PDF اضافه کن.
      </Card>
    );
  }

  return (
    <div className="flex flex-col gap-3">
      {actionError && !sourceToDelete && (
        <div
          role="alert"
          className="flex items-start gap-2 rounded-2xl border border-danger/20 bg-red-50 px-4 py-3 text-sm text-danger"
        >
          <AlertCircle className="mt-0.5 size-4 shrink-0" />
          <span>{actionError}</span>
        </div>
      )}

      {sources.map((source) => {
        const KindIcon = KIND_ICON[source.kind];
        const statusMeta = SOURCE_STATUS_META[source.status];
        const isRetrying = retryingId === source.id && retrySource.isPending;

        return (
          <Card key={source.id} className="flex flex-col gap-3 p-4 sm:p-5">
            <div className="flex items-start justify-between gap-3">
              <div className="flex min-w-0 flex-1 items-start gap-3">
                <span className="mt-0.5 grid size-10 shrink-0 place-items-center rounded-xl bg-paper text-ink-soft">
                  <KindIcon className="size-5" />
                </span>

                <div className="flex min-w-0 flex-1 flex-col gap-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <h3 dir="auto" className="font-bold text-ink">
                      {source.title}
                    </h3>
                    <Badge variant={statusMeta.variant}>
                      {source.status === 'queued' && <Clock className="size-3" />}
                      {source.status === 'processing' && <Loader2 className="size-3 animate-spin" />}
                      {source.status === 'ready' && <CheckCircle2 className="size-3" />}
                      {source.status === 'failed' && <AlertCircle className="size-3" />}
                      {statusMeta.label}
                    </Badge>
                    {source.status === 'ready' && source.documentCount > 0 && (
                      <span className="text-xs font-semibold text-ink-soft">
                        {toFaNumber(source.documentCount)} سند
                      </span>
                    )}
                  </div>

                  {source.url && (
                    <a
                      href={source.url}
                      target="_blank"
                      rel="noopener noreferrer"
                      dir="ltr"
                      className="inline-flex max-w-full items-center gap-1 self-start text-xs text-ink-soft underline-offset-4 transition hover:text-accent hover:underline"
                    >
                      <span className="truncate">{source.url}</span>
                      <ExternalLink className="size-3 shrink-0" />
                    </a>
                  )}
                </div>
              </div>

              <button
                type="button"
                onClick={() => {
                  setActionError(null);
                  setSourceToDelete(source);
                }}
                aria-label={`حذف منبع ${source.title}`}
                className="grid size-8 shrink-0 cursor-pointer place-items-center rounded-full text-ink-soft transition outline-none hover:bg-red-50 hover:text-danger focus-visible:ring-4 focus-visible:ring-accent/30"
              >
                <Trash2 className="size-4" />
              </button>
            </div>

            {source.status === 'processing' && (
              <div className="flex flex-col gap-2 pt-1">
                {source.progress && <p className="text-xs font-medium text-ink-soft">{source.progress}</p>}
                <ProgressBar isIndeterminate size="xs" tone="accent" aria-label="در حال خواندن منبع" />
              </div>
            )}

            {source.status === 'failed' && (
              <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-danger/20 bg-red-50 px-3.5 py-2.5">
                <p className="text-xs leading-relaxed text-danger">
                  {source.error || 'خواندن این منبع با خطا روبه‌رو شد.'}
                </p>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  isDisabled={isRetrying}
                  onPress={() => void handleRetry(source.id)}
                >
                  <RefreshCw className={isRetrying ? 'size-3.5 animate-spin' : 'size-3.5'} />
                  تلاش دوباره
                </Button>
              </div>
            )}
          </Card>
        );
      })}

      <Dialog
        isOpen={sourceToDelete !== null}
        onOpenChange={(open) => {
          if (!open) setSourceToDelete(null);
        }}
        title="حذف منبع؟"
        description={
          sourceToDelete
            ? `منبع «${sourceToDelete.title}» و اسناد استخراج‌شده از آن حذف خواهند شد.`
            : undefined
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
    </div>
  );
};
