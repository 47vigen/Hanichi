import {useQueryClient} from '@tanstack/react-query';
import {createFileRoute} from '@tanstack/react-router';
import {AlertCircle, Brain, Loader2, Plus, RefreshCw, Sparkles} from 'lucide-react';
import {useMemo, useState} from 'react';
import {cn} from 'tailwind-variants';

import {
  getGetLearnerMemoryQueryKey,
  useGetLearnerMemory,
  useRefreshLearnerMemory,
  useUpdateMemoryItem
} from '@API/Proxy/endpoints/learner/learner';
import {useListProjects} from '@API/Proxy/endpoints/projects/projects';
import type {MemoryItem, MemoryItemKind} from '@API/Proxy/types';
import {MarkdownContent} from '@Reader/components/MarkdownContent';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {PageTitle} from '@components/ui/PageTitle';
import {PageHeader} from '@components/widget/AppBar';
import {formatRelativeTimeFa} from '@utils/date';
import {toFaNumber} from '@utils/number';

import {AddMemoryItemDialog} from './components/AddMemoryItemDialog';
import {AskMemorySection} from './components/AskMemorySection';
import {DeleteMemoryItemDialog} from './components/DeleteMemoryItemDialog';
import {LearnerCardSection} from './components/LearnerCardSection';
import {LearnerErrorAlert} from './components/LearnerErrorAlert';
import {MemoryItemRow} from './components/MemoryItemRow';
import {ReflectionsListSection} from './components/ReflectionsListSection';
import {StudyPatternTiles} from './components/StudyPatternTiles';
import {MEMORY_ITEM_KIND_META, MEMORY_ITEM_KIND_ORDER} from './constants';

export const Route = createFileRoute('/_protected/_page/memory')({
  component: MemoryPage
});

