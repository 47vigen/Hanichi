import type {SuggestedSource} from '@API/Proxy/types';

import {Badge} from '@components/ui/Badge';
import {toFaNumber} from '@utils/number';

import {SuggestedSourceCard} from './SuggestedSourceCard';

export type SuggestedSourcesListProps = {
  suggestions: SuggestedSource[];
  selectedUrls: ReadonlySet<string>;
  addedUrls?: ReadonlySet<string>;
  isDisabled?: boolean;
  onToggleSelect: (source: SuggestedSource) => void;
  onSelectAll?: () => void;
  onClearSelection?: () => void;
  onQuickAdd?: (source: SuggestedSource) => void;
  quickAddingUrl?: string | null;
};

export const SuggestedSourcesList = ({
  suggestions,
  selectedUrls,
  addedUrls,
  isDisabled = false,
  onToggleSelect,
  onSelectAll,
  onClearSelection,
  onQuickAdd,
  quickAddingUrl = null
}: SuggestedSourcesListProps) => {
  const selectableSources = suggestions.filter(
    (item) => !item.alreadyAdded && !(addedUrls?.has(item.url) ?? false)
  );
  const selectedCount = selectableSources.filter((item) => selectedUrls.has(item.url)).length;
  const allSelected = selectableSources.length > 0 && selectedCount === selectableSources.length;

  return (
    <div className="flex flex-col gap-3">
      {(selectableSources.length > 0 || selectedCount > 0) && (onSelectAll || onClearSelection) && (
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <span className="text-xs font-semibold text-ink-soft">
              {toFaNumber(suggestions.length)} منبع پیشنهادی
            </span>
            {selectedCount > 0 && <Badge variant="accent">{toFaNumber(selectedCount)} منبع انتخاب‌شده</Badge>}
          </div>

          {selectableSources.length > 0 && (
            <button
              type="button"
              disabled={isDisabled}
              onClick={() => {
                if (allSelected) {
                  onClearSelection?.();
                } else {
                  onSelectAll?.();
                }
              }}
              className="cursor-pointer rounded-full px-2.5 py-1 text-xs font-bold text-accent transition outline-none hover:bg-accent-soft/50 focus-visible:ring-4 focus-visible:ring-accent/30 disabled:cursor-not-allowed disabled:opacity-50"
            >
              {allSelected ? 'لغو انتخاب همه' : 'انتخاب همه'}
            </button>
          )}
        </div>
      )}

      <div className="flex flex-col gap-2.5">
        {suggestions.map((source) => {
          const isAdded = source.alreadyAdded || (addedUrls?.has(source.url) ?? false);
          return (
            <SuggestedSourceCard
              key={source.url}
              source={source}
              isAdded={isAdded}
              isSelected={selectedUrls.has(source.url)}
              isDisabled={isDisabled}
              onToggleSelect={onToggleSelect}
              onQuickAdd={onQuickAdd}
              isQuickAdding={quickAddingUrl === source.url}
            />
          );
        })}
      </div>
    </div>
  );
};
