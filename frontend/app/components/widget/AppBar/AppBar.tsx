import {Link} from '@tanstack/react-router';
import {LogOut, Settings} from 'lucide-react';
import {cn} from 'tailwind-variants';

import {ReaderSettingsPopover} from '@Reader/components/ReaderSettingsPopover';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Logo} from '@components/ui/Logo';

type AppBarProps = {userName: string; onLogout: () => void; isLoggingOut?: boolean; className?: string};

export const AppBar = ({userName, onLogout, isLoggingOut, className}: AppBarProps) => (
  <header className={cn('sticky top-0 z-20 border-b border-line bg-paper/80 backdrop-blur', className)}>
    <div className="mx-auto flex h-16 max-w-7xl items-center justify-between gap-2 px-4 sm:px-6">
      <Link
        to="/"
        className="inline-flex shrink-0 rounded-xl py-1 transition outline-none hover:opacity-85 focus-visible:ring-4 focus-visible:ring-accent/30"
      >
        <Logo variant="full" size="sm" />
      </Link>
      <div className="flex min-w-0 items-center gap-1.5 sm:gap-3">
        <span className="hidden max-w-36 truncate text-sm text-ink-soft sm:inline">
          <BidiText>{userName}</BidiText>
        </span>
        <ReaderSettingsPopover placement="bottom end" triggerClassName="h-8 px-2.5 text-xs" />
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
