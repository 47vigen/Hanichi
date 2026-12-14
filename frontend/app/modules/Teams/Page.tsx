import {createFileRoute} from '@tanstack/react-router';
import {Plus} from 'lucide-react';
import {useMemo, useState} from 'react';

import {MyGroupsTab} from '@Groups/components/MyGroupsTab';

import {Button} from '@components/ui/Button';
import {HeaderBreadcrumb, PageHeader} from '@components/widget/AppBar';

import {CreateTeamDialog} from './components/CreateTeamDialog';

export const Route = createFileRoute('/_protected/_page/teams')({
  component: TeamsPage
});

function TeamsPage() {
  const [isCreateOpen, setIsCreateOpen] = useState(false);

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
      <PageHeader title={<HeaderBreadcrumb current="گروه‌های من" />} actions={headerActions} />

      <section className="flex flex-col gap-6">
        <MyGroupsTab onCreateGroup={() => setIsCreateOpen(true)} />
      </section>

      <CreateTeamDialog isOpen={isCreateOpen} onOpenChange={setIsCreateOpen} />
    </>
  );
}
