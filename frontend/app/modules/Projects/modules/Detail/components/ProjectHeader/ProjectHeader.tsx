import {useQueryClient} from '@tanstack/react-query';
import {Link, useNavigate} from '@tanstack/react-router';
import {
  AlertCircle,
  Check,
  Compass,
  Flag,
  Loader2,
  MoreVertical,
  Pencil,
  Pin,
  PinOff,
  RefreshCw,
  Trash2,
  Users,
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
import {getGetTodayQueryKey} from '@API/Proxy/endpoints/today/today';
import type {Plan, PriorityLevel, Project} from '@API/Proxy/types';
import {PlanErrorAlert} from '@Plan/components/PlanErrorAlert';
import {
  HIGH_IMPORTANCE_BADGE,
  HIGH_URGENCY_BADGE,
  IMPORTANCE_OPTIONS,
  PRIORITY_HINT,
  URGENCY_OPTIONS
} from '@Projects/priorityMeta';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Chip} from '@components/ui/Chip';
import {Dialog} from '@components/ui/Dialog';
import {PageTitle} from '@components/ui/PageTitle';
import {ApiError} from '@libs/Http';

import {ConvertProjectToGroupDialog} from './ConvertProjectToGroupDialog';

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

  const [isPriorityOpen, setIsPriorityOpen] = useState(false);
  const [urgencyDraft, setUrgencyDraft] = useState<PriorityLevel>(project.urgency);
  const [importanceDraft, setImportanceDraft] = useState<PriorityLevel>(project.importance);
  const [priorityError, setPriorityError] = useState<string | null>(null);

  const [isRebuildOpen, setIsRebuildOpen] = useState(false);
  const [isConvertOpen, setIsConvertOpen] = useState(false);
  const [isGoalExpanded, setIsGoalExpanded] = useState(false);
  const isLongGoal = project.goal.trim().length > 140 || project.goal.includes('\n');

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
            queryClient.invalidateQueries({queryKey: getGetTodayQueryKey()}),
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
        queryClient.invalidateQueries({queryKey: getGetTodayQueryKey()})
      ]);
      setIsEditingTitle(false);
    } catch (err) {
      setRenameError(err instanceof ApiError ? err.message : 'تغییر نام انجام نشد.');
    }
  };

  const handleTogglePin = async () => {
    setIsMenuOpen(false);
    try {
      await updateProject.mutateAsync({projectId: project.id, data: {pinned: !project.pinned}});
      await Promise.all([
        queryClient.invalidateQueries({queryKey: getGetProjectQueryKey(project.id)}),
        queryClient.invalidateQueries({queryKey: getListProjectsQueryKey()})
      ]);
    } catch {
      // Pin state stays synced with server data on failure.
    }
  };

  const openPriorityDialog = () => {
    setIsMenuOpen(false);
    setUrgencyDraft(project.urgency);
    setImportanceDraft(project.importance);
    setPriorityError(null);
    setIsPriorityOpen(true);
  };

  const handlePrioritySave = async () => {
    if (urgencyDraft === project.urgency && importanceDraft === project.importance) {
      setIsPriorityOpen(false);
      return;
    }

    setPriorityError(null);
    try {
      await updateProject.mutateAsync({
        projectId: project.id,
        data: {urgency: urgencyDraft, importance: importanceDraft}
      });
      await Promise.all([
        queryClient.invalidateQueries({queryKey: getGetProjectQueryKey(project.id)}),
        queryClient.invalidateQueries({queryKey: getListProjectsQueryKey()}),
        queryClient.invalidateQueries({queryKey: getGetTodayQueryKey()})
      ]);
      setIsPriorityOpen(false);
    } catch (err) {
      setPriorityError(err instanceof ApiError ? err.message : 'ذخیره‌ی اولویت انجام نشد.');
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
        queryClient.invalidateQueries({queryKey: getGetTodayQueryKey()})
      ]);
      setIsDeleteOpen(false);
      await navigate({to: '/'});
    } catch (err) {
      setDeleteError(err instanceof ApiError ? err.message : 'حذف پروژه انجام نشد.');
    }
  };

  const menuButton = (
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

          <button
            type="button"
            role="menuitem"
            onClick={openPriorityDialog}
            className="flex w-full cursor-pointer items-center gap-2.5 rounded-xl px-3 py-2 text-sm font-semibold text-ink transition hover:bg-paper"
          >
            <Flag className="size-4 text-ink-soft" />
            تنظیم اولویت
          </button>

          <button
            type="button"
            role="menuitem"
            disabled={updateProject.isPending}
            onClick={() => void handleTogglePin()}
            className="flex w-full cursor-pointer items-center gap-2.5 rounded-xl px-3 py-2 text-sm font-semibold text-ink transition hover:bg-paper disabled:opacity-50"
          >
            {project.pinned ? (
              <>
                <PinOff className="size-4 text-ink-soft" />
                برداشتن پین از منو
              </>
            ) : (
              <>
                <Pin className="size-4 text-ink-soft" />
                پین کردن در منو
              </>
            )}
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

          <button
            type="button"
            role="menuitem"
            onClick={() => {
              setIsMenuOpen(false);
              setIsConvertOpen(true);
            }}
            className="flex w-full cursor-pointer items-center gap-2.5 rounded-xl px-3 py-2 text-sm font-semibold text-ink transition hover:bg-paper"
          >
            <Users className="size-4 text-ink-soft" />
            تبدیل به گروه
          </button>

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
  );

  return (
    <>
      <PageTitle
        title={<BidiText>{project.title}</BidiText>}
        customTitle={
          isEditingTitle ? (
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
          )
        }
        subtitle={
          <span className="flex flex-col gap-2">
            <span className="flex flex-col items-start gap-1">
              <span className={isLongGoal && !isGoalExpanded ? 'line-clamp-2' : undefined}>
                <BidiText>{project.goal}</BidiText>
              </span>
              {isLongGoal && (
                <button
                  type="button"
                  onClick={() => setIsGoalExpanded((prev) => !prev)}
                  className="cursor-pointer text-xs font-bold text-accent transition outline-none hover:underline focus-visible:ring-2 focus-visible:ring-accent/40"
                >
                  {isGoalExpanded ? 'بستن' : 'نمایش کامل هدف'}
                </button>
              )}
            </span>
            {(project.urgency === 'high' || project.importance === 'high') && (
              <span className="flex flex-wrap items-center gap-1.5">
                {project.urgency === 'high' && (
                  <Badge variant={HIGH_URGENCY_BADGE.variant}>{HIGH_URGENCY_BADGE.label}</Badge>
                )}
                {project.importance === 'high' && (
                  <Badge variant={HIGH_IMPORTANCE_BADGE.variant}>{HIGH_IMPORTANCE_BADGE.label}</Badge>
                )}
              </span>
            )}
          </span>
        }
        actions={menuButton}
      />

      {/* Edit project priority dialog */}
      <Dialog
        isOpen={isPriorityOpen}
        onOpenChange={(open) => {
          if (!open) setPriorityError(null);
          setIsPriorityOpen(open);
        }}
        title="تنظیم اولویت پروژه"
        description={PRIORITY_HINT}
      >
        <div className="flex flex-col gap-4">
          <div className="flex flex-col gap-2">
            <span className="text-xs font-bold text-ink">فوریت زمانی</span>
            <div className="flex flex-wrap gap-2">
              {URGENCY_OPTIONS.map((option) => (
                <Chip
                  key={option.value}
                  variant={urgencyDraft === option.value ? 'selected' : 'subtle'}
                  isDisabled={updateProject.isPending}
                  onPress={() => setUrgencyDraft(option.value)}
                >
                  {option.label}
                </Chip>
              ))}
            </div>
          </div>

          <div className="flex flex-col gap-2">
            <span className="text-xs font-bold text-ink">اهمیت</span>
            <div className="flex flex-wrap gap-2">
              {IMPORTANCE_OPTIONS.map((option) => (
                <Chip
                  key={option.value}
                  variant={importanceDraft === option.value ? 'selected' : 'subtle'}
                  isDisabled={updateProject.isPending}
                  onPress={() => setImportanceDraft(option.value)}
                >
                  {option.label}
                </Chip>
              ))}
            </div>
          </div>

          {priorityError && (
            <div className="flex items-start gap-2 rounded-2xl border border-danger/20 bg-red-50 px-4 py-3 text-sm text-danger">
              <AlertCircle className="mt-0.5 size-4 shrink-0" />
              <span>{priorityError}</span>
            </div>
          )}

          <div className="flex flex-wrap justify-end gap-2 pt-1">
            <Button
              type="button"
              variant="ghost"
              size="md"
              isDisabled={updateProject.isPending}
              onPress={() => setIsPriorityOpen(false)}
            >
              انصراف
            </Button>
            <Button
              type="button"
              variant="primary"
              size="md"
              isDisabled={updateProject.isPending}
              onPress={() => void handlePrioritySave()}
            >
              {updateProject.isPending && <Loader2 className="size-4 animate-spin" />}
              ذخیره
            </Button>
          </div>
        </div>
      </Dialog>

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

      <ConvertProjectToGroupDialog
        isOpen={isConvertOpen}
        onOpenChange={setIsConvertOpen}
        projectId={project.id}
        projectTitle={project.title}
      />
    </>
  );
};
