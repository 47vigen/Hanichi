import {useQueryClient} from '@tanstack/react-query';
import {BookHeart, Check, Loader2, Pencil, X} from 'lucide-react';
import {useMemo, useState} from 'react';

import {
  getListReflectionsQueryKey,
  useListReflections,
  useSaveReflection
} from '@API/Proxy/endpoints/learner/learner';
import type {ProjectSummary} from '@API/Proxy/types';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Select, type SelectOption} from '@components/ui/Select';
import {daysAgoIsoDate, getUserTimeZone} from '@utils/date';

import {LearnerErrorAlert} from './LearnerErrorAlert';

const GENERAL_PROJECT_VALUE = '__general__';

export type TodayReflectionCardProps = {
  todayDate?: string;
  projects: ProjectSummary[];
};

/** Compact «امروز چی یاد گرفتم؟» reflection card on the Today (Home) page. */
export const TodayReflectionCard = ({todayDate, projects}: TodayReflectionCardProps) => {
  const queryClient = useQueryClient();
  const tz = useMemo(() => getUserTimeZone(), []);
  const dateKey = todayDate ?? daysAgoIsoDate(0);

  const reflectionsQuery = useListReflections({from: dateKey, to: dateKey}, {query: {staleTime: 60_000}});

  const todayReflections = useMemo(
    () => (reflectionsQuery.data?.status === 200 ? reflectionsQuery.data.data.items : []),
    [reflectionsQuery.data]
  );

  const [selectedProject, setSelectedProject] = useState<string>(GENERAL_PROJECT_VALUE);
  const [isEditing, setIsEditing] = useState(false);
  const [draft, setDraft] = useState('');

  const targetProjectId = selectedProject === GENERAL_PROJECT_VALUE ? null : selectedProject;

  const existingForSelection = useMemo(
    () => todayReflections.find((item) => (item.projectId ?? null) === targetProjectId) ?? null,
    [todayReflections, targetProjectId]
  );

  const saveMutation = useSaveReflection({
    mutation: {
      onSuccess: async () => {
        await queryClient.invalidateQueries({queryKey: getListReflectionsQueryKey()});
        setIsEditing(false);
      }
    }
  });

  const projectOptions = useMemo<SelectOption[]>(() => {
    const opts: SelectOption[] = [{id: GENERAL_PROJECT_VALUE, label: 'عمومی (بدون پروژه)'}];
    for (const p of projects) {
      opts.push({id: p.id, label: p.title});
    }
    return opts;
  }, [projects]);

  const handleProjectChange = (next: string) => {
    setSelectedProject(next);
    setIsEditing(false);
    setDraft('');
    saveMutation.reset();
  };

  const handleStartEdit = () => {
    setDraft(existingForSelection?.text ?? '');
    setIsEditing(true);
    saveMutation.reset();
  };

  const handleSubmit = (event: React.FormEvent) => {
    event.preventDefault();
    const trimmed = draft.trim();
    if (!trimmed || saveMutation.isPending) return;
    saveMutation.mutate({
      data: {
        text: trimmed,
        projectId: targetProjectId,
        tz
      }
    });
  };

  const showForm = !existingForSelection || isEditing;

  return (
    <Card className="flex flex-col gap-3.5 p-5">
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <BookHeart className="size-4 text-accent" aria-hidden="true" />
          <h2 className="text-sm font-black text-ink">امروز چی یاد گرفتم؟</h2>
        </div>

        {existingForSelection && !isEditing && (
          <button
            type="button"
            onClick={handleStartEdit}
            aria-label="ویرایش بازتاب امروز"
            className="inline-flex h-7 cursor-pointer items-center gap-1 rounded-full px-2.5 text-xs font-semibold text-ink-soft transition outline-none hover:bg-ink/5 hover:text-ink focus-visible:ring-2 focus-visible:ring-accent/40"
          >
            <Pencil className="size-3" />
            ویرایش
          </button>
        )}
      </div>

      {projects.length > 0 && (
        <Select
          label="پروژه (اختیاری)"
          options={projectOptions}
          value={selectedProject}
          onChange={handleProjectChange}
          isDisabled={saveMutation.isPending}
        />
      )}

      {showForm ? (
        <form onSubmit={handleSubmit} className="flex flex-col gap-3">
          <textarea
            rows={2}
            maxLength={1000}
            dir="rtl"
            value={draft}
            disabled={saveMutation.isPending}
            onChange={(event) => setDraft(event.target.value)}
            placeholder="در یک جمله بنویس امروز چه نکته‌ای برایت روشن شد…"
            aria-label="امروز چی یاد گرفتم؟"
            className="w-full resize-none rounded-2xl border-2 border-line bg-paper px-3.5 py-2.5 text-sm leading-relaxed text-ink outline-none transition placeholder:text-ink-soft/60 focus:border-ink disabled:opacity-50"
          />

          {saveMutation.error && <LearnerErrorAlert error={saveMutation.error} />}

          <div className="flex items-center justify-end gap-2">
            {existingForSelection && (
              <Button
                type="button"
                variant="ghost"
                size="sm"
                isDisabled={saveMutation.isPending}
                onPress={() => {
                  setIsEditing(false);
                  setDraft('');
                }}
              >
                <X className="size-3.5" />
                انصراف
              </Button>
            )}
            <Button
              type="submit"
              variant="primary"
              size="sm"
              isDisabled={saveMutation.isPending || draft.trim().length === 0}
            >
              {saveMutation.isPending ? (
                <Loader2 className="size-3.5 animate-spin" />
              ) : (
                <Check className="size-3.5" />
              )}
              ذخیره
            </Button>
          </div>
        </form>
      ) : (
        <div className="flex flex-col gap-1.5 rounded-2xl border border-line/70 bg-paper/60 px-3.5 py-3">
          <p className="text-sm leading-relaxed text-ink">
            <BidiText>{existingForSelection.text}</BidiText>
          </p>
          <span className="inline-flex items-center gap-1 text-[11px] font-semibold text-success">
            <Check className="size-3" aria-hidden="true" />
            ثبت شد
          </span>
        </div>
      )}
    </Card>
  );
};
