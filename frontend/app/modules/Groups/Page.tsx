import {createFileRoute} from '@tanstack/react-router';
import {Clock, Compass, Plus, Users} from 'lucide-react';
import {useCallback, useMemo, useState} from 'react';
import {SelectionIndicator, Tab, TabList, TabPanel, Tabs} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import {GroupAccess, GroupCategory, GroupSort} from '@API/Proxy/types';
import {CreateTeamDialog} from '@Teams/components/CreateTeamDialog';

import {Button} from '@components/ui/Button';
import {HeaderBreadcrumb, PageHeader} from '@components/widget/AppBar';

import {ExploreGroupsTab, type ExploreFilters} from './components/ExploreGroupsTab';
import {MyGroupsTab} from './components/MyGroupsTab';
import {MyJoinRequestsTab} from './components/MyJoinRequestsTab';

type GroupsTabKey = 'explore' | 'mine' | 'requests';

type GroupsSearch = {
  tab?: GroupsTabKey;
  q?: string;
  category?: GroupCategory;
  sort?: GroupSort;
  access?: GroupAccess;
};

const VALID_TABS = new Set<string>(['explore', 'mine', 'requests']);
const VALID_CATEGORIES = new Set<string>(Object.values(GroupCategory));
const VALID_SORTS = new Set<string>(Object.values(GroupSort));
const VALID_ACCESS = new Set<string>(Object.values(GroupAccess));

export const Route = createFileRoute('/_protected/_page/groups')({
  validateSearch: (search: Record<string, unknown>): GroupsSearch => {
    const tab =
      typeof search.tab === 'string' && VALID_TABS.has(search.tab) ? (search.tab as GroupsTabKey) : undefined;
    const q = typeof search.q === 'string' && search.q.trim() ? search.q.trim().slice(0, 80) : undefined;
    const category =
      typeof search.category === 'string' && VALID_CATEGORIES.has(search.category)
        ? (search.category as GroupCategory)
        : undefined;
    const sort =
      typeof search.sort === 'string' && VALID_SORTS.has(search.sort)
        ? (search.sort as GroupSort)
        : undefined;
    const access =
      typeof search.access === 'string' && VALID_ACCESS.has(search.access)
        ? (search.access as GroupAccess)
        : undefined;

    return {tab, q, category, sort, access};
  },
  component: GroupsPage
});

const tabClasses = ({isSelected, isFocusVisible}: {isSelected: boolean; isFocusVisible: boolean}) =>
  cn(
    'relative isolate inline-flex h-9 shrink-0 cursor-pointer items-center gap-2 whitespace-nowrap rounded-full px-4 text-sm font-bold transition-colors duration-200 outline-none',
    isSelected ? 'text-paper' : 'text-ink-soft hover:text-ink',
    isFocusVisible && 'ring-4 ring-accent/30'
  );

function GroupsPage() {
  const search = Route.useSearch();
  const navigate = Route.useNavigate();
  const [isCreateOpen, setIsCreateOpen] = useState(false);

  const selectedTab: GroupsTabKey = search.tab ?? 'explore';

  const filters = useMemo<ExploreFilters>(
    () => ({
      q: search.q,
      category: search.category,
      sort: search.sort ?? 'popular',
      access: search.access
    }),
    [search.q, search.category, search.sort, search.access]
  );

  const handleFiltersChange = useCallback(
    (patch: Partial<ExploreFilters>) => {
      void navigate({
        replace: true,
        search: (prev) => {
          const next: GroupsSearch = {
            ...prev,
            ...patch
          };
          if (next.sort === 'popular') delete next.sort;
          if (!next.q) delete next.q;
          if (!next.category) delete next.category;
          if (!next.access) delete next.access;
          return next;
        }
      });
    },
    [navigate]
  );

  const handleTabChange = useCallback(
    (key: string) => {
      const nextTab = key as GroupsTabKey;
      void navigate({
        replace: true,
        search: (prev) => {
          const next: GroupsSearch = {...prev, tab: nextTab === 'explore' ? undefined : nextTab};
          return next;
        }
      });
    },
    [navigate]
  );

  const headerActions = useMemo(
    () => (
      <Button type="button" size="sm" onPress={() => setIsCreateOpen(true)}>
        <Plus className="size-4" aria-hidden="true" />
        ساخت گروه
      </Button>
    ),
    []
  );

  return (
    <>
      <PageHeader title={<HeaderBreadcrumb current="گروه‌ها" />} actions={headerActions} />

      <section className="flex flex-col gap-6">
        <Tabs
          selectedKey={selectedTab}
          onSelectionChange={(key) => handleTabChange(String(key))}
          className="flex flex-col gap-6"
        >
          <TabList
            aria-label="بخش‌های گروه‌ها"
            className="flex w-fit max-w-full flex-nowrap items-center gap-1 overflow-x-auto overscroll-x-contain rounded-full border border-line bg-surface p-1 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
          >
            <Tab id="explore" className={tabClasses}>
              <SelectionIndicator className="motion-tab-indicator" />
              <Compass className="size-4" aria-hidden="true" />
              کاوش
            </Tab>
            <Tab id="mine" className={tabClasses}>
              <SelectionIndicator className="motion-tab-indicator" />
              <Users className="size-4" aria-hidden="true" />
              گروه‌های من
            </Tab>
            <Tab id="requests" className={tabClasses}>
              <SelectionIndicator className="motion-tab-indicator" />
              <Clock className="size-4" aria-hidden="true" />
              درخواست‌های من
            </Tab>
          </TabList>

          <TabPanel id="explore" className="motion-fade outline-none">
            <ExploreGroupsTab filters={filters} onFiltersChange={handleFiltersChange} />
          </TabPanel>

          <TabPanel id="mine" className="motion-fade outline-none">
            <MyGroupsTab onCreateGroup={() => setIsCreateOpen(true)} />
          </TabPanel>

          <TabPanel id="requests" className="motion-fade outline-none">
            <MyJoinRequestsTab />
          </TabPanel>
        </Tabs>
      </section>

      <CreateTeamDialog isOpen={isCreateOpen} onOpenChange={setIsCreateOpen} />
    </>
  );
}
