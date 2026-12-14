import {Link} from '@tanstack/react-router';
import {LogOut, Settings} from 'lucide-react';

import {Button} from '@components/ui/Button';
import {APP_NAME} from '@constants/app';

type AppBarProps = {userName: string; onLogout: () => void; isLoggingOut?: boolean};

export const AppBar = ({userName, onLogout, isLoggingOut}: AppBarProps) => (
  <header className="border-b border-line bg-paper/80 backdrop-blur">
    <div className="mx-auto flex h-16 max-w-5xl items-center justify-between gap-2 px-4">
      <Link to="/" className="shrink-0 text-xl font-black tracking-tight">
        {APP_NAME}
      </Link>
      <div className="flex min-w-0 items-center gap-1.5 sm:gap-3">
        <span className="hidden max-w-36 truncate text-sm text-ink-soft sm:inline">{userName}</span>
        <Link
          to="/settings/models"
          aria-label="تنظیمات مدل‌های هوش مصنوعی"
          title="تنظیمات مدل‌ها"
          activeProps={{className: 'bg-ink/10 text-ink'}}
          className="inline-flex size-9 items-center justify-center rounded-full text-ink-soft transition outline-none hover:bg-ink/5 hover:text-ink focus-visible:ring-4 focus-visible:ring-accent/30"
        >
          <Settings className="size-4" />
        </Link>
        <Button variant="ghost" size="sm" onPress={onLogout} isDisabled={isLoggingOut} aria-label="خروج">
          <LogOut className="size-4" />
          <span className="hidden sm:inline">خروج</span>
        </Button>
      </div>
    </div>
  </header>
);
