import {useQueryClient} from '@tanstack/react-query';
import {ArrowDown, ArrowUp, Lock, Pencil, Plus, Trash2, Users} from 'lucide-react';
import {type FormEvent, useMemo, useState} from 'react';

import {
  getGetPlanQueryKey,
  useAddPlanStep,
  useDeletePlanStep,
  useUpdatePlanStep
} from '@API/Proxy/endpoints/plan/plan';
import type {PlanChangeTask, PlanStep, TaskKind} from '@API/Proxy/types';
import {TASK_KIND_META} from '@Plan/constants';

import {Badge} from '@components/ui/Badge';
import {Button} from '@components/ui/Button';
import {Dialog} from '@components/ui/Dialog';
import {Select} from '@components/ui/Select';
import {TextField} from '@components/ui/TextField';
import {toFaNumber} from '@utils/number';

import {getPlanEditErrorMessage} from './usePlanStepEdit';

const TASK_KIND_OPTIONS: Array<{id: TaskKind; label: string}> = [
  {id: 'lesson', label: TASK_KIND_META.lesson.label},
  {id: 'read', label: TASK_KIND_META.read.label},
  {id: 'exercise', label: TASK_KIND_META.exercise.label},
  {id: 'recap', label: TASK_KIND_META.recap.label}
];

const FIRST_UNFINISHED_KEY = '__first__';

export const TeamSourceEditBanner = () => (
  <div
    role="note"
    className="flex items-center gap-2.5 rounded-2xl border border-accent/30 bg-accent-soft/45 px-4 py-3 text-xs font-semibold text-ink"
  >
    <Users className="size-4 shrink-0 text-accent" aria-hidden="true" />
    <span>تغییرات برای همه‌ی اعضای گروه اعمال می‌شود</span>
  </div>
);

export type StepEditToolbarProps = {
  step: PlanStep;
  canMoveUp: boolean;
  canMoveDown: boolean;
  isBusy: boolean;
  onStartEdit: () => void;
  onMoveUp: () => void;
  onMoveDown: () => void;
  onRequestDelete: () => void;
};

export const StepEditToolbar = ({
  step,
  canMoveUp,
  canMoveDown,
  isBusy,
  onStartEdit,
  onMoveUp,
  onMoveDown,
  onRequestDelete
}: StepEditToolbarProps) => {
  if (step.status === 'done') {
    return (
      <Badge variant="neutral" className="shrink-0">
        <Lock className="size-3" aria-hidden="true" />
        قفل
      </Badge>
    );
  }

  return (
    <div className="flex shrink-0 items-center gap-1">
      <button
        type="button"
        disabled={isBusy}
        onClick={onStartEdit}
        aria-label={`ویرایش قدم ${step.title}`}
        title="ویرایش عنوان و توضیح"
        className="grid size-8 cursor-pointer place-items-center rounded-full border border-line bg-surface text-ink-soft transition outline-none hover:border-ink/40 hover:text-ink focus-visible:ring-2 focus-visible:ring-accent/40 disabled:cursor-not-allowed disabled:opacity-40"
      >
        <Pencil className="size-3.5" aria-hidden="true" />
      </button>

      <button
        type="button"
        disabled={isBusy || !canMoveUp}
        onClick={onMoveUp}
        aria-label={`انتقال قدم ${step.title} به بالا`}
        title="انتقال به بالا"
        className="grid size-8 cursor-pointer place-items-center rounded-full border border-line bg-surface text-ink-soft transition outline-none hover:border-ink/40 hover:text-ink focus-visible:ring-2 focus-visible:ring-accent/40 disabled:cursor-not-allowed disabled:opacity-40"
      >
        <ArrowUp className="size-3.5" aria-hidden="true" />
      </button>

      <button
        type="button"
        disabled={isBusy || !canMoveDown}
        onClick={onMoveDown}
        aria-label={`انتقال قدم ${step.title} به پایین`}
        title="انتقال به پایین"
        className="grid size-8 cursor-pointer place-items-center rounded-full border border-line bg-surface text-ink-soft transition outline-none hover:border-ink/40 hover:text-ink focus-visible:ring-2 focus-visible:ring-accent/40 disabled:cursor-not-allowed disabled:opacity-40"
      >
        <ArrowDown className="size-3.5" aria-hidden="true" />
      </button>

      <button
        type="button"
        disabled={isBusy}
        onClick={onRequestDelete}
        aria-label={`حذف قدم ${step.title}`}
        title="حذف قدم"
        className="grid size-8 cursor-pointer place-items-center rounded-full border border-line bg-surface text-danger transition outline-none hover:border-danger/50 hover:bg-danger-soft focus-visible:ring-2 focus-visible:ring-accent/40 disabled:cursor-not-allowed disabled:opacity-40"
      >
        <Trash2 className="size-3.5" aria-hidden="true" />
      </button>
    </div>
  );
};

