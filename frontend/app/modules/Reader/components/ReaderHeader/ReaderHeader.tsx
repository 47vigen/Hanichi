import {Link} from '@tanstack/react-router';
import {ArrowRight} from 'lucide-react';
import type {ReactNode} from 'react';

import type {ReaderSettings} from '@API/Proxy/types';

import {Logo} from '@components/ui/Logo';
import {APP_NAME} from '@constants/app';

import {ReaderSettingsPopover} from '../ReaderSettingsPopover';

export type ReaderHeaderProps = {
  projectId: string;
  taskId?: string;
  settings: ReaderSettings;
  onUpdateSettings: (patch: Partial<ReaderSettings>) => void;
  actions?: ReactNode;
};

export const ReaderHeader = ({projectId, taskId, settings, onUpdateSettings, actions}: ReaderHeaderProps) => (
  <header className="sticky top-0 z-20 border-b border-[var(--reader-line)] bg-[var(--reader-bg-translucent)] backdrop-blur">
    <div className="mx-auto flex h-14 w-full max-w-[1500px] items-center justify-between gap-4 px-4 sm:px-6 lg:px-10">
      <div className="flex min-w-0 items-center gap-2.5">
        <Link
          to="/"
          aria-label={APP_NAME}
          className="inline-flex shrink-0 rounded-full p-1 transition outline-none hover:opacity-80 focus-visible:ring-4 focus-visible:ring-[var(--reader-accent)]/30"
        >
          <Logo variant="mark" size="sm" aria-hidden="true" />
        </Link>
        <span aria-hidden="true" className="h-4 w-px shrink-0 bg-[var(--reader-line)]" />
        {taskId ? (
          <Link
            to="/tasks/$taskId"
            params={{taskId}}
            className="inline-flex shrink-0 items-center gap-1.5 text-sm font-semibold text-[var(--reader-muted)] transition hover:text-[var(--reader-text)]"
          >
            <ArrowRight className="size-4" />
            بازگشت به کار
          </Link>
        ) : (
          <Link
            to="/projects/$projectId"
            params={{projectId}}
            className="inline-flex shrink-0 items-center gap-1.5 text-sm font-semibold text-[var(--reader-muted)] transition hover:text-[var(--reader-text)]"
          >
            <ArrowRight className="size-4" />
            بازگشت به پروژه
          </Link>
        )}
      </div>

      <div className="flex shrink-0 items-center gap-2.5">
        {taskId && (
          <Link
            to="/projects/$projectId"
            params={{projectId}}
            className="hidden text-xs font-semibold text-[var(--reader-muted)] transition hover:text-[var(--reader-text)] sm:inline"
          >
            صفحه‌ی پروژه
          </Link>
        )}
        {actions}
        <ReaderSettingsPopover settings={settings} onUpdate={onUpdateSettings} />
      </div>
    </div>
  </header>
);
