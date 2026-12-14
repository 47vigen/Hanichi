import {useQueryClient} from '@tanstack/react-query';
import {Loader2, Plus} from 'lucide-react';
import {useMemo, useState} from 'react';

import {getGetLearnerMemoryQueryKey, useCreateMemoryItem} from '@API/Proxy/endpoints/learner/learner';
import type {MemoryItemKind, ProjectSummary} from '@API/Proxy/types';

import {Button} from '@components/ui/Button';
import {Dialog} from '@components/ui/Dialog';
import {Select, type SelectOption} from '@components/ui/Select';
import {toFaNumber} from '@utils/number';

import {MEMORY_ITEM_KIND_META, MEMORY_ITEM_KIND_ORDER} from '../constants';
import {LearnerErrorAlert} from './LearnerErrorAlert';

const NO_PROJECT_VALUE = '__none__';

const KIND_OPTIONS: SelectOption[] = MEMORY_ITEM_KIND_ORDER.map((kind) => ({
  id: kind,
  label: MEMORY_ITEM_KIND_META[kind].label,
  description: MEMORY_ITEM_KIND_META[kind].description
}));

export type AddMemoryItemDialogProps = {
  isOpen: boolean;
  onOpenChange: (isOpen: boolean) => void;
  projects: ProjectSummary[];
};

/** Dialog to manually add a fact to the learner's memory (source: `user`). */
export const AddMemoryItemDialog = ({isOpen, onOpenChange, projects}: AddMemoryItemDialogProps) => {
  const queryClient = useQueryClient();
  const [kind, setKind] = useState<MemoryItemKind>('preference');
  const [text, setText] = useState('');
  const [projectId, setProjectId] = useState<string>(NO_PROJECT_VALUE);

  const createMutation = useCreateMemoryItem({
    mutation: {
      onSuccess: async () => {
        await queryClient.invalidateQueries({queryKey: getGetLearnerMemoryQueryKey()});
        setText('');
        setProjectId(NO_PROJECT_VALUE);
        onOpenChange(false);
      }
    }
  });

  const projectOptions = useMemo<SelectOption[]>(() => {
    const opts: SelectOption[] = [{id: NO_PROJECT_VALUE, label: 'عمومی (همه‌ی پروژه‌ها)'}];
    for (const p of projects) {
      opts.push({id: p.id, label: p.title});
    }
    return opts;
  }, [projects]);

  const handleSubmit = (event: React.FormEvent) => {
    event.preventDefault();
    const trimmed = text.trim();
    if (!trimmed || createMutation.isPending) return;
    createMutation.mutate({
      data: {
        kind,
        text: trimmed,
        projectId: projectId === NO_PROJECT_VALUE ? null : projectId
      }
    });
  };

  return (
    <Dialog
      isOpen={isOpen}
      onOpenChange={(open) => {
        if (!open) createMutation.reset();
        onOpenChange(open);
      }}
      title="افزودن به حافظه‌ی من"
      description="نکته‌هایی که خودت اضافه می‌کنی در همه‌ی پاسخ‌های هنی لحاظ می‌شوند و خودکار حذف نمی‌شوند."
    >
      <form onSubmit={handleSubmit} className="flex flex-col gap-4">
        <Select
          label="دسته"
          options={KIND_OPTIONS}
          value={kind}
          onChange={(val) => setKind(val as MemoryItemKind)}
          isDisabled={createMutation.isPending}
        />

        <div className="flex flex-col gap-2">
          <div className="flex items-center justify-between gap-2">
            <label htmlFor="add-memory-text" className="text-sm font-semibold text-ink-soft">
              چه چیزی را هنی یادش بماند؟
            </label>
            <span className="text-xs text-ink-soft">{toFaNumber(text.length)} / ۳۰۰</span>
          </div>
          <textarea
            id="add-memory-text"
            rows={3}
            maxLength={300}
            dir="rtl"
            value={text}
            disabled={createMutation.isPending}
            onChange={(event) => setText(event.target.value)}
            placeholder="مثلاً: توضیح‌ها را با مثال‌های کوتاه و واقعی دوست دارم، یا در closureها هنوز مطمئن نیستم…"
            className="w-full resize-y rounded-2xl border-2 border-line bg-paper px-4 py-3 text-sm leading-relaxed text-ink outline-none transition placeholder:text-ink-soft/60 focus:border-ink disabled:opacity-50"
          />
        </div>

        {projects.length > 0 && (
          <Select
            label="پروژه‌ی مرتبط (اختیاری)"
            options={projectOptions}
            value={projectId}
            onChange={setProjectId}
            isDisabled={createMutation.isPending}
          />
        )}

        {createMutation.error && <LearnerErrorAlert error={createMutation.error} />}

        <div className="flex items-center justify-end gap-2 pt-2">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            isDisabled={createMutation.isPending}
            onPress={() => onOpenChange(false)}
          >
            انصراف
          </Button>
          <Button
            type="submit"
            variant="primary"
            size="sm"
            isDisabled={createMutation.isPending || text.trim().length === 0}
          >
            {createMutation.isPending ? (
              <Loader2 className="size-4 animate-spin" />
            ) : (
              <Plus className="size-4" />
            )}
            ذخیره در حافظه
          </Button>
        </div>
      </form>
    </Dialog>
  );
};