export type InlineStepEditFormProps = {
  projectId: string;
  step: PlanStep;
  onDone: () => void;
};

export const InlineStepEditForm = ({projectId, step, onDone}: InlineStepEditFormProps) => {
  const queryClient = useQueryClient();
  const [title, setTitle] = useState(step.title);
  const [summary, setSummary] = useState(step.summary);
  const [validationError, setValidationError] = useState<string | null>(null);

  const updateStep = useUpdatePlanStep({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 200) {
          queryClient.setQueryData(getGetPlanQueryKey(projectId), {
            status: 200 as const,
            data: res.data,
            headers: res.headers
          });
          onDone();
        }
      }
    }
  });

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const trimmedTitle = title.trim();
    if (!trimmedTitle) {
      setValidationError('عنوان قدم نمی‌تواند خالی باشد.');
      return;
    }
    setValidationError(null);
    updateStep.mutate({
      stepId: step.id,
      data: {
        title: trimmedTitle,
        summary: summary.trim()
      }
    });
  };

  return (
    <form
      onSubmit={handleSubmit}
      className="flex flex-col gap-3 rounded-2xl border border-accent/40 bg-surface p-4"
      noValidate
    >
      <TextField
        label="عنوان قدم"
        value={title}
        onChange={(val) => {
          setTitle(val);
          if (validationError) setValidationError(null);
        }}
        maxLength={200}
        autoFocus
        errorMessage={validationError ?? undefined}
      />

      <div className="flex flex-col gap-1.5">
        <label htmlFor={`step-summary-${step.id}`} className="text-sm font-semibold text-ink-soft">
          توضیح کوتاه
        </label>
        <textarea
          id={`step-summary-${step.id}`}
          rows={2}
          maxLength={600}
          value={summary}
          onChange={(e) => setSummary(e.target.value)}
          className="rounded-2xl border-2 border-line bg-surface px-4 py-2.5 text-sm text-ink outline-none transition placeholder:text-ink-soft/60 focus:border-ink"
        />
      </div>

      {updateStep.error && (
        <p role="alert" className="rounded-xl bg-danger-soft px-3 py-2 text-xs font-medium text-danger">
          {getPlanEditErrorMessage(updateStep.error, 'ذخیره‌ی تغییرات انجام نشد.')}
        </p>
      )}

      <div className="flex items-center justify-end gap-2">
        <Button type="button" variant="ghost" size="sm" isDisabled={updateStep.isPending} onPress={onDone}>
          انصراف
        </Button>
        <Button type="submit" size="sm" isPending={updateStep.isPending}>
          ذخیره
        </Button>
      </div>
    </form>
  );
};

type DraftTask = {
  id: number;
  kind: TaskKind;
  title: string;
  minutes: string;
};

export type AddPlanStepDialogProps = {
  projectId: string;
  steps: PlanStep[];
  isOpen: boolean;
  onOpenChange: (isOpen: boolean) => void;
};

