import {Link} from '@tanstack/react-router';
import {LogOut} from 'lucide-react';

import {Button} from '@components/ui/Button';
import {APP_NAME} from '@constants/app';

type AppBarProps = {userName: string; onLogout: () => void; isLoggingOut?: boolean};

export const AppBar = ({userName, onLogout, isLoggingOut}: AppBarProps) => (
  <header className="border-b border-line bg-paper/80 backdrop-blur">
    <div className="mx-auto flex h-16 max-w-5xl items-center justify-between px-4">
      <Link to="/" className="text-xl font-black tracking-tight">
        {APP_NAME}
      </Link>
      <div className="flex items-center gap-3">
        <span className="text-sm text-ink-soft">{userName}</span>
        <Button variant="ghost" size="sm" onPress={onLogout} isDisabled={isLoggingOut} aria-label="خروج">
          <LogOut className="size-4" />
          خروج
        </Button>
      </div>
    </div>
  </header>
);
