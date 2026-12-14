import {useQueryClient} from '@tanstack/react-query';
import {useNavigate} from '@tanstack/react-router';
import {type FormEvent, useState} from 'react';
import {Label, TextArea, TextField as AriaTextField} from 'react-aria-components';

import {getListGroupCategoriesQueryKey} from '@API/Proxy/endpoints/groups/groups';
import {getListTeamsQueryKey, useCreateTeam} from '@API/Proxy/endpoints/teams/teams';
import type {GroupAccess, GroupCategory} from '@API/Proxy/types';
import {GroupAccessRadio} from '@Groups/components';
import {GROUP_CATEGORY_OPTIONS, MAX_GROUP_DESCRIPTION_LENGTH} from '@Groups/constants';

import {Button} from '@components/ui/Button';
import {Dialog} from '@components/ui/Dialog';
import {Select} from '@components/ui/Select';
import {TextField} from '@components/ui/TextField';
import {toFaNumber} from '@utils/number';

import {getTeamMutationErrorMessage} from '../../utils';

export type CreateTeamDialogProps = {
  isOpen: boolean;
  onOpenChange: (isOpen: boolean) => void;
};

export const CreateTeamDialog = ({isOpen, onOpenChange}: CreateTeamDialogProps) => {
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [category, setCategory] = useState<GroupCategory>('other');
  const [access, setAccess] = useState<GroupAccess>('private');
  const [validationError, setValidationError] = useState<string | null>(null);

  const createTeam = useCreateTeam({
    mutation: {
      onSuccess: async (res) => {
        await Promise.all([
          queryClient.invalidateQueries({queryKey: getListTeamsQueryKey()}),
          queryClient.invalidateQueries({queryKey: ['/api/groups/explore']}),
          queryClient.invalidateQueries({queryKey: getListGroupCategoriesQueryKey()})
        ]);
        setName('');
        setDescription('');
        setCategory('other');
        setAccess('private');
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
      setValidationError('نام گروه را وارد کنید.');
      return;
    }
    if (trimmed.length > 80) {
      setValidationError('نام گروه حداکثر ۸۰ حرف می‌تواند باشد.');
      return;
    }
    setValidationError(null);
    const trimmedDesc = description.trim();
    createTeam.mutate({
      data: {
        name: trimmed,
        description: trimmedDesc ? trimmedDesc : null,
        category,
        access
      }
    });
  };

  const serverError = createTeam.error
    ? getTeamMutationErrorMessage(createTeam.error, 'ساخت گروه انجام نشد.')
    : null;

  return (
    <Dialog
      isOpen={isOpen}
      onOpenChange={handleOpenChange}
      title="ساخت گروه تازه"
      description="پروژه‌های یادگیری را با اعضای گروه به اشتراک بگذارید و پیشرفت هر عضو را دنبال کنید."
      className="max-h-[90dvh] overflow-y-auto sm:max-w-lg"
    >
      <form onSubmit={handleSubmit} className="flex flex-col gap-4" noValidate>
        <TextField
          label="نام گروه"
          placeholder="مثلاً گروه فرانت‌اند یا مطالعه‌ی Go"
          value={name}
          onChange={(val) => {
            setName(val);
            if (validationError) setValidationError(null);
          }}
          maxLength={80}
          autoFocus
          errorMessage={validationError ?? undefined}
        />

        <AriaTextField
          value={description}
          onChange={setDescription}
          maxLength={MAX_GROUP_DESCRIPTION_LENGTH}
          className="flex flex-col gap-2"
        >
          <div className="flex items-center justify-between gap-2">
            <Label className="text-sm font-semibold text-ink-soft">توضیحات گروه (اختیاری)</Label>
            <span className="text-xs font-semibold text-ink-soft">
              {toFaNumber(description.length)} / {toFaNumber(MAX_GROUP_DESCRIPTION_LENGTH)}
            </span>
          </div>
          <TextArea
            rows={3}
            placeholder="هدف این گروه و موضوعاتی که در آن یاد می‌گیرید..."
            className="resize-none rounded-2xl border-2 border-line bg-surface px-4 py-3 text-sm text-ink transition outline-none placeholder:text-ink-soft/60 focus:border-ink"
          />
        </AriaTextField>

        <Select
          label="دسته‌بندی"
          options={GROUP_CATEGORY_OPTIONS}
          value={category}
          onChange={(val) => setCategory(val as GroupCategory)}
        />

        <GroupAccessRadio value={access} onChange={setAccess} />

        {serverError && (
          <p role="alert" className="rounded-xl bg-danger-soft px-3.5 py-2.5 text-sm font-medium text-danger">
            {serverError}
          </p>
        )}

        <div className="flex items-center justify-end gap-2 pt-1">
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
            ساخت گروه
          </Button>
        </div>
      </form>
    </Dialog>
  );
};
