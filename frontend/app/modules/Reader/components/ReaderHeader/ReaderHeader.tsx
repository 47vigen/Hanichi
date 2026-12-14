import {Link} from '@tanstack/react-router';
import type {ReactNode} from 'react';

import {BidiText} from '@components/ui/BidiText';
import {AppBar, HeaderBackLink} from '@components/widget/AppBar';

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
        <HeaderBackLink to="/tasks/$taskId" params={{taskId}} label="بازگشت به کار" />
      ) : (
        <HeaderBackLink to="/projects/$projectId" params={{projectId}} label="بازگشت به پروژه" />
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
