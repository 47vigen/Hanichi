import {Link} from '@tanstack/react-router';
import {BarChart3, CalendarCheck, Layers, Plus, Settings} from 'lucide-react';
import {cn} from 'tailwind-variants';

import {useListProjects} from '@API/Proxy/endpoints/projects/projects';
import {ENTRY_COPY} from '@Practice/constants';

import {BidiText} from '@components/ui/BidiText';
import {Logo} from '@components/ui/Logo';

type SidebarProps = {className?: string};

const navItem =
  'flex h-10 items-center gap-2.5 rounded-xl px-3 text-sm font-semibold text-ink-soft transition outline-none hover:bg-ink/5 hover:text-ink focus-visible:ring-4 focus-visible:ring-accent/30';
const navItemActive = 'bg-ink/[0.07] text-ink';

/** Desktop navigation: app name, main sections, and the learner's projects. */
export const Sidebar = ({className}: SidebarProps) => {
  const projectsQuery = useListProjects();
  const projects = projectsQuery.data?.status === 200 ? projectsQuery.data.data : [];

  return (
    <aside
      className={cn('flex h-dvh flex-col gap-6 border-e border-line bg-surface/60 px-4 py-6', className)}
    >
      <Link
        to="/"
        className="inline-flex w-fit rounded-xl px-3 py-1 transition outline-none hover:opacity-85 focus-visible:ring-4 focus-visible:ring-accent/30"
      >
        <Logo variant="full" size="md" />
      </Link>

      <Link
        to="/projects/new"
        className="inline-flex h-11 items-center justify-center gap-2 rounded-full bg-ink px-4 text-sm font-bold text-paper transition outline-none hover:bg-ink/90 focus-visible:ring-4 focus-visible:ring-accent/30"
      >
        <Plus className="size-4" />
        یادگیری تازه
      </Link>

      <nav className="flex flex-col gap-1" aria-label="بخش‌ها">
        <Link
          to="/"
          activeOptions={{exact: true}}
          activeProps={{className: navItemActive}}
          className={navItem}
        >
          <CalendarCheck className="size-4" />
          امروز
        </Link>
        <Link to="/review" activeProps={{className: navItemActive}} className={navItem}>
          <Layers className="size-4" />
          {ENTRY_COPY.sidebarCardsLabel}
        </Link>
        <Link to="/progress" activeProps={{className: navItemActive}} className={navItem}>
          <BarChart3 className="size-4" />
          پیشرفت
        </Link>
        <Link to="/settings" activeProps={{className: navItemActive}} className={navItem}>
          <Settings className="size-4" />
          تنظیمات
        </Link>
      </nav>

      {projects.length > 0 && (
        <nav className="-mx-1 flex min-h-0 flex-1 flex-col gap-1 overflow-y-auto px-1" aria-label="پروژه‌ها">
          <p className="px-3 pb-1 text-xs font-bold text-ink-soft/80">پروژه‌ها</p>
          {projects.map((project) => (
            <Link
              key={project.id}
              to="/projects/$projectId"
              params={{projectId: project.id}}
              activeProps={{className: navItemActive}}
              className={cn(navItem, 'h-9 font-medium')}
            >
              <span className="truncate">
                <BidiText>{project.title}</BidiText>
              </span>
            </Link>
          ))}
        </nav>
      )}
    </aside>
  );
};
