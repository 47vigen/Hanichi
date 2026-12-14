import {Check, CheckCircle2, ExternalLink, Layers, Loader2, Plus} from 'lucide-react';
import {cn} from 'tailwind-variants';

import type {SuggestedSource} from '@API/Proxy/types';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';

import {formatSourceUrlPreview, SUGGESTED_SOURCE_KIND_META} from './helpers';

export type SuggestedSourceCardProps = {
  source: SuggestedSource;
  /** Whether the source is already in the project (from API or added in this session). */
  isAdded: boolean;
  /** Whether the source is currently checked for bulk action / project submission. */
  isSelected: boolean;
  /** Disables toggling and quick-add interactions. */
  isDisabled?: boolean;
  /** Toggles selection of this source. */
  onToggleSelect: (source: SuggestedSource) => void;
  /** Optional per-row quick add handler (used in existing-project dialog mode). */
  onQuickAdd?: (source: SuggestedSource) => void;
  /** True while this specific source is being quick-added. */
  isQuickAdding?: boolean;
};

export const SuggestedSourceCard = ({
  source,
  isAdded,
  isSelected,
  isDisabled = false,
  onToggleSelect,
  onQuickAdd,
  isQuickAdding = false
}: SuggestedSourceCardProps) => {
  const kindMeta = SUGGESTED_SOURCE_KIND_META[source.kind];
  const urlPreview = formatSourceUrlPreview(source.url, source.domain);
  const canSelect = !isAdded && !isDisabled && !isQuickAdding;

  const handleToggle = () => {
    if (!canSelect) return;
    onToggleSelect(source);
  };

  return (
    <div
      className={cn(
        'group flex items-start gap-3 rounded-2xl border p-3.5 transition',
        isAdded
          ? 'border-line/70 bg-paper/45 opacity-75'
          : isSelected
            ? 'border-accent/60 bg-accent-soft/25 ring-2 ring-accent/15'
            : 'border-line bg-surface hover:border-ink/30 hover:bg-paper/40'
      )}
    >
      <button
        type="button"
        role="checkbox"
        aria-checked={isAdded ? true : isSelected}
        aria-label={`انتخاب منبع ${source.title}`}
        disabled={!canSelect}
        onClick={handleToggle}
        className={cn(
          'mt-0.5 grid size-5 shrink-0 place-items-center rounded-md border-2 transition outline-none focus-visible:ring-4 focus-visible:ring-accent/30',
          isAdded
            ? 'cursor-default border-success/40 bg-success-soft text-success'
            : isSelected
              ? 'cursor-pointer border-accent bg-accent text-on-accent'
              : 'cursor-pointer border-line bg-surface text-transparent hover:border-ink/50',
          !canSelect && !isAdded && 'cursor-not-allowed opacity-50'
        )}
      >
        <Check className="size-3.5 stroke-[2.75]" />
      </button>

      <div
        role={canSelect ? 'button' : undefined}
        tabIndex={canSelect ? 0 : undefined}
        onClick={handleToggle}
        onKeyDown={(event) => {
          if ((event.key === 'Enter' || event.key === ' ') && canSelect) {
            event.preventDefault();
            handleToggle();
          }
        }}
        className={cn('flex min-w-0 flex-1 flex-col gap-1.5 outline-none', canSelect && 'cursor-pointer')}
      >
        <div className="flex flex-wrap items-center gap-1.5">
          <p className="min-w-0 truncate text-sm font-bold text-ink">
            <BidiText>{source.title}</BidiText>
          </p>

          <Badge variant={kindMeta.variant}>{kindMeta.label}</Badge>

          {source.crawl && (
            <span className="inline-flex items-center gap-1 rounded-full bg-paper px-2 py-0.5 text-[11px] font-semibold text-ink-soft">
              <Layers className="size-3" />
              با زیرصفحه‌ها
            </span>
          )}

          {isAdded && (
            <Badge variant="success">
              <CheckCircle2 className="size-3" />
              اضافه شده
            </Badge>
          )}
        </div>

        <p dir="ltr" className="truncate text-left text-xs font-medium text-ink-soft/80">
          {urlPreview}
        </p>

        {source.description && (
          <p className="line-clamp-2 text-xs leading-relaxed text-ink-soft">
            <BidiText>{source.description}</BidiText>
          </p>
        )}
      </div>

      <div className="flex shrink-0 items-center gap-1.5">
        {onQuickAdd && !isAdded && (
          <button
            type="button"
            disabled={isDisabled || isQuickAdding}
            onClick={(event) => {
              event.stopPropagation();
              onQuickAdd(source);
            }}
            className="inline-flex h-8 cursor-pointer items-center gap-1 rounded-full border border-line bg-paper px-3 text-xs font-bold text-ink transition outline-none hover:border-ink/40 hover:bg-surface focus-visible:ring-4 focus-visible:ring-accent/30 disabled:cursor-not-allowed disabled:opacity-50"
          >
            {isQuickAdding ? <Loader2 className="size-3 animate-spin" /> : <Plus className="size-3" />}
            افزودن
          </button>
        )}

        <a
          href={source.url}
          target="_blank"
          rel="noopener noreferrer"
          onClick={(event) => event.stopPropagation()}
          aria-label={`باز کردن ${source.title} در تب جدید`}
          title="مشاهده در تب جدید"
          className="grid size-8 shrink-0 place-items-center rounded-full text-ink-soft transition outline-none hover:bg-ink/5 hover:text-ink focus-visible:ring-4 focus-visible:ring-accent/30"
        >
          <ExternalLink className="size-3.5" />
        </a>
      </div>
    </div>
  );
};