export const AddPlanStepDialog = ({projectId, steps, isOpen, onOpenChange}: AddPlanStepDialogProps) => {
  const queryClient = useQueryClient();
  const lastStepId = steps[steps.length - 1]?.id ?? FIRST_UNFINISHED_KEY;

  const [title, setTitle] = useState('');
  const [summary, setSummary] = useState('');
  const [afterStepKey, setAfterStepKey] = useState<string>(lastStepId);
  const [tasks, setTasks] = useState<DraftTask[]>([{id: 1, kind: 'lesson', title: '', minutes: '15'}]);
  const [nextTaskKey, setNextTaskKey] = useState(2);
  const [validationError, setValidationError] = useState<string | null>(null);

  const insertOptions = useMemo(
    () => [
      {id: FIRST_UNFINISHED_KEY, label: 'ابتدای قدم‌های باقی‌مانده'},
      ...steps.map((s) => ({
        id: s.id,
        label: `بعد از قدم ${toFaNumber(s.position)}: ${s.title}`
      }))
    ],
    [steps]
  );

  const addStep = useAddPlanStep({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 201) {
          queryClient.setQueryData(getGetPlanQueryKey(projectId), {
            status: 200 as const,
            data: res.data,
            headers: res.headers
          });
          onOpenChange(false);
        }
      }
    }
  });

  const handleOpenChange = (open: boolean) => {
    if (open) {
      setTitle('');
      setSummary('');
      setAfterStepKey(steps[steps.length - 1]?.id ?? FIRST_UNFINISHED_KEY);
      setTasks([{id: 1, kind: 'lesson', title: '', minutes: '15'}]);
      setNextTaskKey(2);
      setValidationError(null);
      addStep.reset();
    }
    onOpenChange(open);
  };

  const handleAddTaskRow = () => {
    if (tasks.length >= 8) return;
    setTasks((prev) => [...prev, {id: nextTaskKey, kind: 'exercise', title: '', minutes: '15'}]);
    setNextTaskKey((k) => k + 1);
  };

  const handleRemoveTaskRow = (id: number) => {
    if (tasks.length <= 1) return;
    setTasks((prev) => prev.filter((t) => t.id !== id));
  };

  const handleUpdateTask = (id: number, patch: Partial<DraftTask>) => {
    setTasks((prev) => prev.map((t) => (t.id === id ? {...t, ...patch} : t)));
    if (validationError) setValidationError(null);
  };

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const trimmedTitle = title.trim();
    if (!trimmedTitle) {
      setValidationError('عنوان قدم را وارد کنید.');
      return;
    }

    const parsedTasks: PlanChangeTask[] = [];
    for (const task of tasks) {
      const taskTitle = task.title.trim();
      const minutes = Number(task.minutes);
      if (!taskTitle) {
        setValidationError('عنوان همه‌ی کارها را وارد کنید.');
        return;
      }
      if (!Number.isFinite(minutes) || minutes < 1) {
        setValidationError('مدت زمان هر کار باید حداقل ۱ دقیقه باشد.');
        return;
      }
      parsedTasks.push({kind: task.kind, title: taskTitle, minutes: Math.round(minutes)});
    }

    setValidationError(null);
    addStep.mutate({
      projectId,
      data: {
        title: trimmedTitle,
        summary: summary.trim() || undefined,
        afterStepId: afterStepKey === FIRST_UNFINISHED_KEY ? null : afterStepKey,
        tasks: parsedTasks
      }
    });
  };

  return (
    <Dialog
      isOpen={isOpen}
      onOpenChange={handleOpenChange}
      title="افزودن قدم تازه"
      description="عنوان، جایگاه و کارهای این قدم را مشخص کنید."
      className="max-h-[90dvh] max-w-xl overflow-y-auto"
    >
      <form onSubmit={handleSubmit} className="flex flex-col gap-4" noValidate>
        <TextField
          label="عنوان قدم"
          placeholder="مثلاً آشنایی با الگوی Optimistic Updates"
          value={title}
          onChange={(val) => {
            setTitle(val);
            if (validationError) setValidationError(null);
          }}
          maxLength={200}
          autoFocus
        />

        <div className="flex flex-col gap-1.5">
          <label htmlFor="new-step-summary" className="text-sm font-semibold text-ink-soft">
            توضیح کوتاه (اختیاری)
          </label>
          <textarea
            id="new-step-summary"
            rows={2}
            maxLength={600}
            value={summary}
            onChange={(e) => setSummary(e.target.value)}
            placeholder="در یک یا دو جمله هدف این قدم را بنویسید"
            className="rounded-2xl border-2 border-line bg-surface px-4 py-2.5 text-sm text-ink outline-none transition placeholder:text-ink-soft/60 focus:border-ink"
          />
        </div>

        <Select label="جایگاه درج" options={insertOptions} value={afterStepKey} onChange={setAfterStepKey} />

        <div className="flex flex-col gap-3 border-t border-line pt-4">
          <div className="flex items-center justify-between gap-2">
            <span className="text-sm font-bold text-ink">کارهای این قدم ({toFaNumber(tasks.length)})</span>
            {tasks.length < 8 && (
              <Button type="button" variant="ghost" size="sm" onPress={handleAddTaskRow}>
                <Plus className="size-3.5" aria-hidden="true" />
                افزودن کار
              </Button>
            )}
          </div>

          <div className="flex flex-col gap-3">
            {tasks.map((task, idx) => (
              <div
                key={task.id}
                className="flex flex-col gap-2.5 rounded-2xl border border-line bg-paper/60 p-3.5"
              >
                <div className="flex items-center justify-between gap-2">
                  <span className="text-xs font-bold text-ink-soft">کار {toFaNumber(idx + 1)}</span>
                  {tasks.length > 1 && (
                    <button
                      type="button"
                      onClick={() => handleRemoveTaskRow(task.id)}
                      aria-label={`حذف کار ${toFaNumber(idx + 1)}`}
                      className="inline-flex cursor-pointer items-center gap-1 rounded-full px-2 py-1 text-xs font-semibold text-danger hover:bg-danger-soft"
                    >
                      <Trash2 className="size-3" aria-hidden="true" />
                      حذف
                    </button>
                  )}
                </div>

                <div className="grid gap-2.5 sm:grid-cols-[8.5rem_minmax(0,1fr)_5.5rem]">
                  <Select
                    label="نوع"
                    options={TASK_KIND_OPTIONS}
                    value={task.kind}
                    onChange={(val) => handleUpdateTask(task.id, {kind: val as TaskKind})}
                    className="gap-1 [&_button]:h-10 [&_button]:rounded-xl [&_button]:px-3 [&_button]:text-xs [&_label]:text-xs"
                  />

                  <TextField
                    label="عنوان کار"
                    placeholder="مثلاً مطالعه‌ی بخش کش"
                    value={task.title}
                    onChange={(val) => handleUpdateTask(task.id, {title: val})}
                    className="gap-1 [&_input]:h-10 [&_input]:rounded-xl [&_input]:px-3 [&_input]:text-sm [&_label]:text-xs"
                  />

                  <TextField
                    label="دقیقه"
                    type="number"
                    inputMode="numeric"
                    ltr
                    value={task.minutes}
                    onChange={(val) => handleUpdateTask(task.id, {minutes: val})}
                    className="gap-1 [&_input]:h-10 [&_input]:rounded-xl [&_input]:px-3 [&_input]:text-sm [&_label]:text-xs"
                  />
                </div>
              </div>
            ))}
          </div>
        </div>

        {(validationError || addStep.error) && (
          <p role="alert" className="rounded-xl bg-danger-soft px-3.5 py-2.5 text-sm font-medium text-danger">
            {validationError ?? getPlanEditErrorMessage(addStep.error, 'افزودن قدم انجام نشد.')}
          </p>
        )}

        <div className="flex items-center justify-end gap-2 pt-1">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            isDisabled={addStep.isPending}
            onPress={() => onOpenChange(false)}
          >
            انصراف
          </Button>
          <Button type="submit" size="sm" isPending={addStep.isPending}>
            افزودن قدم
          </Button>
        </div>
      </form>
    </Dialog>
  );
};

