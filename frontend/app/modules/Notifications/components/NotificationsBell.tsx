import {Bell} from 'lucide-react';
import {Button as AriaButton, Dialog, DialogTrigger, Popover} from 'react-aria-components';

import {toFaNumber} from '@utils/number';

import {useUnreadCountsLive} from '../hooks/useUnreadCountsLive';
import {formatUnreadBadge} from '../utils';
import {NotificationsPanel} from './NotificationsPanel';

export const NotificationsBell = () => {
  const {notifications} = useUnreadCountsLive();

  return (
    <DialogTrigger>
      <AriaButton
        type="button"
        aria-label={notifications > 0 ? `اعلان‌ها (${toFaNumber(notifications)} خوانده‌نشده)` : 'اعلان‌ها'}
        className="relative inline-flex size-9 shrink-0 cursor-pointer items-center justify-center rounded-full border border-line bg-surface text-ink transition-[border-color,transform] outline-none pressed:scale-95 hover:border-ink/40 focus-visible:ring-4 focus-visible:ring-accent/30"
      >
        <Bell className="size-4" aria-hidden="true" />
        {notifications > 0 && (
          <span
            key={notifications}
            aria-hidden="true"
            className="motion-badge-pop absolute -end-1 -top-1 inline-flex h-4.5 min-w-4.5 items-center justify-center rounded-full bg-accent px-1 text-[10px] font-black text-on-accent ring-2 ring-paper"
          >
            {formatUnreadBadge(notifications)}
          </span>
        )}
      </AriaButton>

      <Popover
        placement="bottom end"
        offset={8}
        className="motion-popover z-50 w-[min(22rem,calc(100vw-2rem))] overflow-hidden rounded-2xl border border-line bg-surface text-ink shadow-xl outline-none"
      >
        <Dialog aria-label="اعلان‌ها" className="outline-none">
          {({close}) => <NotificationsPanel onClose={close} />}
        </Dialog>
      </Popover>
    </DialogTrigger>
  );
};
