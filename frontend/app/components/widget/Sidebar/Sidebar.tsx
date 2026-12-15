import {useQueryClient} from '@tanstack/react-query';
import {Link} from '@tanstack/react-router';
import {
  BarChart3,
  Brain,
  CalendarCheck,
  Layers,
  MessageCircle,
  Pin,
  PinOff,
  Plus,
  Settings,
  LifeBuoy,
  Users
} from 'lucide-react';
import {type MouseEvent, useMemo, useState} from 'react';
import {cn} from 'tailwind-variants';

import {
  getGetProjectQueryKey,
  getListProjectsQueryKey,
  useListProjects,
  useUpdateProject
} from '@API/Proxy/endpoints/projects/projects';
import type {ProjectSummary} from '@API/Proxy/types';
import {formatUnreadBadge, useUnreadCountsLive} from '@Notifications/index';
import {ENTRY_COPY} from '@Practice/constants';

import {BidiText} from '@components/ui/BidiText';
import {Logo} from '@components/ui/Logo';
import {SUPPORT_TELEGRAM_URL} from '@constants/app';

type SidebarProps = {className?: string};

const navItem =
  'flex h-10 items-center gap-2.5 rounded-xl px-3 text-sm font-semibold text-ink-soft transition-colors duration-150 outline-none hover:bg-ink/5 hover:text-ink focus-visible:ring-4 focus-visible:ring-accent/30';
const navItemActive = 'bg-ink/[0.07] text-ink';

/** Desktop navigation: app name, main sections, and the learner's projects. */
export const Sidebar = ({className}: SidebarProps) => {
  const queryClient = useQueryClient();
  const projectsQuery = useListProjects();
  const updateProject = useUpdateProject();
  const {chat: unreadChat} = useUnreadCountsLive();
  const [pendingProjectId, setPendingProjectId] = useState<string | null>(null);

  const projects = useMemo(
    () => (projectsQuery.data?.status === 200 ? projectsQuery.data.data : []),
    [projectsQuery.data]
  );

  const {pinnedProjects, unpinnedProjects} = useMemo(() => {
    const pinned: ProjectSummary[] = [];
    const unpinned: ProjectSummary[] = [];
    for (const project of projects) {
      if (project.pinned) {
        pinned.push(project);
      } else {
        unpinned.push(project);
      }
    }
    return {pinnedProjects: pinned, unpinnedProjects: unpinned};
  }, [projects]);

  const handleTogglePin = async (event: MouseEvent<HTMLButtonElement>, project: ProjectSummary) => {
    event.preventDefault();
    event.stopPropagation();
    if (pendingProjectId === project.id) return;

    const nextPinned = !project.pinned;
    setPendingProjectId(project.id);
    try {
      await updateProject.mutateAsync({projectId: project.id, data: {pinned: nextPinned}});
      await Promise.all([
        queryClient.invalidateQueries({queryKey: getListProjectsQueryKey()}),
        queryClient.invalidateQueries({queryKey: getGetProjectQueryKey(project.id)})
      ]);
    } finally {
      setPendingProjectId((current) => (current === project.id ? null : current));
    }
  };

  const renderProjectRow = (project: ProjectSummary) => {
    const isPinPending = pendingProjectId === project.id;
    return (
      <div key={project.id} className="group relative flex items-center">
        <Link
          to="/projects/$projectId"
          params={{projectId: project.id}}
          activeProps={{className: navItemActive}}
          className={cn(navItem, 'h-9 min-w-0 flex-1 pe-9 font-medium')}
        >
          <span className="truncate">
            <BidiText>{project.title}</BidiText>
          </span>
        </Link>

        <button
          type="button"
          disabled={isPinPending}
          onClick={(event) => void handleTogglePin(event, project)}
          aria-label={project.pinned ? 'برداشتن پین' : 'پین کردن پروژه'}
          title={project.pinned ? 'برداشتن پین' : 'پین کردن پروژه'}
          className={cn(
            'group/pin absolute end-1.5 grid size-7 cursor-pointer place-items-center rounded-lg transition outline-none hover:bg-ink/8 focus-visible:ring-2 focus-visible:ring-accent/40 disabled:cursor-not-allowed disabled:opacity-40',
            project.pinned
              ? 'text-accent opacity-100'
              : 'text-ink-soft opacity-0 group-hover:opacity-100 group-focus-within:opacity-100 focus-visible:opacity-100 hover:text-ink'
          )}
        >
          {project.pinned ? (
            <>
              <Pin className="size-3.5 fill-current group-hover/pin:hidden" />
              <PinOff className="hidden size-3.5 group-hover/pin:block" />
            </>
          ) : (
            <Pin className="size-3.5" />
          )}
        </button>
      </div>
    );
  };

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
        <Link to="/memory" activeProps={{className: navItemActive}} className={navItem}>
          <Brain className="size-4" />
          حافظه‌ی من
        </Link>
        <Link to="/groups" activeProps={{className: navItemActive}} className={navItem}>
          <Users className="size-4" />
          گروه‌ها
        </Link>
        <Link to="/chat" activeProps={{className: navItemActive}} className={cn(navItem, 'justify-between')}>
          <span className="flex items-center gap-2.5">
            <MessageCircle className="size-4" />
            پیام‌ها
          </span>
          {unreadChat > 0 && (
            <span className="inline-flex h-5 min-w-5 items-center justify-center rounded-full bg-accent px-1.5 text-[11px] font-black text-on-accent">
              {formatUnreadBadge(unreadChat)}
            </span>
          )}
        </Link>
        <Link to="/settings" activeProps={{className: navItemActive}} className={navItem}>
          <Settings className="size-4" />
          تنظیمات
        </Link>
        <a href={SUPPORT_TELEGRAM_URL} target="_blank" rel="noreferrer" className={navItem}>
          <LifeBuoy className="size-4" />
          پشتیبانی
        </a>
      </nav>

      {projects.length > 0 && (
        <nav className="-mx-1 flex min-h-0 flex-1 flex-col gap-1 overflow-y-auto px-1" aria-label="پروژه‌ها">
          <p className="px-3 pb-1 text-xs font-bold text-ink-soft/80">پروژه‌ها</p>
          {pinnedProjects.map(renderProjectRow)}
          {pinnedProjects.length > 0 && unpinnedProjects.length > 0 && (
            <div role="separator" className="mx-3 my-1 border-t border-line/70" />
          )}
          {unpinnedProjects.map(renderProjectRow)}
        </nav>
      )}
    </aside>
  );
};
