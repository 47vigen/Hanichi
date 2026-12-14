import {useQueryClient} from '@tanstack/react-query';
import {Loader2, Trash2} from 'lucide-react';

import {getGetLearnerMemoryQueryKey, useDeleteMemoryItem} from '@API/Proxy/endpoints/learner/learner';
import type {MemoryItem} from '@API/Proxy/types';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Dialog} from '@components/ui/Dialog';

import {LearnerErrorAlert} from './LearnerErrorAlert';

export type DeleteMemoryItemDialogProps = {
  item: MemoryItem | null;
  onClose: () => void;
};

/** Confirmation dialog for «فراموش کن» — deletes a memory item so the AI won't re-add it. */
export const DeleteMemoryItemDialog = ({item, onClose}: DeleteMemoryItemDialogProps) => {
  const queryClient = useQueryClient();

  const deleteMutation = useDeleteMemoryItem({
    mutation: {
      onSuccess: async () => {
        await queryClient.invalidateQueries({queryKey: getGetLearnerMemoryQueryKey()});
        onClose();
      }
    }
  });

  const handleConfirm = () => {
    if (!item || deleteMutation.isPending) return;
    deleteMutation.mutate({itemId: item.id});
  };

  return (
    <Dialog
      isOpen={Boolean(item)}
      onOpenChange={(open) => {
        if (!open) {
          deleteMutation.reset();
          onClose();
        }
      }}
      title="این نکته فراموش شود؟"
      description="با حذف این مورد، هنی دیگر آن را در پاسخ‌ها لحاظ نمی‌کند و دوباره هم اضافه‌اش نمی‌کند."
    >
      {item && (
        <div className="flex flex-col gap-4">
          <p className="rounded-2xl border border-line bg-paper px-4 py-3 text-sm leading-relaxed text-ink">
            <BidiText>{item.text}</BidiText>
          </p>

          {deleteMutation.error && <LearnerErrorAlert error={deleteMutation.error} />}

          <div className="flex items-center justify-end gap-2 pt-1">
            <Button
              type="button"
              variant="ghost"
              size="sm"
              isDisabled={deleteMutation.isPending}
              onPress={onClose}
            >
              انصراف
            </Button>
            <Button
              type="button"
              variant="primary"
              size="sm"
              isDisabled={deleteMutation.isPending}
              onPress={handleConfirm}
              className="bg-danger text-white hover:bg-danger/90"
            >
              {deleteMutation.isPending ? (
                <Loader2 className="size-4 animate-spin" />
              ) : (
                <Trash2 className="size-4" />
              )}
              فراموش کن
            </Button>
          </div>
        </div>
      )}
    </Dialog>
  );
};
