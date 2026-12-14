import {useQueryClient} from '@tanstack/react-query';
import {useNavigate} from '@tanstack/react-router';
import {type FormEvent, useState} from 'react';

import {getListTeamsQueryKey, useCreateTeam} from '@API/Proxy/endpoints/teams/teams';

import {Button} from '@components/ui/Button';
import {Dialog} from '@components/ui/Dialog';
import {TextField} from '@components/ui/TextField';

import {getTeamMutationErrorMessage} from '../../utils';

export type CreateTeamDialogProps = {
  isOpen: boolean;
  onOpenChange: (isOpen: boolean) => void;
};

export const CreateTeamDialog = ({isOpen, onOpenChange}: CreateTeamDialogProps) => {
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const [name, setName] = useState('');
  const [validationError, setValidationError] = useState<string | null>(null);

  const createTeam = useCreateTeam({
    mutation: {
      onSuccess: async (res) => {
        await queryClient.invalidateQueries({queryKey: getListTeamsQueryKey()});
        setName('');
        setValidationError(null);
        onOpenChange(false);
        if (res.status === 201) {
          await navigate({to: '/teams/$teamId', params: {teamId: res.data.id}});
        }
      }
    }
  });

  const handleOpenChange = (nextOpen: boolean) => {
    if (!nextOpen) {
      setValidationError(null);
      createTeam.reset();
    }
    onOpenChange(nextOpen);
  };

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const trimmed = name.trim();
    if (!trimmed) {
      setValidationError('نام تیم را وارد کنید.');
      return;
    }
    if (trimmed.length > 80) {
      setValidationError('نام تیم حداکثر ۸۰ حرف می‌تواند باشد.');
      return;
    }
    setValidationError(null);
    createTeam.mutate({data: {name: trimmed}});
  };

  const serverError = createTeam.error
    ? getTeamMutationErrorMessage(createTeam.error, 'ساخت تیم انجام نشد.')
    : null;

  return (
    <Dialog
      isOpen={isOpen}
      onOpenChange={handleOpenChange}
      title="ساخت تیم تازه"
      description="پروژه‌های یادگیری را با اعضای تیم به اشتراک بگذارید و پیشرفت هر عضو را دنبال کنید."
    >
      <form onSubmit={handleSubmit} className="flex flex-col gap-5" noValidate>
        <TextField
          label="نام تیم"
          placeholder="مثلاً تیم فرانت‌اند یا گروه مطالعه‌ی Go"
          value={name}
          onChange={(val) => {
            setName(val);
            if (validationError) setValidationError(null);
          }}
          maxLength={80}
          autoFocus
          errorMessage={validationError ?? undefined}
        />

        {serverError && (
          <p role="alert" className="rounded-xl bg-danger-soft px-3.5 py-2.5 text-sm font-medium text-danger">
            {serverError}
          </p>
        )}

        <div className="flex items-center justify-end gap-2">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            isDisabled={createTeam.isPending}
            onPress={() => handleOpenChange(false)}
          >
            انصراف
          </Button>
          <Button type="submit" size="sm" isPending={createTeam.isPending}>
            ساخت تیم
          </Button>
        </div>
      </form>
    </Dialog>
  );
};
