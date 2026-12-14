import {Sparkles} from 'lucide-react';
import {useState} from 'react';

import type {Concept} from '@API/Proxy/types';
import {CARDS_COPY, REVIEW_COPY} from '@Practice/constants';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Chip} from '@components/ui/Chip';
import {Dialog} from '@components/ui/Dialog';

export type GenerateCardsDialogProps = {
  isOpen: boolean;
  onOpenChange: (open: boolean) => void;
  concepts: Concept[];
  isSubmitting: boolean;
  onGenerate: (conceptKeys: string[]) => void;
};

/** Dialog letting the learner pick concepts (or generate from the whole project) with AI. */
export const GenerateCardsDialog = ({
  isOpen,
  onOpenChange,
  concepts,
  isSubmitting,
  onGenerate
}: GenerateCardsDialogProps) => {
  const [selectedIds, setSelectedIds] = useState<string[]>([]);

  const handleOpenChange = (open: boolean) => {
    if (!open) setSelectedIds([]);
    onOpenChange(open);
  };

  const toggleConcept = (id: string) => {
    setSelectedIds((prev) => (prev.includes(id) ? prev.filter((item) => item !== id) : [...prev, id]));
  };

  return (
    <Dialog
      isOpen={isOpen}
      onOpenChange={handleOpenChange}
      title={CARDS_COPY.aiDialogTitle}
      description={concepts.length > 0 ? CARDS_COPY.aiDialogDescription : CARDS_COPY.aiNoConceptsNote}
    >
      <div className="flex flex-col gap-5">
        {concepts.length > 0 && (
          <div className="flex flex-col gap-3">
            <div className="flex items-center justify-end gap-3 text-xs font-bold">
              <button
                type="button"
                onClick={() => setSelectedIds(concepts.map((c) => c.id))}
                className="cursor-pointer text-accent transition hover:underline"
              >
                {CARDS_COPY.aiSelectAll}
              </button>
              {selectedIds.length > 0 && (
                <button
                  type="button"
                  onClick={() => setSelectedIds([])}
                  className="cursor-pointer text-ink-soft transition hover:text-ink"
                >
                  {CARDS_COPY.aiClearSelection}
                </button>
              )}
            </div>

            <div className="flex max-h-60 flex-wrap gap-2 overflow-y-auto py-1">
              {concepts.map((concept) => {
                const selected = selectedIds.includes(concept.id);
                return (
                  <Chip
                    key={concept.id}
                    variant={selected ? 'selected' : 'subtle'}
                    onPress={() => toggleConcept(concept.id)}
                  >
                    <BidiText>{concept.title}</BidiText>
                  </Chip>
                );
              })}
            </div>
          </div>
        )}

        <div className="flex items-center justify-end gap-2">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            isDisabled={isSubmitting}
            onPress={() => handleOpenChange(false)}
          >
            {REVIEW_COPY.cancel}
          </Button>
          <Button
            type="button"
            variant="primary"
            size="sm"
            isDisabled={isSubmitting}
            onPress={() => {
              onGenerate(selectedIds);
              handleOpenChange(false);
            }}
          >
            <Sparkles className="size-4" />
            {CARDS_COPY.aiGenerateCta}
          </Button>
        </div>
      </div>
    </Dialog>
  );
};