function MemoryPage() {
  const queryClient = useQueryClient();
  const [isAddOpen, setIsAddOpen] = useState(false);
  const [deletingItem, setDeletingItem] = useState<MemoryItem | null>(null);
  const [updatingItemId, setUpdatingItemId] = useState<string | null>(null);

  const memoryQuery = useGetLearnerMemory({
    query: {
      refetchInterval: (query) => {
        const res = query.state.data;
        if (res?.status !== 200) return false;
        return res.data.status === 'updating' ? 2500 : false;
      }
    }
  });

  const projectsQuery = useListProjects();
  const projects = useMemo(
    () => (projectsQuery.data?.status === 200 ? projectsQuery.data.data : []),
    [projectsQuery.data]
  );

  const refreshMutation = useRefreshLearnerMemory({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 202) {
          queryClient.setQueryData(getGetLearnerMemoryQueryKey(), {
            status: 200 as const,
            data: res.data,
            headers: res.headers
          });
        }
      }
    }
  });

  const updateItemMutation = useUpdateMemoryItem();

  const memory = memoryQuery.data?.status === 200 ? memoryQuery.data.data : undefined;
  const isUpdating = memory?.status === 'updating' || refreshMutation.isPending;

  const groupedItems = useMemo(() => {
    if (!memory) return [];
    const byKind = new Map<MemoryItemKind, MemoryItem[]>();
    for (const kind of MEMORY_ITEM_KIND_ORDER) {
      byKind.set(kind, []);
    }
    for (const item of memory.items) {
      const list = byKind.get(item.kind);
      if (list) list.push(item);
    }
    return MEMORY_ITEM_KIND_ORDER.map((kind) => ({
      kind,
      meta: MEMORY_ITEM_KIND_META[kind],
      items: byKind.get(kind) ?? []
    })).filter((group) => group.items.length > 0);
  }, [memory]);

  const handleTogglePin = async (item: MemoryItem) => {
    setUpdatingItemId(item.id);
    try {
      await updateItemMutation.mutateAsync({
        itemId: item.id,
        data: {pinned: !item.pinned}
      });
      await queryClient.invalidateQueries({queryKey: getGetLearnerMemoryQueryKey()});
    } finally {
      setUpdatingItemId((prev) => (prev === item.id ? null : prev));
    }
  };

  const handleSaveEdit = async (item: MemoryItem, next: {kind: MemoryItemKind; text: string}) => {
    setUpdatingItemId(item.id);
    try {
      await updateItemMutation.mutateAsync({
        itemId: item.id,
        data: {kind: next.kind, text: next.text}
      });
      await queryClient.invalidateQueries({queryKey: getGetLearnerMemoryQueryKey()});
    } finally {
      setUpdatingItemId((prev) => (prev === item.id ? null : prev));
    }
  };

  const isEmpty =
    Boolean(memory) && memory?.status === 'empty' && memory.items.length === 0 && !memory.summary?.trim();

  const refreshedRelative = memory?.refreshedAt ? formatRelativeTimeFa(memory.refreshedAt) : null;
  const consolidatedRelative = memory?.consolidatedAt ? formatRelativeTimeFa(memory.consolidatedAt) : null;

  return (
    <section className="flex flex-col gap-7 lg:gap-8">
      <PageHeader title="حافظه‌ی من" />

      <PageTitle
        title="حافظه‌ی من"
        subtitle={
          <span className="inline-flex flex-wrap items-center gap-x-2 gap-y-1">
            <span>شناختی که هنی از سبک یادگیری، نقطه‌های قوت و هدف‌های تو دارد.</span>
            {memory && memory.version > 0 && (
              <>
                <span aria-hidden="true" className="text-ink-soft/40">
                  ·
                </span>
                <span className="font-semibold text-ink">نسخه‌ی {toFaNumber(memory.version)}</span>
              </>
            )}
            {refreshedRelative && (
              <>
                <span aria-hidden="true" className="text-ink-soft/40">
                  ·
                </span>
                <span>آخرین به‌روزرسانی: {refreshedRelative}</span>
              </>
            )}
            {consolidatedRelative && (
              <>
                <span aria-hidden="true" className="text-ink-soft/40">
                  ·
                </span>
                <span>آخرین مرتب‌سازی خودکار: {consolidatedRelative}</span>
              </>
            )}
          </span>
        }
        actions={
          <>
            <Button
              type="button"
              variant="outline"
              size="sm"
              isDisabled={isUpdating}
              onPress={() => {
                refreshMutation.reset();
                refreshMutation.mutate();
              }}
            >
              {isUpdating ? <Loader2 className="size-4 animate-spin" /> : <Sparkles className="size-4" />}
              {isUpdating ? 'در حال به‌روزرسانی…' : 'به‌روزرسانی با AI'}
            </Button>

            <Button type="button" variant="primary" size="sm" onPress={() => setIsAddOpen(true)}>
              <Plus className="size-4" />
              افزودن نکته
            </Button>
          </>
        }
      />

      {refreshMutation.error && <LearnerErrorAlert error={refreshMutation.error} />}
      {updateItemMutation.error && <LearnerErrorAlert error={updateItemMutation.error} />}

      {memoryQuery.isPending && (
        <div className="flex flex-col gap-6">
          <Card className="h-36 animate-pulse bg-surface/70" />
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
            <Card className="h-24 animate-pulse bg-surface/70" />
            <Card className="h-24 animate-pulse bg-surface/70" />
            <Card className="h-24 animate-pulse bg-surface/70" />
            <Card className="h-24 animate-pulse bg-surface/70" />
          </div>
          <Card className="h-48 animate-pulse bg-surface/70" />
        </div>
      )}

      {!memoryQuery.isPending && memoryQuery.error && (
        <Card className="flex flex-col items-start gap-4 p-6">
          <div className="flex items-center gap-2 text-danger">
            <AlertCircle className="size-5 shrink-0" />
            <h2 className="font-bold">دریافت حافظه انجام نشد</h2>
          </div>
          <p className="text-sm text-ink-soft">{memoryQuery.error.message}</p>
          <Button type="button" variant="outline" size="sm" onPress={() => void memoryQuery.refetch()}>
            <RefreshCw className="size-3.5" />
            تلاش دوباره
          </Button>
        </Card>
      )}

      {!memoryQuery.isPending && !memoryQuery.error && memory && (
        <div className="flex flex-col gap-7">
          {memory.status === 'updating' && (
            <Card className="flex items-center gap-3 border-accent/30 bg-accent-soft/30 p-4 text-sm text-ink">
              <Loader2 className="size-4 shrink-0 animate-spin text-accent" />
              <span>هنی در حال بازخوانی فعالیت‌های اخیر و به‌روزرسانی حافظه‌ی توست…</span>
            </Card>
          )}

          {memory.status === 'failed' && (
            <Card className="flex flex-wrap items-center justify-between gap-3 border-danger/30 bg-danger-soft/50 p-4 text-sm text-danger">
              <div className="flex items-center gap-2">
                <AlertCircle className="size-4 shrink-0" />
                <span>
                  {memory.error?.trim() ? (
                    <BidiText>{memory.error.trim()}</BidiText>
                  ) : (
                    'آخرین به‌روزرسانی حافظه با خطا روبه‌رو شد.'
                  )}
                </span>
              </div>
              <Button
                type="button"
                variant="outline"
                size="sm"
                isDisabled={isUpdating}
                onPress={() => refreshMutation.mutate()}
              >
                <RefreshCw className={cn('size-3.5', isUpdating && 'animate-spin')} />
                تلاش دوباره
              </Button>
            </Card>
          )}

          <LearnerCardSection card={memory.card} />

          <AskMemorySection />

          {isEmpty ? (
            <Card className="flex flex-col items-start gap-4 p-6 sm:p-8">
              <span className="grid size-12 place-items-center rounded-2xl bg-accent-soft text-accent">
                <Brain className="size-6" aria-hidden="true" />
              </span>
              <div className="flex flex-col gap-1.5">
                <h2 className="text-xl font-black text-ink">حافظه‌ی تو هنوز خالی است</h2>
                <p className="max-w-prose text-sm leading-relaxed text-ink-soft">
                  هرچه بیشتر درس بخوانی، تمرین حل کنی و بازتاب روزانه بنویسی، هنی به‌تدریج سبک یادگیری، نقطه‌های
                  قوت و ضعف و عادت‌هایت را اینجا جمع می‌کند و در همه‌ی پاسخ‌ها، درس‌ها و برنامه‌ریزی‌ها از آن استفاده
                  می‌کند.
                </p>
              </div>
              <div className="flex flex-wrap items-center gap-2.5 pt-1">
                <Button type="button" variant="primary" size="sm" onPress={() => setIsAddOpen(true)}>
                  <Plus className="size-4" />
                  اولین نکته را اضافه کن
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  isDisabled={isUpdating}
                  onPress={() => refreshMutation.mutate()}
                >
                  <Sparkles className="size-4" />
                  به‌روزرسانی با AI
                </Button>
              </div>
            </Card>
          ) : (
            <>
              {/* AI portrait summary */}
              {memory.summary?.trim() && (
                <Card className="flex flex-col gap-3 p-6 sm:p-7">
                  <div className="flex items-center justify-between gap-2">
                    <div className="flex items-center gap-2">
                      <Brain className="size-4 text-accent" aria-hidden="true" />
                      <h2 className="text-base font-black text-ink">تصویر کلی هنی از تو</h2>
                    </div>
                    <Badge variant="neutral">تولیدشده با AI</Badge>
                  </div>
                  <div className="text-sm leading-relaxed text-ink [&>*:first-child]:mt-0 [&>*:last-child]:mb-0">
                    <MarkdownContent content={memory.summary} />
                  </div>
                </Card>
              )}

              {/* Study pattern tiles */}
              <StudyPatternTiles pattern={memory.studyPattern} />

              {/* Grouped memory items */}
              <div className="flex flex-col gap-6">
                {groupedItems.length > 0 ? (
                  groupedItems.map((group) => (
                    <section
                      key={group.kind}
                      aria-label={group.meta.pluralLabel}
                      className="flex flex-col gap-3"
                    >
                      <div className="flex items-baseline justify-between gap-2">
                        <div className="flex items-center gap-2">
                          <h2 className="text-base font-black text-ink">{group.meta.pluralLabel}</h2>
                          <span className="text-xs font-semibold text-ink-soft">
                            ({toFaNumber(group.items.length)})
                          </span>
                        </div>
                      </div>

                      <Card className="divide-y divide-line/60 p-0">
                        {group.items.map((item) => (
                          <MemoryItemRow
                            key={item.id}
                            item={item}
                            isUpdating={updatingItemId === item.id}
                            onTogglePin={(target) => void handleTogglePin(target)}
                            onSaveEdit={handleSaveEdit}
                            onRequestDelete={setDeletingItem}
                          />
                        ))}
                      </Card>
                    </section>
                  ))
                ) : (
                  <Card className="flex flex-col items-start gap-3 p-6">
                    <p className="text-sm font-semibold text-ink">هنوز نکته‌ای ثبت نشده است</p>
                    <p className="text-sm text-ink-soft">
                      می‌توانی خودت نکته‌ای اضافه کنی یا از هنی بخواهی بر اساس فعالیت‌هایت حافظه را به‌روز کند.
                    </p>
                    <Button type="button" variant="outline" size="sm" onPress={() => setIsAddOpen(true)}>
                      <Plus className="size-4" />
                      افزودن نکته
                    </Button>
                  </Card>
                )}
              </div>
            </>
          )}

          {/* Recent reflections */}
          <ReflectionsListSection />
        </div>
      )}

      <AddMemoryItemDialog isOpen={isAddOpen} onOpenChange={setIsAddOpen} projects={projects} />
      <DeleteMemoryItemDialog item={deletingItem} onClose={() => setDeletingItem(null)} />
    </section>
  );
}
