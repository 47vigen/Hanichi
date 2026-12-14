import {useInfiniteQuery} from '@tanstack/react-query';
import {AlertCircle, Compass, RefreshCw, Search, X} from 'lucide-react';
import {useEffect, useMemo, useState} from 'react';
import {cn} from 'tailwind-variants';

import {exploreGroups, useListGroupCategories} from '@API/Proxy/endpoints/groups/groups';
import type {GroupAccess, GroupCard, GroupCategory, GroupSort} from '@API/Proxy/types';

import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Chip} from '@components/ui/Chip';
import {toFaNumber} from '@utils/number';

import {
  GROUP_ACCESS_FILTER_OPTIONS,
  GROUP_CATEGORY_LABELS,
  GROUP_CATEGORY_ORDER,
  GROUP_SORT_OPTIONS
} from '../constants';
import {getGroupErrorMessage} from '../utils';
import {GroupExploreCard} from './GroupExploreCard';
import {RequestJoinDialog} from './RequestJoinDialog';

export type ExploreFilters = {
  q?: string;
  category?: GroupCategory;
  sort: GroupSort;
  access?: GroupAccess;
};

export type ExploreGroupsTabProps = {
  filters: ExploreFilters;
  onFiltersChange: (patch: Partial<ExploreFilters>) => void;
};

const PAGE_LIMIT = 18;