export type DeletePlanStepDialogProps = {
  projectId: string;
  step: PlanStep | null;
  onClose: () => void;
};

export const DeletePlanStepDialog = ({projectId, step, onClose}: DeletePlanStepDialogProps) => {
  const queryClient = useQueryClient();

  const deleteStep = useDeletePlanStep({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 200) {
          queryClient.setQueryData(getGetPlanQueryKey(projectId), {
            status: 200 as const,
            data: res.data,
            headers: res.headers
          });
          onClose();
        }
      }
    }
  });

  const handleOpenChange = (open: boolean) => {
    if (!open) {
      deleteStep.reset();
      onClose();
    }
  };

  return (
    <Dialog
      isOpen={Boolean(step)}
      onOpenChange={handleOpenChange}
      title="حذف قدم از برنامه"
      description={
        <>
          آیا از حذف قدم <strong className="text-ink">{step?.title}</strong> مطمئن هستید؟ این عمل قابل بازگشت
          نیست.
        </>
      }
    >
      <div className="flex flex-col gap-4">
        {deleteStep.error && (
          <p role="alert" className="rounded-xl bg-danger-soft px-3.5 py-2.5 text-sm font-medium text-danger">
            {getPlanEditErrorMessage(deleteStep.error, 'حذف قدم انجام نشد.')}
          </p>
        )}
        <div className="flex items-center justify-end gap-2">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            isDisabled={deleteStep.isPending}
            onPress={() => handleOpenChange(false)}
          >
            انصراف
          </Button>
          <Button
            type="button"
            size="sm"
            isPending={deleteStep.isPending}
            onPress={() => {
              if (!step) return;
              deleteStep.mutate({stepId: step.id});
            }}
            className="bg-danger text-white hover:bg-danger/90"
          >
            حذف قدم
          </Button>
        </div>
      </div>
    </Dialog>
  );
};
