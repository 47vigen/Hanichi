import {useQueryClient} from '@tanstack/react-query';

import {getListAiPersonasQueryKey, useDeleteAiPersona} from '@API/Proxy/endpoints/ai-settings/ai-settings';
import type {AiPersona} from '@API/Proxy/types';

import {Button} from '@components/ui/Button';
import {Dialog} from '@components/ui/Dialog';

export type DeletePersonaDialogProps = {
  persona: AiPersona | null;
  onClose: () => void;
};

export const DeletePersonaDialog = ({persona, onClose}: DeletePersonaDialogProps) => {
  const queryClient = useQueryClient();

  const deleteMutation = useDeleteAiPersona({
    mutation: {
      onSuccess: async () => {
        await queryClient.invalidateQueries({queryKey: getListAiPersonasQueryKey()});
        onClose();
      }
    }
  });

  return (
    <Dialog
      isOpen={Boolean(persona)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={persona ? `حذف «${persona.name}»؟` : 'حذف کاراکتر؟'}
      description="این مربی شخصی برای همیشه حذف می‌شود. اگر اکنون فعال باشد، مربی به حالت پیش‌فرض متعادل برمی‌گردد."
    >
      {deleteMutation.error && (
        <p
          role="alert"
          className="rounded-2xl border border-danger/20 bg-danger-soft px-4 py-3 text-sm text-danger"
        >
          {deleteMutation.error.message}
        </p>
      )}

      <div className="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
        <Button type="button" variant="ghost" onPress={onClose} isDisabled={deleteMutation.isPending}>
          انصراف
        </Button>
        <Button
          type="button"
          variant="primary"
          className="bg-danger text-white hover:bg-danger/90"
          isPending={deleteMutation.isPending}
          onPress={() => {
            if (!persona) return;
            deleteMutation.mutate({personaId: persona.id});
          }}
        >
          بله، حذف شود
        </Button>
      </div>
    </Dialog>
  );
};
