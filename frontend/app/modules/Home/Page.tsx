import {createFileRoute, Link} from '@tanstack/react-router';
import {AlertCircle, BookOpen, FileStack, Plus, RefreshCw} from 'lucide-react';

import {useListProjects} from '@API/Proxy/endpoints/projects/projects';
import {GoalIntake} from '@Projects/components/GoalIntake';
import {PROJECT_STATUS_META} from '@Projects/utils/statusMeta';

import {Badge} from '@components/ui/Badge';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {useCurrentUser} from '@libs/Authentication';
import {formatRelativeTimeFa} from '@utils/date';
import {toFaNumber} from '@utils/number';

export const Route = createFileRoute('/_protected/_page/')({
  component: HomePage
});

/** «امروز» — the daily home view: inline goal intake when empty, project cards otherwise. */
function HomePage() {
  const user = useCurrentUser();
  const projectsQuery = useListProjects();

  const projects = projectsQuery.data?.status === 200 ? projectsQuery.data.data : [];

  return (
    <section className="flex flex-col gap-8">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <p className="text-ink-soft">سلام {user.name} 👋</p>
          <h1 className="mt-1 text-4xl font-black tracking-tight lg:text-5xl">امروز</h1>
        </div>

        {!projectsQuery.isPending && projects.length > 0 && (
          // Hidden on desktop: the sidebar has the same action.
          <Link
            to="/projects/new"
            className="inline-flex h-12 lg:hidden items-center justify-center gap-2 rounded-full bg-ink px-6 text-base font-bold text-paper transition outline-none hover:bg-ink/90 focus-visible:ring-4 focus-visible:ring-accent/30"
          >
            <Plus className="size-5" />
            یادگیری تازه
          </Link>
        )}
      </div>

      {projectsQuery.isPending && (
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
          {[0, 1, 2].map((item) => (
            <Card key={item} className="h-44 animate-pulse bg-surface/70" />
          ))}
        </div>
      )}

      {!projectsQuery.isPending && projectsQuery.error && (
        <Card className="flex flex-col items-start gap-4 p-6">
          <div className="flex items-center gap-2 text-danger">
            <AlertCircle className="size-5 shrink-0" />
            <h2 className="font-bold">دریافت پروژه‌ها انجام نشد</h2>
          </div>
          <p className="text-sm text-ink-soft">{projectsQuery.error.message}</p>
          <Button type="button" variant="outline" size="sm" onPress={() => void projectsQuery.refetch()}>
            <RefreshCw className="size-3.5" />
            تلاش دوباره
          </Button>
        </Card>
      )}

      {!projectsQuery.isPending && !projectsQuery.error && projects.length === 0 && (
        <GoalIntake className="max-w-4xl" />
      )}

      {!projectsQuery.isPending && !projectsQuery.error && projects.length > 0 && (
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
          {projects.map((project) => {
            const statusMeta = PROJECT_STATUS_META[project.status];
            return (
              <Link
                key={project.id}
                to="/projects/$projectId"
                params={{projectId: project.id}}
                className="group block rounded-card outline-none focus-visible:ring-4 focus-visible:ring-accent/30"
              >
                <Card className="flex h-full flex-col justify-between gap-5 transition group-hover:border-ink/30 group-hover:shadow-sm">
                  <div className="flex flex-col gap-2.5">
                    <div className="flex items-start justify-between gap-3">
                      <h2
                        dir="auto"
                        className="line-clamp-2 text-lg font-bold text-ink transition group-hover:text-accent"
                      >
                        {project.title}
                      </h2>
                      <Badge variant={statusMeta.variant}>{statusMeta.label}</Badge>
                    </div>
                    <p dir="auto" className="line-clamp-2 text-sm leading-relaxed text-ink-soft">
                      {project.goal}
                    </p>
                  </div>

                  <div className="flex flex-wrap items-center justify-between gap-3 border-t border-line/70 pt-3 text-xs text-ink-soft">
                    <div className="flex items-center gap-4">
                      <span className="inline-flex items-center gap-1.5">
                        <FileStack className="size-3.5" />
                        {toFaNumber(project.sourceCount)} منبع
                      </span>
                      <span className="inline-flex items-center gap-1.5">
                        <BookOpen className="size-3.5" />
                        {toFaNumber(project.documentCount)} سند
                      </span>
                    </div>
                    <time dateTime={project.updatedAt}>{formatRelativeTimeFa(project.updatedAt)}</time>
                  </div>
                </Card>
              </Link>
            );
          })}
        </div>
      )}
    </section>
  );
}
