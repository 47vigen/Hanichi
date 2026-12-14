import {Link} from '@tanstack/react-router';
import {Check, FolderKanban, Loader2, Pencil, Pin, PinOff, Trash2, X} from 'lucide-react';
import {useState} from 'react';
import {cn} from 'tailwind-variants';

import type {MemoryItem, MemoryItemKind} from '@API/Proxy/types';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Select, type SelectOption} from '@components/ui/Select';

import {MEMORY_ITEM_KIND_META, MEMORY_ITEM_KIND_ORDER} from '../constants';

export type MemoryItemRowProps = {
  item: MemoryItem;
  isUpdating: boolean;
  onTogglePin: (item: MemoryItem) => void;
  onSaveEdit: (item: MemoryItem, next: {kind: MemoryItemKind; text: string}) => Promise<void>;
  onRequestDelete: (item: MemoryItem) => void;
};

const KIND_OPTIONS: SelectOption[] = MEMORY_ITEM_KIND_ORDER.map((kind) => ({
  id: kind,
  label: MEMORY_ITEM_KIND_META[kind].label
}));

/** Single learner memory item with pin toggle, inline edit, and forget action. */
export const MemoryItemRow = ({
  item,
  isUpdating,
  onTogglePin,
  onSaveEdit,
  onRequestDelete
}: MemoryItemRowProps) => {
  const [isEditing, setIsEditing] = useState(false);
  const [draftText, setDraftText] = useState(item.text);
  const [draftKind, setDraftKind] = useState<MemoryItemKind>(item.kind);
  const [isSaving, setIsSaving] = useState(false);

  const handleStartEdit = () => {
    setDraftText(item.text);
    setDraftKind(item.kind);
    setIsEditing(true);
  };

  const handleCancelEdit = () => {
    setIsEditing(false);
    setDraftText(item.text);
    setDraftKind(item.kind);
  };

  const handleSubmitEdit = async (event: React.FormEvent) => {
    event.preventDefault();
    const trimmed = draftText.trim();
    if (!trimmed) return;
    setIsSaving(true);
    try {
      await onSaveEdit(item, {kind: draftKind, text: trimmed});
      setIsEditing(false);
    } finally {
      setIsSaving(false);
    }
  };

  if (isEditing) {
    return (
      <form onSubmit={(event) => void handleSubmitEdit(event)} className="flex flex-col gap-3 p-4 sm:p-5">
        <div className="grid gap-3 sm:grid-cols-[12rem_minmax(0,1fr)]">
          <Select
            label="دسته"
            options={KIND_OPTIONS}
            value={draftKind}
            onChange={(val) => setDraftKind(val as MemoryItemKind)}
            isDisabled={isSaving}
          />
          <div className="flex flex-col gap-2">
            <label htmlFor={`memory-edit-${item.id}`} className="text-sm font-semibold text-ink-soft">
              متن نکته
            </label>
            <textarea
              id={`memory-edit-${item.id}`}
              rows={2}
              maxLength={300}
              dir="rtl"
              value={draftText}
              disabled={isSaving}
              onChange={(event) => setDraftText(event.target.value)}
              className="w-full resize-y rounded-2xl border-2 border-line bg-paper px-3.5 py-2.5 text-sm leading-relaxed text-ink outline-none transition focus:border-ink disabled:opacity-50"
            />
          </div>
        </div>
        <div className="flex items-center justify-end gap-2">
          <Button type="button" variant="ghost" size="sm" isDisabled={isSaving} onPress={handleCancelEdit}>
            <X className="size-3.5" />
            انصراف
          </Button>
          <Button
            type="submit"
            variant="primary"
            size="sm"
            isDisabled={isSaving || draftText.trim().length === 0}
          >
            {isSaving ? <Loader2 className="size-3.5 animate-spin" /> : <Check className="size-3.5" />}
            ذخیره
          </Button>
        </div>
      </form>
    );
  }

  const isStale = Boolean(item.stale);

  return (
    <div
      className={cn(
        'group flex flex-col gap-2.5 p-4 transition hover:bg-paper/40 sm:flex-row sm:items-start sm:justify-between sm:gap-4 sm:p-5',
        isStale && 'bg-paper/30 opacity-75'
      )}
    >
      <div className="flex min-w-0 flex-1 flex-col gap-1.5">
        <div className="flex flex-wrap items-center gap-2">
          {item.pinned && (
            <span
              className="inline-flex items-center gap-1 text-xs font-bold text-accent"
              title="پین شده — همیشه در پاسخ‌های AI لحاظ می‌شود"
            >
              <Pin className="size-3.5 fill-current" aria-hidden="true" />
            </span>
          )}
          <p className={cn('text-sm font-semibold leading-relaxed', isStale ? 'text-ink-soft' : 'text-ink')}>
            <BidiText>{item.text}</BidiText>
          </p>
        </div>

        {item.evidence && (
          <p className="text-xs leading-relaxed text-ink-soft">
            <BidiText>{item.evidence}</BidiText>
          </p>
        )}

        <div className="flex flex-wrap items-center gap-1.5 pt-0.5">
          {item.source === 'user' && <Badge variant="accent">نوشته‌ی خودت</Badge>}

          {isStale && (
            <Badge variant="neutral" title="مدتی است فعالیتی این را تأیید نکرده">
              کهنه
            </Badge>
          )}

          {item.projectTitle &&
            (item.projectId ? (
              <Link
                to="/projects/$projectId"
                params={{projectId: item.projectId}}
                className="inline-flex items-center gap-1 rounded-full border border-line bg-paper px-2.5 py-0.5 text-[11px] font-semibold text-ink-soft transition hover:border-ink/30 hover:text-ink"
              >
                <FolderKanban className="size-3" aria-hidden="true" />
                <BidiText>{item.projectTitle}</BidiText>
              </Link>
            ) : (
              <span className="inline-flex items-center gap-1 rounded-full border border-line bg-paper px-2.5 py-0.5 text-[11px] font-semibold text-ink-soft">
                <FolderKanban className="size-3" aria-hidden="true" />
                <BidiText>{item.projectTitle}</BidiText>
              </span>
            ))}
        </div>
      </div>

      <div className="flex shrink-0 items-center gap-1 self-end sm:self-start">
        <button
          type="button"
          disabled={isUpdating}
          onClick={() => onTogglePin(item)}
          aria-label={item.pinned ? 'برداشتن پین' : 'پین کردن'}
          title={item.pinned ? 'برداشتن پین' : 'پین کردن'}
          className={cn(
            'grid size-8 cursor-pointer place-items-center rounded-full transition outline-none hover:bg-ink/5 focus-visible:ring-2 focus-visible:ring-accent/40 disabled:opacity-40',
            item.pinned ? 'text-accent' : 'text-ink-soft hover:text-ink'
          )}
        >
          {item.pinned ? <PinOff className="size-3.5" /> : <Pin className="size-3.5" />}
        </button>

        <button
          type="button"
          disabled={isUpdating}
          onClick={handleStartEdit}
          aria-label="ویرایش"
          title="ویرایش"
          className="grid size-8 cursor-pointer place-items-center rounded-full text-ink-soft transition outline-none hover:bg-ink/5 hover:text-ink focus-visible:ring-2 focus-visible:ring-accent/40 disabled:opacity-40"
        >
          <Pencil className="size-3.5" />
        </button>

        <button
          type="button"
          disabled={isUpdating}
          onClick={() => onRequestDelete(item)}
          aria-label="فراموش کن"
          title="فراموش کن"
          className="inline-flex h-8 cursor-pointer items-center gap-1 rounded-full px-2.5 text-xs font-semibold text-ink-soft transition outline-none hover:bg-danger-soft hover:text-danger focus-visible:ring-2 focus-visible:ring-danger/40 disabled:opacity-40"
        >
          <Trash2 className="size-3.5" />
          <span className="hidden sm:inline">فراموش کن</span>
        </button>
      </div>
    </div>
  );
};
