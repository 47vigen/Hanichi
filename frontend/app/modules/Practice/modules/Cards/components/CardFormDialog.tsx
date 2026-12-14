import {Check} from 'lucide-react';
import {useState} from 'react';

import type {Card as Flashcard, CardKind} from '@API/Proxy/types';
import {CardEditorFields} from '@Practice/components/CardEditorFields';
import {CARDS_COPY, REVIEW_COPY} from '@Practice/constants';

import {Button} from '@components/ui/Button';
import {Dialog} from '@components/ui/Dialog';

export type CardFormDialogProps = {
  isOpen: boolean;
  onOpenChange: (open: boolean) => void;
  editingCard?: Flashcard | null;
  isSubmitting: boolean;
  errorMessage?: string | null;
  onSubmit: (values: {kind: CardKind; front: string; back: string}) => void;
};

type CardFormBodyProps = Omit<CardFormDialogProps, 'isOpen'>;

const CardFormBody = ({
  onOpenChange,
  editingCard,
  isSubmitting,
  errorMessage,
  onSubmit
}: CardFormBodyProps) => {
  const [kind, setKind] = useState<CardKind>(editingCard?.kind ?? 'basic');
  const [front, setFront] = useState(editingCard?.front ?? '');
  const [back, setBack] = useState(editingCard?.back ?? '');

  const handleSubmit = (event: React.FormEvent) => {
    event.preventDefault();
    const trimmedFront = front.trim();
    if (!trimmedFront || isSubmitting) return;
    onSubmit({kind, front: trimmedFront, back: back.trim()});
  };

  return (
    <form onSubmit={handleSubmit} className="flex flex-col gap-5">
      <CardEditorFields
        kind={kind}
        onKindChange={setKind}
        front={front}
        onFrontChange={setFront}
        back={back}
        onBackChange={setBack}
        showKindPicker={!editingCard}
      />

      {errorMessage && (
        <p role="alert" className="text-xs font-semibold text-danger">
          {errorMessage}
        </p>
      )}

      <div className="flex items-center justify-end gap-2">
        <Button
          type="button"
          variant="ghost"
          size="sm"
          isDisabled={isSubmitting}
          onPress={() => onOpenChange(false)}
        >
          {REVIEW_COPY.cancel}
        </Button>
        <Button type="submit" variant="primary" size="sm" isDisabled={isSubmitting || !front.trim()}>
          <Check className="size-4" />
          {isSubmitting ? REVIEW_COPY.saving : REVIEW_COPY.save}
        </Button>
      </div>
    </form>
  );
};

/** Dialog for adding a new flashcard manually or editing an existing one. */
export const CardFormDialog = ({isOpen, editingCard, ...rest}: CardFormDialogProps) => (
  <Dialog
    isOpen={isOpen}
    onOpenChange={rest.onOpenChange}
    title={editingCard ? CARDS_COPY.editDialogTitle : CARDS_COPY.createDialogTitle}
  >
    {isOpen && <CardFormBody key={editingCard?.id ?? 'new'} editingCard={editingCard} {...rest} />}
  </Dialog>
);
