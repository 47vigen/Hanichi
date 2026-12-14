import {useQueryClient} from '@tanstack/react-query';
import {Link, useNavigate} from '@tanstack/react-router';
import {
  AlertCircle,
  ArrowRight,
  Check,
  Compass,
  Loader2,
  MoreVertical,
  Pencil,
  RefreshCw,
  Trash2,
  X
} from 'lucide-react';
import {type FormEvent, useEffect, useRef, useState} from 'react';

import {getGetPlanQueryKey, useCreatePlan} from '@API/Proxy/endpoints/plan/plan';
import {
  getGetProjectQueryKey,
  getListProjectsQueryKey,
  useDeleteProject,
  useUpdateProject
} from '@API/Proxy/endpoints/projects/projects';
import type {Plan, Project} from '@API/Proxy/types';
import {PlanErrorAlert} from '@Plan/components/PlanErrorAlert';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Dialog} from '@components/ui/Dialog';
import {ApiError} from '@libs/Http';

export type ProjectHeaderProps = {
  project: Project;
  hasCompletedAssessment?: boolean;
  canRebuildPlan?: boolean;
  onPlanCreated?: (plan: Plan, headers: Headers) => void;
};

export const ProjectHeader = ({
  project,
  hasCompletedAssessment = false,
  canRebuildPlan = false,
  onPlanCreated
}: ProjectHeaderProps) => {
  const navigate = useNavigate();
  const queryClient = useQueryClient();

  const [isEditingTitle, setIsEditingTitle] = useState(false);
  const [titleDraft, setTitleDraft] = useState(project.title);
  const [renameError, setRenameError] = useState<string | null>(null);

  const [isMenuOpen, setIsMenuOpen] = useState(false);
  const [isDeleteOpen, setIsDeleteOpen] = useState(false);
  const [deleteError, setDeleteError] = useState<string | null>(null);

  const [isRebuildOpen, setIsRebuildOpen] = useState(false);

  const menuRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLInputElement>(null);

  const updateProject = useUpdateProject();
  const deleteProject = useDeleteProject();
  const rebuildPlan = useCreatePlan({
    mutation: {
      onSuccess: async (res) => {
        if (res.status === 202) {
          onPlanCreated?.(res.data, res.headers);
          setIsRebuildOpen(false);
          await Promise.all([
            queryClient.invalidateQueries({queryKey: ['/api/today']}),
            queryClient.invalidateQueries({queryKey: getGetProjectQueryKey(project.id)}),
            queryClient.invalidateQueries({queryKey: getListProjectsQueryKey()})
          ]);
        }
      }
    }
  });

  useEffect(() => {
    if (isEditingTitle) {
      inputRef.current?.focus();
      inputRef.current?.select();
    }
  }, [isEditingTitle]);

  useEffect(() => {
    if (!isMenuOpen) return;
    const handlePointerDown = (event: MouseEvent) => {
      if (menuRef.current && !menuRef.current.contains(event.target as Node)) {
        setIsMenuOpen(false);
      }
    };
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') setIsMenuOpen(false);
    };
    document.addEventListener('mousedown', handlePointerDown);
    document.addEventListener('keydown', handleKeyDown);
    return () => {
      document.removeEventListener('mousedown', handlePointerDown);
      document.removeEventListener('keydown', handleKeyDown);
    };
  }, [isMenuOpen]);

  const startEditing = () => {
    setIsMenuOpen(false);
    setTitleDraft(project.title);
    setRenameError(null);
    setIsEditingTitle(true);
  };

  const cancelEditing = () => {
    setIsEditingTitle(false);
    setTitleDraft(project.title);
    setRenameError(null);
  };

  const handleRenameSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const trimmed = titleDraft.trim();
    if (!trimmed) {
      setRenameError('عنوان پروژه نمی‌تواند خالی باشد.');
      return;
    }
    if (trimmed === project.title) {
      setIsEditingTitle(false);
      return;
    }

    setRenameError(null);
    try {
      await updateProject.mutateAsync({projectId: project.id, data: {title: trimmed}});
      await Promise.all([
        queryClient.invalidateQueries({queryKey: getGetProjectQueryKey(project.id)}),
        queryClient.invalidateQueries({queryKey: getListProjectsQueryKey()}),
        queryClient.invalidateQueries({queryKey: ['/api/today']})
      ]);
      setIsEditingTitle(false);
    } catch (err) {
      setRenameError(err instanceof ApiError ? err.message : 'تغییر نام انجام نشد.');
    }
  };

  const handleDeleteConfirm = async () => {
    setDeleteError(null);
    try {
      await deleteProject.mutateAsync({projectId: project.id});
      queryClient.removeQueries({queryKey: getGetProjectQueryKey(project.id)});
      queryClient.removeQueries({queryKey: getGetPlanQueryKey(project.id)});
      await Promise.all([
        queryClient.invalidateQueries({queryKey: getListProjectsQueryKey()}),
        queryClient.invalidateQueries({queryKey: ['/api/today']})
      ]);
      setIsDeleteOpen(false);
      await navigate({to: '/'});
    } catch (err) {
      setDeleteError(err instanceof ApiError ? err.message : 'حذف پروژه انجام نشد.');
    }
  };

  return (
    <header className="flex flex-col gap-3">
      <div className="flex items-center justify-between gap-4">
        <Link
          to="/"
          className="inline-flex items-center gap-1.5 text-sm font-semibold text-ink-soft transition hover:text-ink"
        >
          <ArrowRight className="size-4" />
          امروز
        </Link>

        <div ref={menuRef} className="relative">
          <button
            type="button"
            onClick={() => setIsMenuOpen((prev) => !prev)}
            aria-label="منوی پروژه"
            aria-expanded={isMenuOpen}
            className="grid size-9 cursor-pointer place-items-center rounded-full text-ink-soft transition outline-none hover:bg-ink/5 hover:text-ink focus-visible:ring-4 focus-visible:ring-accent/30"
          >
            <MoreVertical className="size-5" />
          </button>

          {isMenuOpen && (
            <div
              role="menu"
              className="absolute end-0 top-11 z-20 min-w-52 rounded-2xl border border-line bg-surface p-1.5 shadow-lg"
            >
              <button
                type="button"
                role="menuitem"
                onClick={startEditing}
                className="flex w-full cursor-pointer items-center gap-2.5 rounded-xl px-3 py-2 text-sm font-semibold text-ink transition hover:bg-paper"
              >
                <Pencil className="size-4 text-ink-soft" />
                تغییر نام
              </button>

              {hasCompletedAssessment && (
                <Link
                  to="/projects/$projectId/assessment"
                  params={{projectId: project.id}}
                  role="menuitem"
                  onClick={() => setIsMenuOpen(false)}
                  className="flex w-full items-center gap-2.5 rounded-xl px-3 py-2 text-sm font-semibold text-ink transition hover:bg-paper"
                >
                  <Compass className="size-4 text-ink-soft" />
                  نتیجه‌ی تعیین سطح
                </Link>
              )}

              {canRebuildPlan && (
                <button
                  type="button"
                  role="menuitem"
                  onClick={() => {
                    setIsMenuOpen(false);
                    rebuildPlan.reset();
                    setIsRebuildOpen(true);
                  }}
                  className="flex w-full cursor-pointer items-center gap-2.5 rounded-xl px-3 py-2 text-sm font-semibold text-ink transition hover:bg-paper"
                >
                  <RefreshCw className="size-4 text-ink-soft" />
                  ساختن دوباره‌ی برنامه
                </button>
              )}

              <div className="my-1 border-t border-line/70" />

              <button
                type="button"
                role="menuitem"
                onClick={() => {
                  setIsMenuOpen(false);
                  setDeleteError(null);
                  setIsDeleteOpen(true);
                }}
                className="flex w-full cursor-pointer items-center gap-2.5 rounded-xl px-3 py-2 text-sm font-semibold text-danger transition hover:bg-red-50"
              >
                <Trash2 className="size-4" />
                حذف پروژه
              </button>
            </div>
          )}
        </div>
      </div>

      <div className="flex flex-col gap-2">
        {isEditingTitle ? (
          <form onSubmit={handleRenameSubmit} className="flex flex-col gap-2">
            <div className="flex flex-wrap items-center gap-2">
              <input
                ref={inputRef}
                type="text"
                value={titleDraft}
                maxLength={120}
                dir="rtl"
                disabled={updateProject.isPending}
                onChange={(event) => setTitleDraft(event.target.value)}
                onKeyDown={(event) => {
                  if (event.key === 'Escape') cancelEditing();
                }}
                aria-label="عنوان پروژه"
                className="min-w-0 flex-1 rounded-2xl border-2 border-ink bg-surface px-4 py-2 text-xl font-black text-ink outline-none sm:text-2xl"
              />
              <Button type="submit" size="sm" isDisabled={updateProject.isPending}>
                {updateProject.isPending ? (
                  <Loader2 className="size-4 animate-spin" />
                ) : (
                  <Check className="size-4" />
                )}
                ذخیره
              </Button>
              <Button
                type="button"
                variant="ghost"
                size="sm"
                isDisabled={updateProject.isPending}
                onPress={cancelEditing}
              >
                <X className="size-4" />
                انصراف
              </Button>
            </div>
            {renameError && <p className="text-sm text-danger">{renameError}</p>}
          </form>
        ) : (
          <div className="flex flex-wrap items-center gap-2">
            <h1 className="text-3xl font-black tracking-tight text-ink sm:text-4xl">
              <BidiText>{project.title}</BidiText>
            </h1>
            <button
              type="button"
              onClick={startEditing}
              aria-label="ویرایش عنوان پروژه"
              title="ویرایش عنوان"
              className="grid size-8 cursor-pointer place-items-center rounded-full text-ink-soft/70 transition outline-none hover:bg-ink/5 hover:text-ink focus-visible:ring-4 focus-visible:ring-accent/30"
            >
              <Pencil className="size-4" />
            </button>
          </div>
        )}

        <p className="max-w-prose text-base leading-relaxed text-ink-soft">
          <BidiText>{project.goal}</BidiText>
        </p>
      </div>

      {/* Confirm rebuild plan dialog */}
      <Dialog
        isOpen={isRebuildOpen}
        onOpenChange={(open) => {
          if (!open) rebuildPlan.reset();
          setIsRebuildOpen(open);
        }}
        title="ساختن دوباره‌ی برنامه؟"
        description="برنامه‌ی فعلی جایگزین می‌شود و پیشرفت قدم‌های انجام‌شده از صفر شروع خواهد شد."
      >
        {rebuildPlan.error && <PlanErrorAlert error={rebuildPlan.error} projectId={project.id} />}
        <div className="flex flex-wrap justify-end gap-2">
          <Button
            type="button"
            variant="ghost"
            size="md"
            isDisabled={rebuildPlan.isPending}
            onPress={() => setIsRebuildOpen(false)}
          >
            انصراف
          </Button>
          <Button
            type="button"
            variant="accent"
            size="md"
            isDisabled={rebuildPlan.isPending}
            onPress={() => rebuildPlan.mutate({projectId: project.id})}
          >
            {rebuildPlan.isPending && <Loader2 className="size-4 animate-spin" />}
            بله، دوباره بساز
          </Button>
        </div>
      </Dialog>

      {/* Confirm delete project dialog */}
      <Dialog
        isOpen={isDeleteOpen}
        onOpenChange={setIsDeleteOpen}
        title="حذف پروژه؟"
        description="با حذف این پروژه، همه‌ی منابع، برنامه‌ی یادگیری و پیشرفت آن برای همیشه پاک می‌شوند."
      >
        {deleteError && (
          <div className="flex items-start gap-2 rounded-2xl border border-danger/20 bg-red-50 px-4 py-3 text-sm text-danger">
            <AlertCircle className="mt-0.5 size-4 shrink-0" />
            <span>{deleteError}</span>
          </div>
        )}
        <div className="flex flex-wrap justify-end gap-2">
          <Button
            type="button"
            variant="ghost"
            size="md"
            isDisabled={deleteProject.isPending}
            onPress={() => setIsDeleteOpen(false)}
          >
            انصراف
          </Button>
          <Button
            type="button"
            size="md"
            isDisabled={deleteProject.isPending}
            onPress={() => void handleDeleteConfirm()}
            className="bg-danger text-white hover:bg-danger/90"
          >
            {deleteProject.isPending && <Loader2 className="size-4 animate-spin" />}
            حذف همیشگی
          </Button>
        </div>
      </Dialog>
    </header>
  );
};
