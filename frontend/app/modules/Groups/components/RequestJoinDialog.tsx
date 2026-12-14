import {useQueryClient} from '@tanstack/react-query';
import {type FormEvent, useState} from 'react';
import {Label, TextArea, TextField as AriaTextField} from 'react-aria-components';

import {
  getGetGroupQueryKey,
  getListMyJoinRequestsQueryKey,
  useRequestToJoinGroup
} from '@API/Proxy/endpoints/groups/groups';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Dialog} from '@components/ui/Dialog';
import {toFaNumber} from '@utils/number';

import {MAX_JOIN_REQUEST_MESSAGE_LENGTH} from '../constants';
import {getGroupErrorMessage} from '../utils';

export type RequestJoinDialogProps = {
  group: {id: string; name: string} | null;
  onClose: () => void;
};

export const RequestJoinDialog = ({group, onClose}: RequestJoinDialogProps) => {
  const queryClient = useQueryClient();
  const [message, setMessage] = useState('');

  const requestJoin = useRequestToJoinGroup({
    mutation: {
      onSuccess: async () => {
        if (group) {
          await Promise.all([
            queryClient.invalidateQueries({queryKey: ['/api/groups/explore']}),
            queryClient.invalidateQueries({queryKey: ['/api/groups/similar']}),
            queryClient.invalidateQueries({queryKey: getGetGroupQueryKey(group.id)}),
            queryClient.invalidateQueries({queryKey: getListMyJoinRequestsQueryKey()})
          ]);
        }
        setMessage('');
        onClose();
      }
    }
  });

  const handleOpenChange = (open: boolean) => {
    if (!open) {
      setMessage('');
      requestJoin.reset();
      onClose();
    }
  };

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!group) return;
    const trimmed = message.trim();
    requestJoin.mutate({
      teamId: group.id,
      data: trimmed ? {message: trimmed} : {}
    });
  };

  const errorMessage = requestJoin.error
    ? getGroupErrorMessage(requestJoin.error, 'ارسال درخواست عضویت انجام نشد.')
    : null;

  return (
    <Dialog
      isOpen={Boolean(group)}
      onOpenChange={handleOpenChange}
      title="درخواست عضویت در گروه"
      description={
        group ? (
          <>
            درخواست شما برای پیوستن به گروه{' '}
            <strong className="text-ink">
              <BidiText>{group.name}</BidiText>
            </strong>{' '}
            به مدیران گروه ارسال می‌شود.
          </>
        ) : undefined
      }
    >
      <form onSubmit={handleSubmit} className="flex flex-col gap-4" noValidate>
        <AriaTextField
          value={message}
          onChange={setMessage}
          maxLength={MAX_JOIN_REQUEST_MESSAGE_LENGTH}
          className="flex flex-col gap-2"
        >
          <div className="flex items-center justify-between gap-2">
            <Label className="text-sm font-semibold text-ink-soft">پیام به مدیر گروه (اختیاری)</Label>
            <span className="text-xs font-semibold text-ink-soft">
              {toFaNumber(message.length)} / {toFaNumber(MAX_JOIN_REQUEST_MESSAGE_LENGTH)}
            </span>
          </div>
          <TextArea
            rows={3}
            placeholder="کوتاه درباره‌ی هدف یا علاقه‌تان به این گروه بنویسید..."
            className="resize-none rounded-2xl border-2 border-line bg-surface px-4 py-3 text-sm text-ink transition outline-none placeholder:text-ink-soft/60 focus:border-ink"
          />
        </AriaTextField>

        {errorMessage && (
          <p role="alert" className="rounded-xl bg-danger-soft px-3.5 py-2.5 text-sm font-medium text-danger">
            {errorMessage}
          </p>
        )}

        <div className="flex items-center justify-end gap-2">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            isDisabled={requestJoin.isPending}
            onPress={() => handleOpenChange(false)}
          >
            انصراف
          </Button>
          <Button type="submit" size="sm" isPending={requestJoin.isPending}>
            ارسال درخواست
          </Button>
        </div>
      </form>
    </Dialog>
  );
};