export const ExploreGroupsTab = ({filters, onFiltersChange}: ExploreGroupsTabProps) => {
  const [searchInput, setSearchInput] = useState(filters.q ?? '');
  const [syncedFilterQ, setSyncedFilterQ] = useState(filters.q);
  const [requestGroup, setRequestGroup] = useState<GroupCard | null>(null);

  if (syncedFilterQ !== filters.q) {
    setSyncedFilterQ(filters.q);
    setSearchInput(filters.q ?? '');
  }

  useEffect(() => {
    const trimmed = searchInput.trim();
    const current = (filters.q ?? '').trim();
    if (trimmed === current) return;

    const timer = window.setTimeout(() => {
      onFiltersChange({q: trimmed || undefined});
    }, 300);

    return () => window.clearTimeout(timer);
  }, [searchInput, filters.q, onFiltersChange]);

  const categoriesQuery = useListGroupCategories({query: {staleTime: 60_000}});
  const categoryCountMap = useMemo(() => {
    const map = new Map<GroupCategory, number>();
    if (categoriesQuery.data?.status === 200) {
      for (const item of categoriesQuery.data.data) {
        map.set(item.category, item.count);
      }
    }
    return map;
  }, [categoriesQuery.data]);

  const totalCategoryCount = useMemo(() => {
    let sum = 0;
    for (const count of categoryCountMap.values()) sum += count;
    return sum;
  }, [categoryCountMap]);

  const exploreQuery = useInfiniteQuery({
    queryKey: [
      '/api/groups/explore',
      {
        q: filters.q,
        category: filters.category,
        access: filters.access,
        sort: filters.sort
      }
    ],
    initialPageParam: undefined as string | undefined,
    queryFn: ({pageParam, signal}) =>
      exploreGroups(
        {
          q: filters.q,
          category: filters.category,
          access: filters.access,
          sort: filters.sort,
          cursor: pageParam,
          limit: PAGE_LIMIT
        },
        {signal}
      ),
    getNextPageParam: (lastPage) =>
      lastPage.status === 200 ? (lastPage.data.nextCursor ?? undefined) : undefined
  });

  const groups = useMemo(() => {
    const items: GroupCard[] = [];
    for (const page of exploreQuery.data?.pages ?? []) {
      if (page.status === 200) {
        items.push(...page.data.items);
      }
    }
    return items;
  }, [exploreQuery.data]);

  const hasActiveFilters = Boolean(filters.q || filters.category || filters.access);

  return (
    <div className="flex flex-col gap-5">
      {/* Search + sort + access filter bar */}
      <div className="flex flex-col gap-3 rounded-card border border-line bg-surface p-4">
        <div className="flex flex-col gap-3 lg:flex-row lg:items-center">
          {/* Search input */}
          <div className="relative flex-1">
            <Search
              className="pointer-events-none absolute start-3.5 top-1/2 size-4 -translate-y-1/2 text-ink-soft"
              aria-hidden="true"
            />
            <input
              type="search"
              value={searchInput}
              onChange={(event) => setSearchInput(event.target.value)}
              placeholder="نام، کد گروه یا @شناسه"
              aria-label="جستجوی گروه"
              maxLength={80}
              className="h-11 w-full rounded-2xl border-2 border-line bg-paper/60 ps-10 pe-10 text-sm text-ink transition outline-none placeholder:text-ink-soft/60 focus:border-ink focus:bg-surface"
            />
            {searchInput && (
              <button
                type="button"
                onClick={() => {
                  setSearchInput('');
                  onFiltersChange({q: undefined});
                }}
                aria-label="پاک کردن جستجو"
                className="absolute end-2.5 top-1/2 grid size-7 -translate-y-1/2 cursor-pointer place-items-center rounded-full text-ink-soft transition hover:bg-ink/5 hover:text-ink"
              >
                <X className="size-4" aria-hidden="true" />
              </button>
            )}
          </div>

          {/* Sort segmented control */}
          <div
            role="group"
            aria-label="مرتب‌سازی"
            className="flex w-fit max-w-full flex-nowrap items-center gap-1 overflow-x-auto rounded-full border border-line bg-paper/70 p-1 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden [&>*]:shrink-0 [&>*]:whitespace-nowrap"
          >
            {GROUP_SORT_OPTIONS.map((opt) => {
              const isSelected = filters.sort === opt.value;
              return (
                <button
                  key={opt.value}
                  type="button"
                  aria-pressed={isSelected}
                  onClick={() => onFiltersChange({sort: opt.value})}
                  className={cn(
                    'h-8 cursor-pointer rounded-full px-3 text-xs font-bold transition outline-none focus-visible:ring-2 focus-visible:ring-accent/40',
                    isSelected ? 'bg-ink text-paper shadow-xs' : 'text-ink-soft hover:text-ink'
                  )}
                >
                  {opt.label}
                </button>
              );
            })}
          </div>

          {/* Access filter */}
          <div
            role="group"
            aria-label="فیلتر دسترسی"
            className="flex w-fit max-w-full flex-nowrap items-center gap-1 overflow-x-auto rounded-full border border-line bg-paper/70 p-1 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden [&>*]:shrink-0 [&>*]:whitespace-nowrap"
          >
            {GROUP_ACCESS_FILTER_OPTIONS.map((opt) => {
              const currentAccess = filters.access ?? 'all';
              const isSelected = currentAccess === opt.value;
              return (
                <button
                  key={opt.value}
                  type="button"
                  aria-pressed={isSelected}
                  onClick={() =>
                    onFiltersChange({access: opt.value === 'all' ? undefined : (opt.value as GroupAccess)})
                  }
                  className={cn(
                    'h-8 cursor-pointer rounded-full px-3 text-xs font-bold transition outline-none focus-visible:ring-2 focus-visible:ring-accent/40',
                    isSelected ? 'bg-ink text-paper shadow-xs' : 'text-ink-soft hover:text-ink'
                  )}
                >
                  {opt.label}
                </button>
              );
            })}
          </div>
        </div>

        {/* Category chips */}
        <div
          role="group"
          aria-label="فیلتر دسته‌بندی"
          className="-mx-1 flex flex-nowrap items-center gap-1.5 overflow-x-auto px-1 pb-1 [scrollbar-width:none] sm:flex-wrap sm:overflow-visible [&::-webkit-scrollbar]:hidden [&>*]:shrink-0"
        >
          <Chip
            variant={!filters.category ? 'selected' : 'subtle'}
            onPress={() => onFiltersChange({category: undefined})}
            className="px-3 py-1 text-xs"
          >
            همه
            {totalCategoryCount > 0 && <span className="opacity-75">({toFaNumber(totalCategoryCount)})</span>}
          </Chip>

          {GROUP_CATEGORY_ORDER.map((category) => {
            const count = categoryCountMap.get(category);
            const isSelected = filters.category === category;
            return (
              <Chip
                key={category}
                variant={isSelected ? 'selected' : 'subtle'}
                onPress={() => onFiltersChange({category: isSelected ? undefined : category})}
                className="px-3 py-1 text-xs"
              >
                {GROUP_CATEGORY_LABELS[category]}
                {count != null && <span className="opacity-75">({toFaNumber(count)})</span>}
              </Chip>
            );
          })}
        </div>
      </div>

      {/* Results */}
      {exploreQuery.isPending ? (
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
          {[1, 2, 3, 4, 5, 6].map((i) => (
            <Card key={i} className="h-52 animate-pulse bg-surface/70" />
          ))}
        </div>
      ) : exploreQuery.error ? (
        <Card className="flex flex-col items-start gap-4 p-6">
          <div className="flex items-center gap-2 text-danger">
            <AlertCircle className="size-5 shrink-0" aria-hidden="true" />
            <p className="font-bold">دریافت فهرست گروه‌ها انجام نشد</p>
          </div>
          <p className="text-sm text-ink-soft">
            {getGroupErrorMessage(exploreQuery.error, 'خطایی هنگام بارگذاری گروه‌ها رخ داد.')}
          </p>
          <Button type="button" variant="outline" size="sm" onPress={() => void exploreQuery.refetch()}>
            <RefreshCw className="size-3.5" aria-hidden="true" />
            تلاش دوباره
          </Button>
        </Card>
      ) : groups.length === 0 ? (
        <Card className="flex flex-col items-center gap-4 px-6 py-14 text-center">
          <span className="grid size-14 place-items-center rounded-2xl bg-accent-soft text-accent">
            <Compass className="size-7" aria-hidden="true" />
          </span>
          <div className="flex max-w-md flex-col gap-1.5">
            <h2 className="text-lg font-black text-ink">
              {hasActiveFilters ? 'گروهی با این فیلترها پیدا نشد' : 'هنوز گروهی برای نمایش وجود ندارد'}
            </h2>
            <p className="text-sm leading-relaxed text-ink-soft">
              {hasActiveFilters
                ? 'عبارت جستجو یا دسته‌بندی را تغییر دهید تا گروه‌های بیشتری ببینید.'
                : 'اولین گروه یادگیری را بسازید و دیگران را هم همراه کنید.'}
            </p>
          </div>
          {hasActiveFilters && (
            <Button
              type="button"
              variant="outline"
              size="sm"
              onPress={() => {
                setSearchInput('');
                onFiltersChange({q: undefined, category: undefined, access: undefined});
              }}
            >
              پاک کردن فیلترها
            </Button>
          )}
        </Card>
      ) : (
        <>
          <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
            {groups.map((group, index) => (
              <GroupExploreCard key={group.id} group={group} index={index} onRequestJoin={setRequestGroup} />
            ))}
          </div>

          {exploreQuery.hasNextPage && (
            <div className="flex justify-center pt-2">
              <Button
                type="button"
                variant="outline"
                size="md"
                isPending={exploreQuery.isFetchingNextPage}
                onPress={() => void exploreQuery.fetchNextPage()}
              >
                بیشتر
              </Button>
            </div>
          )}
        </>
      )}

      <RequestJoinDialog group={requestGroup} onClose={() => setRequestGroup(null)} />
    </div>
  );
};
