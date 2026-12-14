import type {ReactNode} from 'react';

import {Button} from '@components/ui/Button';
import {Dialog} from '@components/ui/Dialog';

export type ConfirmActionDialogProps = {
  isOpen: boolean;
  onOpenChange: (isOpen: boolean) => void;
  title: string;
  description: ReactNode;
  confirmLabel: string;
  cancelLabel?: string;
  tone?: 'danger' | 'primary';
  isPending?: boolean;
  errorMessage?: string | null;
  onConfirm: () => void;
};

export const ConfirmActionDialog = ({
  isOpen,
  onOpenChange,
  title,
  description,
  confirmLabel,
  cancelLabel = 'انصراف',
  tone = 'danger',
  isPending = false,
  errorMessage,
  onConfirm
}: ConfirmActionDialogProps) => (
  <Dialog isOpen={isOpen} onOpenChange={onOpenChange} title={title} description={description}>
    <div className="flex flex-col gap-4">
      {errorMessage && (
        <p role="alert" className="rounded-xl bg-danger-soft px-3.5 py-2.5 text-sm font-medium text-danger">
          {errorMessage}
        </p>
      )}
      <div className="flex flex-wrap items-center justify-end gap-2">
        <Button
          type="button"
          variant="ghost"
          size="sm"
          isDisabled={isPending}
          onPress={() => onOpenChange(false)}
        >
          {cancelLabel}
        </Button>
        <Button
          type="button"
          size="sm"
          variant={tone === 'danger' ? 'primary' : 'primary'}
          isPending={isPending}
          onPress={onConfirm}
          className={tone === 'danger' ? 'bg-danger text-white hover:bg-danger/90' : undefined}
        >
          {confirmLabel}
        </Button>
      </div>
    </div>
  </Dialog>
);
