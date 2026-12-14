import {useQueryClient} from '@tanstack/react-query';

import {getGetAiSettingsQueryKey, useDeleteAiTierSetting} from '@API/Proxy/endpoints/ai-settings/ai-settings';
import type {AiTier} from '@API/Proxy/types';
import {TIER_META} from '@Settings/constants';

import {Button} from '@components/ui/Button';
import {Dialog} from '@components/ui/Dialog';

type ResetTierDialogProps = {
  tier: AiTier;
  isOpen: boolean;
  onOpenChange: (isOpen: boolean) => void;
  onReset?: () => void;
};

export const ResetTierDialog = ({tier, isOpen, onOpenChange, onReset}: ResetTierDialogProps) => {
  const queryClient = useQueryClient();
  const deleteSetting = useDeleteAiTierSetting({
    mutation: {
      onSuccess: async () => {
        await queryClient.invalidateQueries({queryKey: getGetAiSettingsQueryKey()});
        onReset?.();
        onOpenChange(false);
      }
    }
  });

  const tierTitle = TIER_META[tier].title;

  return (
    <Dialog
      isOpen={isOpen}
      onOpenChange={onOpenChange}
      title={`بازگشت به پیش‌فرض برای سطح ${tierTitle}؟`}
      description="کلید API و تنظیمات شخصی این سطح حذف می‌شود و از کلید پیش‌فرض سرور استفاده خواهد شد."
    >
      {deleteSetting.error && (
        <p
          role="alert"
          className="rounded-2xl border border-danger/20 bg-red-50 px-4 py-3 text-sm text-danger"
        >
          {deleteSetting.error.message}
        </p>
      )}
      <div className="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
        <Button
          type="button"
          variant="ghost"
          onPress={() => onOpenChange(false)}
          isDisabled={deleteSetting.isPending}
        >
          انصراف
        </Button>
        <Button
          type="button"
          variant="primary"
          isPending={deleteSetting.isPending}
          onPress={() => deleteSetting.mutate({tier})}
        >
          بله، استفاده از پیش‌فرض
        </Button>
      </div>
    </Dialog>
  );
};
