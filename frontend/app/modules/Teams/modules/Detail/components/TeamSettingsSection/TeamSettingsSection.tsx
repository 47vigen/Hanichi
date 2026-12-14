import {useQueryClient} from '@tanstack/react-query';
import {useNavigate} from '@tanstack/react-router';
import {Check, Trash2} from 'lucide-react';
import {type FormEvent, useState} from 'react';
import {Label, Radio, RadioGroup, TextArea, TextField as AriaTextField} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import {getGetGroupQueryKey, getListGroupCategoriesQueryKey} from '@API/Proxy/endpoints/groups/groups';
import {
  getGetTeamQueryKey,
  getListTeamsQueryKey,
  useDeleteTeam,
  useUpdateTeam
} from '@API/Proxy/endpoints/teams/teams';
import type {GroupAccess, GroupCategory, Team, TeamVisibility} from '@API/Proxy/types';
import {GroupAccessRadio} from '@Groups/components';
import {GROUP_CATEGORY_OPTIONS, MAX_GROUP_DESCRIPTION_LENGTH} from '@Groups/constants';

import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Select} from '@components/ui/Select';
import {TextField} from '@components/ui/TextField';
import {toFaNumber} from '@utils/number';

import {ConfirmActionDialog} from '../../../../components/ConfirmActionDialog';
import {TEAM_VISIBILITY_META} from '../../../../constants';
import {getTeamMutationErrorMessage} from '../../../../utils';

export type TeamSettingsSectionProps = {
  team: Team;
};

const VISIBILITY_ORDER: TeamVisibility[] = ['managers', 'team'];

