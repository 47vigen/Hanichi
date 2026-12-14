import {MoreHorizontal, PauseCircle, Pencil, Trash2} from 'lucide-react';
import {Button as AriaButton, Dialog, DialogTrigger, Popover} from 'react-aria-components';

import {REVIEW_COPY} from '@Practice/constants';

export type CardActionMenuProps = {
  disabled?: boolean;
  onEdit: () => void;
  onSuspend: () => void;
  onDelete: () => void;
};

/** Per-card «…» popover menu on the review screen: edit, suspend, delete. */
export const CardActionMenu = ({disabled, onEdit, onSuspend, onDelete}: CardActionMenuProps) => (
  <DialogTrigger>
    <AriaButton
      type="button"
      isDisabled={disabled}
      aria-label={REVIEW_COPY.menuLabel}
      className="grid size-9 cursor-pointer place-items-center rounded-full text-ink-soft transition outline-none hover:bg-ink/5 hover:text-ink focus-visible:ring-4 focus-visible:ring-accent/30 disabled:opacity-40"
    >
      <MoreHorizontal className="size-4.5" />
    </AriaButton>

    <Popover
      placement="bottom end"
      offset={6}
      className="motion-popover z-50 w-44 rounded-2xl border border-line bg-surface p-1.5 text-ink shadow-xl outline-none"
    >
      <Dialog aria-label={REVIEW_COPY.menuLabel} className="flex flex-col gap-0.5 outline-none">
        {({close}) => (
          <>
            <button
              type="button"
              onClick={() => {
                close();
                onEdit();
              }}
              className="flex h-9 cursor-pointer items-center gap-2 rounded-xl px-3 text-xs font-semibold text-ink transition outline-none hover:bg-ink/5 focus-visible:ring-2 focus-visible:ring-accent/40"
            >
              <Pencil className="size-3.5 text-ink-soft" />
              {REVIEW_COPY.editCard}
            </button>

            <button
              type="button"
              onClick={() => {
                close();
                onSuspend();
              }}
              className="flex h-9 cursor-pointer items-center gap-2 rounded-xl px-3 text-xs font-semibold text-ink transition outline-none hover:bg-ink/5 focus-visible:ring-2 focus-visible:ring-accent/40"
            >
              <PauseCircle className="size-3.5 text-ink-soft" />
              {REVIEW_COPY.suspendCard}
            </button>

            <button
              type="button"
              onClick={() => {
                close();
                onDelete();
              }}
              className="flex h-9 cursor-pointer items-center gap-2 rounded-xl px-3 text-xs font-semibold text-danger transition outline-none hover:bg-danger-soft focus-visible:ring-2 focus-visible:ring-accent/40"
            >
              <Trash2 className="size-3.5" />
              {REVIEW_COPY.deleteCard}
            </button>
          </>
        )}
      </Dialog>
    </Popover>
  </DialogTrigger>
);
