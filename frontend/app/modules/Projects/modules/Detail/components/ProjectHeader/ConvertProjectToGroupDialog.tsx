import {useQueryClient} from '@tanstack/react-query';
import {useNavigate} from '@tanstack/react-router';
import {AlertCircle, RefreshCw} from 'lucide-react';
import {type FormEvent, useState} from 'react';
import {Label, TextArea, TextField as AriaTextField} from 'react-aria-components';

import {
  getGetShareReadinessQueryKey,
  getListGroupCategoriesQueryKey,
  useConvertProjectToGroup,
  useGetShareReadiness
} from '@API/Proxy/endpoints/groups/groups';
import {getListTeamsQueryKey} from '@API/Proxy/endpoints/teams/teams';
import type {GroupAccess, GroupCategory} from '@API/Proxy/types';
import {
  GroupAccessRadio,
  hasGeneratingContent,
  SHARE_READINESS_POLL_INTERVAL_MS,
  ShareReadinessPanel
} from '@Groups/components';
import {GROUP_CATEGORY_OPTIONS, MAX_GROUP_DESCRIPTION_LENGTH} from '@Groups/constants';
import {getConvertToGroupErrorMessage} from '@Groups/utils';

import {Button} from '@components/ui/Button';
import {Dialog} from '@components/ui/Dialog';
import {Select} from '@components/ui/Select';
import {TextField} from '@components/ui/TextField';
import {ApiError} from '@libs/Http';
import {toFaNumber} from '@utils/number';

export type ConvertProjectToGroupDialogProps = {
  isOpen: boolean;
  onOpenChange: (isOpen: boolean) => void;
  projectId: string;
  projectTitle: string;
};

export const ConvertProjectToGroupDialog = ({
  isOpen,
  onOpenChange,
  projectId,
  projectTitle
}: ConvertProjectToGroupDialogProps) => {
  const queryClient = useQueryClient();
  const navigate = useNavigate();

  const [draftName, setDraftName] = useState<string | null>(null);
  const [description, setDescription] = useState('');
  const [category, setCategory] = useState<GroupCategory>('other');
  const [access, setAccess] = useState<GroupAccess>('public');
  const [validationError, setValidationError] = useState<string | null>(null);

  const name = draftName ?? projectTitle;

  const readinessQuery = useGetShareReadiness(projectId, {
    query: {
      enabled: isOpen,
      refetchInterval: (query) => {
        const res = query.state.data;
        if (res?.status !== 200) return false;
        return !res.data.ready && hasGeneratingContent(res.data) ? SHARE_READINESS_POLL_INTERVAL_MS : false;
      }
    }
  });

  const readiness = readinessQuery.data?.status === 200 ? readinessQuery.data.data : undefined;

  const convertProject = useConvertProjectToGroup({
    mutation: {
      onSuccess: async (res) => {
        await Promise.all([
          queryClient.invalidateQueries({queryKey: getListTeamsQueryKey()}),
          queryClient.invalidateQueries({queryKey: ['/api/groups/explore']}),
          queryClient.invalidateQueries({queryKey: getListGroupCategoriesQueryKey()})
        ]);
        onOpenChange(false);
        if (res.status === 201) {
          await navigate({to: '/teams/$teamId', params: {teamId: res.data.id}});
        }
      },
      onError: (err) => {
        if (err instanceof ApiError && err.status === 409 && err.code === 'content_not_ready') {
          void queryClient.invalidateQueries({queryKey: getGetShareReadinessQueryKey(projectId)});
        }
      }
    }
  });

  const handleOpenChange = (nextOpen: boolean) => {
    if (!nextOpen) {
      setDraftName(null);
      setDescription('');
      setValidationError(null);
      convertProject.reset();
    }
    onOpenChange(nextOpen);
  };

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!readiness?.ready) return;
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
    convertProject.mutate({
      projectId,
      data: {
        name: trimmed,
        description: trimmedDesc ? trimmedDesc : null,
        category,
        access
      }
    });
  };

  const serverError = convertProject.error ? getConvertToGroupErrorMessage(convertProject.error) : null;

  return (
    <Dialog
      isOpen={isOpen}
      onOpenChange={handleOpenChange}
      title="تبدیل پروژه به گروه"
      description="یک گروه یادگیری ساخته می‌شود و این پروژه به‌عنوان اولین پروژه‌ی گروه با اعضا به اشتراک گذاشته می‌شود."
      className="max-h-[90dvh] overflow-y-auto sm:max-w-lg"
    >
      {readinessQuery.isPending ? (
        <div className="flex flex-col gap-3">
          <div className="h-24 animate-pulse rounded-2xl bg-paper" />
          <div className="h-12 animate-pulse rounded-2xl bg-paper" />
          <div className="flex items-center justify-end gap-2 pt-1">
            <Button type="button" variant="ghost" size="sm" onPress={() => handleOpenChange(false)}>
              انصراف
            </Button>
            <Button type="button" size="sm" isDisabled>
              تبدیل به گروه
            </Button>
          </div>
        </div>
      ) : readinessQuery.error || !readiness ? (
        <div className="flex flex-col gap-4">
          <div
            role="alert"
            className="flex items-start gap-2.5 rounded-2xl border border-danger/25 bg-danger-soft px-4 py-3 text-sm text-danger"
          >
            <AlertCircle className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
            <span>بررسی آمادگی محتوای پروژه انجام نشد. دوباره تلاش کنید.</span>
          </div>
          <div className="flex items-center justify-end gap-2">
            <Button type="button" variant="ghost" size="sm" onPress={() => handleOpenChange(false)}>
              انصراف
            </Button>
            <Button type="button" variant="outline" size="sm" onPress={() => void readinessQuery.refetch()}>
              <RefreshCw className="size-3.5" aria-hidden="true" />
              تلاش دوباره
            </Button>
          </div>
        </div>
      ) : !readiness.ready ? (
        <div className="flex flex-col gap-4">
          <ShareReadinessPanel
            projectId={projectId}
            readiness={readiness}
            onNavigate={() => handleOpenChange(false)}
          />
          <div className="flex items-center justify-end gap-2 pt-1">
            <Button type="button" variant="ghost" size="sm" onPress={() => handleOpenChange(false)}>
              انصراف
            </Button>
            <Button type="button" size="sm" isDisabled>
              تبدیل به گروه
            </Button>
          </div>
        </div>
      ) : (
        <form onSubmit={handleSubmit} className="flex flex-col gap-4" noValidate>
          <TextField
            label="نام گروه"
            value={name}
            onChange={(val) => {
              setDraftName(val);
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
              placeholder="درباره‌ی این گروه و مسیر یادگیری آن بنویسید..."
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
            <p
              role="alert"
              className="rounded-xl bg-danger-soft px-3.5 py-2.5 text-sm font-medium text-danger"
            >
              {serverError}
            </p>
          )}

          <div className="flex items-center justify-end gap-2 pt-1">
            <Button
              type="button"
              variant="ghost"
              size="sm"
              isDisabled={convertProject.isPending}
              onPress={() => handleOpenChange(false)}
            >
              انصراف
            </Button>
            <Button type="submit" size="sm" isPending={convertProject.isPending}>
              تبدیل به گروه
            </Button>
          </div>
        </form>
      )}
    </Dialog>
  );
};