export const TeamSettingsSection = ({team}: TeamSettingsSectionProps) => {
  const queryClient = useQueryClient();
  const navigate = useNavigate();

  const [name, setName] = useState(team.name);
  const [description, setDescription] = useState(team.description ?? '');
  const [category, setCategory] = useState<GroupCategory>(team.category);
  const [access, setAccess] = useState<GroupAccess>(team.access);
  const [visibility, setVisibility] = useState<TeamVisibility>(team.visibility);
  const [validationError, setValidationError] = useState<string | null>(null);
  const [saved, setSaved] = useState(false);
  const [isDeleteOpen, setIsDeleteOpen] = useState(false);

  const isOwner = team.myRole === 'owner';
  const isDirty =
    name.trim() !== team.name ||
    description.trim() !== (team.description ?? '').trim() ||
    category !== team.category ||
    access !== team.access ||
    visibility !== team.visibility;

  const updateTeam = useUpdateTeam({
    mutation: {
      onSuccess: async (res) => {
        if (res.status === 200) {
          queryClient.setQueryData(getGetTeamQueryKey(team.id), {
            status: 200 as const,
            data: res.data,
            headers: res.headers
          });
          setName(res.data.name);
          setDescription(res.data.description ?? '');
          setCategory(res.data.category);
          setAccess(res.data.access);
          setVisibility(res.data.visibility);
        }
        setSaved(true);
        await Promise.all([
          queryClient.invalidateQueries({queryKey: getListTeamsQueryKey()}),
          queryClient.invalidateQueries({queryKey: getGetGroupQueryKey(team.id)}),
          queryClient.invalidateQueries({queryKey: ['/api/groups/explore']}),
          queryClient.invalidateQueries({queryKey: getListGroupCategoriesQueryKey()})
        ]);
      }
    }
  });

  const deleteTeam = useDeleteTeam({
    mutation: {
      onSuccess: async () => {
        setIsDeleteOpen(false);
        await Promise.all([
          queryClient.invalidateQueries({queryKey: getListTeamsQueryKey()}),
          queryClient.invalidateQueries({queryKey: ['/api/groups/explore']}),
          queryClient.invalidateQueries({queryKey: getListGroupCategoriesQueryKey()})
        ]);
        queryClient.removeQueries({queryKey: getGetTeamQueryKey(team.id)});
        await navigate({to: '/groups'});
      }
    }
  });

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const trimmed = name.trim();
    if (!trimmed) {
      setValidationError('نام گروه نمی‌تواند خالی باشد.');
      return;
    }
    if (trimmed.length > 80) {
      setValidationError('نام گروه حداکثر ۸۰ حرف می‌تواند باشد.');
      return;
    }
    setValidationError(null);
    setSaved(false);
    const trimmedDesc = description.trim();
    updateTeam.mutate({
      teamId: team.id,
      data: {
        name: trimmed,
        description: trimmedDesc ? trimmedDesc : null,
        category,
        access,
        visibility
      }
    });
  };

  return (
    <div className="flex flex-col gap-6">
      <Card className="p-6">
        <form onSubmit={handleSubmit} className="flex flex-col gap-6" noValidate>
          <div className="grid gap-5 md:grid-cols-2">
            <TextField
              label="نام گروه"
              value={name}
              onChange={(val) => {
                setName(val);
                setSaved(false);
                if (validationError) setValidationError(null);
              }}
              maxLength={80}
              errorMessage={validationError ?? undefined}
            />

            <Select
              label="دسته‌بندی"
              options={GROUP_CATEGORY_OPTIONS}
              value={category}
              onChange={(val) => {
                setCategory(val as GroupCategory);
                setSaved(false);
              }}
            />
          </div>

          <AriaTextField
            value={description}
            onChange={(val) => {
              setDescription(val);
              setSaved(false);
            }}
            maxLength={MAX_GROUP_DESCRIPTION_LENGTH}
            className="flex flex-col gap-2"
          >
            <div className="flex items-center justify-between gap-2">
              <Label className="text-sm font-semibold text-ink-soft">توضیحات گروه</Label>
              <span className="text-xs font-semibold text-ink-soft">
                {toFaNumber(description.length)} / {toFaNumber(MAX_GROUP_DESCRIPTION_LENGTH)}
              </span>
            </div>
            <TextArea
              rows={3}
              placeholder="توضیح کوتاهی درباره‌ی هدف و موضوع این گروه بنویسید..."
              className="resize-none rounded-2xl border-2 border-line bg-surface px-4 py-3 text-sm text-ink transition outline-none placeholder:text-ink-soft/60 focus:border-ink"
            />
          </AriaTextField>

          <GroupAccessRadio
            value={access}
            onChange={(val) => {
              setAccess(val);
              setSaved(false);
            }}
          />

          <RadioGroup
            value={visibility}
            onChange={(val) => {
              setVisibility(val as TeamVisibility);
              setSaved(false);
            }}
            aria-label="سطح نمایش پیشرفت اعضا"
            className="flex flex-col gap-3"
          >
            <span className="text-sm font-semibold text-ink-soft">نمایش پیشرفت اعضا در داشبورد</span>
            <div className="grid gap-3 sm:grid-cols-2">
              {VISIBILITY_ORDER.map((option) => {
                const meta = TEAM_VISIBILITY_META[option];
                return (
                  <Radio key={option} value={option} className="cursor-pointer rounded-2xl outline-none">
                    {({isSelected, isFocusVisible}) => (
                      <div
                        className={cn(
                          'flex h-full flex-col gap-1.5 rounded-2xl border-2 p-4 transition',
                          isSelected
                            ? 'border-accent bg-accent-soft/35'
                            : 'border-line bg-surface hover:border-ink/30',
                          isFocusVisible && 'ring-4 ring-accent/30'
                        )}
                      >
                        <div className="flex items-center justify-between gap-2">
                          <span className="text-sm font-bold text-ink">{meta.label}</span>
                          <span
                            aria-hidden="true"
                            className={cn(
                              'grid size-5 place-items-center rounded-full border-2 transition',
                              isSelected ? 'border-accent bg-accent text-on-accent' : 'border-line bg-surface'
                            )}
                          >
                            {isSelected && <Check className="size-3 stroke-[3]" />}
                          </span>
                        </div>
                        <p className="text-xs leading-relaxed text-ink-soft">{meta.description}</p>
                      </div>
                    )}
                  </Radio>
                );
              })}
            </div>
          </RadioGroup>

          {updateTeam.error && (
            <p
              role="alert"
              className="rounded-xl bg-danger-soft px-3.5 py-2.5 text-sm font-medium text-danger"
            >
              {getTeamMutationErrorMessage(updateTeam.error, 'ذخیره‌ی تنظیمات انجام نشد.')}
            </p>
          )}

          <div className="flex flex-wrap items-center gap-3">
            <Button type="submit" size="sm" isDisabled={!isDirty} isPending={updateTeam.isPending}>
              ذخیره‌ی تغییرات
            </Button>
            {saved && !isDirty && (
              <span className="inline-flex items-center gap-1 text-xs font-bold text-success">
                <Check className="size-3.5" aria-hidden="true" />
                تغییرات ذخیره شد
              </span>
            )}
          </div>
        </form>
      </Card>

      {isOwner && (
        <Card className="flex flex-col gap-4 border-danger/30 p-6 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex flex-col gap-1">
            <h3 className="text-base font-black text-danger">حذف گروه</h3>
            <p className="text-sm text-ink-soft">
              با حذف گروه، لینک‌های دعوت و ارتباط گروهی پاک می‌شود اما اعضای گروه نسخه‌ی شخصی پروژه‌هایشان را حفظ
              می‌کنند.
            </p>
          </div>
          <Button
            type="button"
            variant="outline"
            size="sm"
            onPress={() => {
              deleteTeam.reset();
              setIsDeleteOpen(true);
            }}
            className="shrink-0 border-danger text-danger hover:bg-danger-soft"
          >
            <Trash2 className="size-4" aria-hidden="true" />
            حذف گروه
          </Button>
        </Card>
      )}

      <ConfirmActionDialog
        isOpen={isDeleteOpen}
        onOpenChange={setIsDeleteOpen}
        title="حذف گروه"
        description={
          <>
            آیا از حذف دائمی گروه <strong className="text-ink">{team.name}</strong> مطمئن هستید؟ اعضای گروه
            نسخه‌ی شخصی پروژه‌هایشان را نگه می‌دارند.
          </>
        }
        confirmLabel="حذف دائمی گروه"
        isPending={deleteTeam.isPending}
        errorMessage={
          deleteTeam.error ? getTeamMutationErrorMessage(deleteTeam.error, 'حذف گروه انجام نشد.') : null
        }
        onConfirm={() => deleteTeam.mutate({teamId: team.id})}
      />
    </div>
  );
};
