import {useQueryClient} from '@tanstack/react-query';
import {useNavigate} from '@tanstack/react-router';
import {AlertCircle, ArrowLeft, FileText, Link2, Loader2, Paperclip, Sparkles, Upload, X} from 'lucide-react';
import {type DragEvent, type FormEvent, type KeyboardEvent, useRef, useState} from 'react';
import {cn} from 'tailwind-variants';

import {
  getListProjectsQueryKey,
  useCreateProject,
  useUploadPdfSource
} from '@API/Proxy/endpoints/projects/projects';
import {GOAL_EXAMPLES} from '@Projects/constants';
import {formatFileSizeFa, isSingleHttpUrl, stripPdfExtension, validatePdfFile} from '@Projects/utils/helpers';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Chip} from '@components/ui/Chip';
import {ApiError} from '@libs/Http';

export type GoalIntakeProps = {
  /** Optional heading override; defaults to «چی می‌خوای یاد بگیری؟». */
  heading?: string;
  /** Optional subtitle under the heading. */
  subtitle?: string;
  className?: string;
};

export const GoalIntake = ({
  heading = 'چی می‌خوای یاد بگیری؟',
  subtitle = 'یک موضوع، یک جمله یا لینک مستندات بنویس — یا فایل PDF خودت را بکش و اینجا رها کن.',
  className
}: GoalIntakeProps) => {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const fileInputRef = useRef<HTMLInputElement>(null);

  const [goal, setGoal] = useState('');
  const [pdfFile, setPdfFile] = useState<File | null>(null);
  const [isDragging, setIsDragging] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [createdProjectId, setCreatedProjectId] = useState<string | null>(null);

  const createProject = useCreateProject();
  const uploadPdf = useUploadPdfSource();

  const isUrl = isSingleHttpUrl(goal);
  const isPending = createProject.isPending || uploadPdf.isPending;
  const canSubmit = !isPending && (goal.trim().length > 0 || pdfFile !== null);

  const handleSelectFile = (file: File | undefined) => {
    if (!file) return;
    const validationError = validatePdfFile(file);
    if (validationError) {
      setErrorMessage(validationError);
      return;
    }
    setErrorMessage(null);
    setPdfFile(file);
  };

  const handleDragOver = (event: DragEvent<HTMLDivElement>) => {
    event.preventDefault();
    if (!isPending) setIsDragging(true);
  };

  const handleDragLeave = (event: DragEvent<HTMLDivElement>) => {
    if (event.currentTarget.contains(event.relatedTarget as Node | null)) return;
    setIsDragging(false);
  };

  const handleDrop = (event: DragEvent<HTMLDivElement>) => {
    event.preventDefault();
    setIsDragging(false);
    if (isPending) return;
    const file = event.dataTransfer.files[0];
    handleSelectFile(file);
  };

  const submitGoal = async () => {
    if (!canSubmit) return;
    setErrorMessage(null);

    const trimmed = goal.trim();
    const effectiveGoal = trimmed || (pdfFile ? stripPdfExtension(pdfFile.name) : '');
    if (!effectiveGoal) {
      setErrorMessage('یک موضوع، لینک یا فایل PDF وارد کن.');
      return;
    }

    try {
      let projectId = createdProjectId;

      if (!projectId) {
        const created = await createProject.mutateAsync({data: {goal: effectiveGoal}});
        if (created.status !== 201) {
          setErrorMessage('ساخت پروژه انجام نشد. دوباره تلاش کن.');
          return;
        }
        projectId = created.data.id;
        setCreatedProjectId(projectId);
      }

      if (pdfFile) {
        await uploadPdf.mutateAsync({projectId, data: {file: pdfFile}});
      }

      await queryClient.invalidateQueries({queryKey: getListProjectsQueryKey()});
      await navigate({to: '/projects/$projectId', params: {projectId}});
    } catch (err) {
      setErrorMessage(err instanceof ApiError ? err.message : 'مشکلی پیش آمد. دوباره تلاش کن.');
    }
  };

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    void submitGoal();
  };

  const handleTextareaKeyDown = (event: KeyboardEvent<HTMLTextAreaElement>) => {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault();
      void submitGoal();
    }
  };

  return (
    <div className={cn('flex flex-col gap-6', className)}>
      <Card
        onDragOver={handleDragOver}
        onDragLeave={handleDragLeave}
        onDrop={handleDrop}
        className={cn(
          'relative flex flex-col gap-6 p-6 transition sm:p-8 md:p-10',
          isDragging && 'border-accent bg-accent-soft/20 ring-4 ring-accent/20'
        )}
      >
        <div className="flex flex-col gap-2">
          <span className="mb-1 grid size-12 place-items-center rounded-2xl bg-accent-soft text-accent">
            <Sparkles className="size-6" />
          </span>
          <h2 className="text-2xl font-black tracking-tight sm:text-3xl">{heading}</h2>
          <p className="max-w-prose text-sm leading-relaxed text-ink-soft sm:text-base">{subtitle}</p>
        </div>

        <form onSubmit={handleSubmit} className="flex flex-col gap-4">
          <div className="relative">
            <textarea
              value={goal}
              onChange={(event) => {
                setGoal(event.target.value);
                if (errorMessage) setErrorMessage(null);
              }}
              onKeyDown={handleTextareaKeyDown}
              disabled={isPending}
              rows={3}
              maxLength={1000}
              dir={isUrl ? 'ltr' : 'rtl'}
              aria-label={heading}
              placeholder="مثلاً: می‌خوام TanStack Query یاد بگیرم، یا https://tanstack.com/query/latest"
              className={cn(
                'w-full resize-none rounded-2xl border-2 border-line bg-paper/50 p-4 text-base leading-relaxed text-ink outline-none transition',
                'placeholder:text-ink-soft/60 focus:border-ink focus:bg-surface disabled:opacity-60',
                isUrl && 'text-left font-medium'
              )}
            />
            {isUrl && (
              <div className="mt-2 flex items-center gap-2">
                <Badge variant="accent">
                  <Link2 className="size-3.5" />
                  لینک
                </Badge>
                <span className="text-xs text-ink-soft">این صفحه به‌عنوان منبع پروژه خوانده می‌شود.</span>
              </div>
            )}
          </div>

          <input
            ref={fileInputRef}
            type="file"
            accept=".pdf,application/pdf"
            className="sr-only"
            disabled={isPending}
            onChange={(event) => {
              handleSelectFile(event.target.files?.[0]);
              event.target.value = '';
            }}
          />

          {pdfFile ? (
            <div className="flex items-center justify-between gap-3 rounded-2xl border border-line bg-paper/70 px-4 py-3">
              <div className="flex min-w-0 items-center gap-3">
                <span className="grid size-10 shrink-0 place-items-center rounded-xl bg-accent-soft text-accent">
                  <FileText className="size-5" />
                </span>
                <div className="min-w-0">
                  <p className="truncate text-sm font-bold text-ink">
                    <BidiText>{pdfFile.name}</BidiText>
                  </p>
                  <p className="text-xs text-ink-soft">{formatFileSizeFa(pdfFile.size)}</p>
                </div>
              </div>
              <button
                type="button"
                disabled={isPending}
                onClick={() => setPdfFile(null)}
                aria-label="حذف فایل پیوست"
                className="grid size-8 shrink-0 cursor-pointer place-items-center rounded-full text-ink-soft transition hover:bg-ink/5 hover:text-ink disabled:opacity-50"
              >
                <X className="size-4" />
              </button>
            </div>
          ) : (
            <div
              role="button"
              tabIndex={isPending ? -1 : 0}
              onClick={() => !isPending && fileInputRef.current?.click()}
              onKeyDown={(event) => {
                if ((event.key === 'Enter' || event.key === ' ') && !isPending) {
                  event.preventDefault();
                  fileInputRef.current?.click();
                }
              }}
              className={cn(
                'flex cursor-pointer flex-col items-center justify-center gap-1.5 rounded-2xl border-2 border-dashed border-line bg-paper/40 px-4 py-4 text-center transition hover:border-ink/40 hover:bg-paper/70',
                isDragging && 'border-accent bg-accent-soft/30',
                isPending && 'pointer-events-none opacity-60'
              )}
            >
              <Upload className="size-5 text-ink-soft" />
              <p className="text-sm font-semibold text-ink">فایل PDF را اینجا رها کن یا کلیک کن</p>
              <p className="text-xs text-ink-soft">حداکثر ۵۰ مگابایت</p>
            </div>
          )}

          {errorMessage && (
            <div
              role="alert"
              className="flex items-start gap-2 rounded-2xl border border-danger/20 bg-red-50 px-4 py-3 text-sm text-danger"
            >
              <AlertCircle className="mt-0.5 size-4 shrink-0" />
              <span>{errorMessage}</span>
            </div>
          )}

          <div className="flex flex-wrap items-center justify-between gap-3 pt-1">
            <Button
              type="button"
              variant="outline"
              size="md"
              isDisabled={isPending}
              onPress={() => fileInputRef.current?.click()}
            >
              <Paperclip className="size-4" />
              پیوست PDF
            </Button>

            <Button type="submit" size="lg" isDisabled={!canSubmit}>
              {isPending ? (
                <>
                  <Loader2 className="size-5 animate-spin" />
                  {uploadPdf.isPending ? 'در حال بارگذاری PDF…' : 'در حال ساخت پروژه…'}
                </>
              ) : (
                <>
                  شروع کن
                  <ArrowLeft className="size-5" />
                </>
              )}
            </Button>
          </div>
        </form>
      </Card>

      {GOAL_EXAMPLES.length > 0 && (
        <div className="flex flex-col gap-3">
          <p className="text-sm font-semibold text-ink-soft">یا از یکی از این نمونه‌ها شروع کن:</p>
          <div className="flex flex-wrap gap-2">
            {GOAL_EXAMPLES.map((example) => {
              const isSelected = goal.trim() === example.goal;
              return (
                <Chip
                  key={`${example.category}-${example.label}`}
                  variant={isSelected ? 'selected' : 'subtle'}
                  isDisabled={isPending}
                  onPress={() => {
                    setGoal(example.goal);
                    setErrorMessage(null);
                  }}
                >
                  <span aria-hidden>{example.emoji}</span>
                  <span>{example.label}</span>
                </Chip>
              );
            })}
          </div>
        </div>
      )}
    </div>
  );
};
