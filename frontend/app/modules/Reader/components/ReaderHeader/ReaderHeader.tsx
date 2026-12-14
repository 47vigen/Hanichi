import {Link} from '@tanstack/react-router';
import {ArrowRight} from 'lucide-react';
import type {ReactNode} from 'react';

import {BidiText} from '@components/ui/BidiText';
import {AppBar} from '@components/widget/AppBar';

export type ReaderHeaderProps = {
  projectId: string;
  taskId?: string;
  title?: string;
  actions?: ReactNode;
};

export const ReaderHeader = ({projectId, taskId, title, actions}: ReaderHeaderProps) => (
  <AppBar
    containerClassName="max-w-[1500px] lg:px-10"
    back={
      taskId ? (
        <Link
          to="/tasks/$taskId"
          params={{taskId}}
          className="inline-flex shrink-0 items-center gap-1.5 text-sm font-semibold text-ink-soft transition hover:text-ink"
        >
          <ArrowRight className="size-4" />
          بازگشت به کار
        </Link>
      ) : (
        <Link
          to="/projects/$projectId"
          params={{projectId}}
          className="inline-flex shrink-0 items-center gap-1.5 text-sm font-semibold text-ink-soft transition hover:text-ink"
        >
          <ArrowRight className="size-4" />
          بازگشت به پروژه
        </Link>
      )
    }
    title={title ? <BidiText>{title}</BidiText> : undefined}
    actions={
      <>
        {taskId && (
          <Link
            to="/projects/$projectId"
            params={{projectId}}
            className="hidden text-xs font-semibold text-ink-soft transition hover:text-ink md:inline"
          >
            صفحه‌ی پروژه
          </Link>
        )}
        {actions}
      </>
    }
  />
);
