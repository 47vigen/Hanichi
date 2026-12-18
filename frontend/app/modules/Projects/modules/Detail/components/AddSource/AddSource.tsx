import {useQueryClient} from '@tanstack/react-query';
import {AlertCircle, AlignRight, FileText, Link2, Loader2, Plus, Upload, X} from 'lucide-react';
import {type DragEvent, type FormEvent, useRef, useState} from 'react';
import {cn} from 'tailwind-variants';

import {
  getGetProjectQueryKey,
  getListProjectsQueryKey,
  useAddSource,
  useUploadPdfSource
} from '@API/Proxy/endpoints/projects/projects';
import {formatFileSizeFa, isSingleHttpUrl, validatePdfFile} from '@Projects/utils/helpers';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {TextField} from '@components/ui/TextField';
import {ApiError} from '@libs/Http';

type SourceTab = 'url' | 'text' | 'pdf';

const TABS: Array<{id: SourceTab; label: string; icon: typeof Link2}> = [
  {id: 'url', label: 'لینک', icon: Link2},
  {id: 'text', label: 'متن', icon: AlignRight},
  {id: 'pdf', label: 'PDF', icon: FileText}
];

export type AddSourceProps = {
  projectId: string;
  flat?: boolean;
};

export const AddSource = ({projectId, flat = false}: AddSourceProps) => {
  const queryClient = useQueryClient();
  const fileInputRef = useRef<HTMLInputElement>(null);

  const [tab, setTab] = useState<SourceTab>('url');
  const [url, setUrl] = useState('');
  const [crawl, setCrawl] = useState(false);

  const [textTitle, setTextTitle] = useState('');
  const [textBody, setTextBody] = useState('');
  const [isRoadmap, setIsRoadmap] = useState(false);

  const [pdfTitle, setPdfTitle] = useState('');
  const [pdfFile, setPdfFile] = useState<File | null>(null);
  const [isDragging, setIsDragging] = useState(false);

  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  const addSource = useAddSource();
  const uploadPdf = useUploadPdfSource();
  const isPending = addSource.isPending || uploadPdf.isPending;

  const invalidate = async () => {
    await Promise.all([
      queryClient.invalidateQueries({queryKey: getGetProjectQueryKey(projectId)}),
      queryClient.invalidateQueries({queryKey: getListProjectsQueryKey()})
    ]);
  };

  const handleSelectPdf = (file: File | undefined) => {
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
    handleSelectPdf(event.dataTransfer.files[0]);
  };

  const handleUrlSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const trimmed = url.trim();
    if (!isSingleHttpUrl(trimmed)) {
      setErrorMessage('یک لینک معتبر با http:// یا https:// وارد کن.');
      return;
    }
    setErrorMessage(null);
    try {
      await addSource.mutateAsync({
        projectId,
        data: {kind: 'url', url: trimmed, crawl}
      });
      setUrl('');
      setCrawl(false);
      await invalidate();
    } catch (err) {
      setErrorMessage(err instanceof ApiError ? err.message : 'افزودن لینک انجام نشد.');
    }
  };

  const handleTextSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const trimmedText = textBody.trim();
    const trimmedTitle = textTitle.trim();
    if (!trimmedText) {
      setErrorMessage('متن منبع را وارد کن.');
      return;
    }
    setErrorMessage(null);
    try {
      await addSource.mutateAsync({
        projectId,
        data: {
          kind: 'text',
          role: isRoadmap ? 'roadmap' : 'reference',
          title: trimmedTitle || undefined,
          text: trimmedText
        }
      });
      setTextTitle('');
      setTextBody('');
      setIsRoadmap(false);
      await invalidate();
    } catch (err) {
      setErrorMessage(err instanceof ApiError ? err.message : 'افزودن متن انجام نشد.');
    }
  };

  const handlePdfSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!pdfFile) {
      setErrorMessage('یک فایل PDF انتخاب کن.');
      return;
    }
    setErrorMessage(null);
    try {
      await uploadPdf.mutateAsync({
        projectId,
        data: {
          file: pdfFile,
          title: pdfTitle.trim() || undefined
        }
      });
      setPdfFile(null);
      setPdfTitle('');
      await invalidate();
    } catch (err) {
      setErrorMessage(err instanceof ApiError ? err.message : 'بارگذاری PDF انجام نشد.');
    }
  };

  const content = (
    <>
      <div className="flex flex-wrap items-center justify-between gap-3">
        {!flat && <h3 className="text-base font-bold text-ink">افزودن منبع تازه</h3>}

        <div
          role="tablist"
          aria-label="نوع منبع"
          className="inline-flex rounded-full border border-line bg-paper p-1"
        >
          {TABS.map((item) => {
            const Icon = item.icon;
            const isActive = tab === item.id;
            return (
              <button
                key={item.id}
                type="button"
                role="tab"
                aria-selected={isActive}
                disabled={isPending}
                onClick={() => {
                  setTab(item.id);
                  setErrorMessage(null);
                }}
                className={cn(
                  'inline-flex cursor-pointer items-center gap-1.5 rounded-full px-3.5 py-1.5 text-sm font-bold transition outline-none focus-visible:ring-2 focus-visible:ring-accent/40',
                  isActive ? 'bg-ink text-paper shadow-xs' : 'text-ink-soft hover:text-ink'
                )}
              >
                <Icon className="size-3.5" />
                {item.label}
              </button>
            );
          })}
        </div>
      </div>

      {errorMessage && (
        <div
          role="alert"
          className="flex items-start gap-2 rounded-2xl border border-danger/20 bg-red-50 px-4 py-3 text-sm text-danger"
        >
          <AlertCircle className="mt-0.5 size-4 shrink-0" />
          <span>{errorMessage}</span>
        </div>
      )}

      {tab === 'url' && (
        <form onSubmit={handleUrlSubmit} className="flex flex-col gap-4">
          <TextField
            label="آدرس صفحه یا مستندات"
            type="url"
            ltr
            value={url}
            onChange={(value) => {
              setUrl(value);
              if (errorMessage) setErrorMessage(null);
            }}
            isDisabled={isPending}
            placeholder="https://tanstack.com/query/latest"
          />

          <label className="flex cursor-pointer items-start gap-3 rounded-2xl border border-line bg-paper/50 p-3.5 transition hover:border-ink/30">
            <input
              type="checkbox"
              checked={crawl}
              disabled={isPending}
              onChange={(event) => setCrawl(event.target.checked)}
              className="mt-0.5 size-4 shrink-0 accent-accent"
            />
            <span className="flex flex-col gap-0.5">
              <span className="text-sm font-bold text-ink">صفحه‌های زیرمجموعه هم خوانده شود</span>
              <span className="text-xs text-ink-soft">
                برای سایت‌های مستندات؛ اگر خاموش باشد فقط همین صفحه خوانده می‌شود.
              </span>
            </span>
          </label>

          <div className="flex justify-end">
            <Button type="submit" size="md" isDisabled={isPending || !url.trim()}>
              {isPending ? <Loader2 className="size-4 animate-spin" /> : <Plus className="size-4" />}
              افزودن لینک
            </Button>
          </div>
        </form>
      )}

      {tab === 'text' && (
        <form onSubmit={handleTextSubmit} className="flex flex-col gap-4">
          <TextField
            label="عنوان (اختیاری)"
            value={textTitle}
            onChange={setTextTitle}
            isDisabled={isPending}
            placeholder="مثلاً: یادداشت‌های جلسه‌ی اول"
          />

          <div className="flex flex-col gap-2">
            <label htmlFor="add-source-text" className="text-sm font-semibold text-ink-soft">
              متن
            </label>
            <textarea
              id="add-source-text"
              rows={5}
              dir="rtl"
              maxLength={200000}
              disabled={isPending}
              value={textBody}
              onChange={(event) => {
                setTextBody(event.target.value);
                if (errorMessage) setErrorMessage(null);
              }}
              placeholder="متن، نقشهٔ راه، مقاله یا جزوه‌ای که می‌خواهی بخوانی را اینجا بگذار…"
              className="w-full resize-y rounded-2xl border-2 border-line bg-surface p-3.5 text-sm leading-relaxed text-ink outline-none transition placeholder:text-ink-soft/60 focus:border-ink disabled:opacity-60"
            />
          </div>

          <label className="flex cursor-pointer items-start gap-3 rounded-2xl border border-line bg-paper/50 p-3.5 transition hover:border-ink/30">
            <input
              type="checkbox"
              checked={isRoadmap}
              disabled={isPending}
              onChange={(event) => setIsRoadmap(event.target.checked)}
              className="mt-0.5 size-4 shrink-0 accent-accent"
            />
            <span className="flex flex-col gap-0.5">
              <span className="text-sm font-bold text-ink">این متن نقشهٔ راه اصلی پروژه است</span>
              <span className="text-xs text-ink-soft">
                ساختار، ترتیب فازها و سرفصل‌های آن در ساخت برنامه حفظ می‌شود (جایگزین نقشهٔ راه قبلی می‌شود).
              </span>
            </span>
          </label>

          <div className="flex justify-end">
            <Button type="submit" size="md" isDisabled={isPending || !textBody.trim()}>
              {isPending ? <Loader2 className="size-4 animate-spin" /> : <Plus className="size-4" />}
              افزودن متن
            </Button>
          </div>
        </form>
      )}

      {tab === 'pdf' && (
        <form onSubmit={handlePdfSubmit} className="flex flex-col gap-4">
          <input
            ref={fileInputRef}
            type="file"
            accept=".pdf,application/pdf"
            className="sr-only"
            disabled={isPending}
            onChange={(event) => {
              handleSelectPdf(event.target.files?.[0]);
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
                aria-label="حذف فایل انتخاب‌شده"
                className="grid size-8 shrink-0 cursor-pointer place-items-center rounded-full text-ink-soft transition hover:bg-ink/5 hover:text-ink"
              >
                <X className="size-4" />
              </button>
            </div>
          ) : (
            <div
              role="button"
              tabIndex={isPending ? -1 : 0}
              onDragOver={handleDragOver}
              onDragLeave={handleDragLeave}
              onDrop={handleDrop}
              onClick={() => !isPending && fileInputRef.current?.click()}
              onKeyDown={(event) => {
                if ((event.key === 'Enter' || event.key === ' ') && !isPending) {
                  event.preventDefault();
                  fileInputRef.current?.click();
                }
              }}
              className={cn(
                'flex cursor-pointer flex-col items-center justify-center gap-1.5 rounded-2xl border-2 border-dashed border-line bg-paper/40 px-4 py-6 text-center transition hover:border-ink/40 hover:bg-paper/70',
                isDragging && 'border-accent bg-accent-soft/30',
                isPending && 'pointer-events-none opacity-60'
              )}
            >
              <Upload className="size-5 text-ink-soft" />
              <p className="text-sm font-semibold text-ink">فایل PDF را اینجا رها کن یا انتخاب کن</p>
              <p className="text-xs text-ink-soft">حداکثر ۵۰ مگابایت</p>
            </div>
          )}

          <TextField
            label="عنوان (اختیاری)"
            value={pdfTitle}
            onChange={setPdfTitle}
            isDisabled={isPending}
            placeholder="اگر خالی باشد از نام فایل استفاده می‌شود"
          />

          <div className="flex justify-end">
            <Button type="submit" size="md" isDisabled={isPending || !pdfFile}>
              {isPending ? <Loader2 className="size-4 animate-spin" /> : <Upload className="size-4" />}
              بارگذاری PDF
            </Button>
          </div>
        </form>
      )}
    </>
  );

  if (flat) {
    return <div className="flex flex-col gap-4">{content}</div>;
  }

  return <Card className="flex flex-col gap-5 p-5 sm:p-6">{content}</Card>;
};
