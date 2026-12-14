import {Loader2, Sparkles} from 'lucide-react';
import {useState} from 'react';

import type {CodeLanguage, Concept, ExerciseCreate} from '@API/Proxy/types';
import {CODE_EXERCISE_COPY, CODE_LANGUAGE_META, REVIEW_COPY} from '@Practice/constants';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Chip} from '@components/ui/Chip';
import {Dialog} from '@components/ui/Dialog';
import {toFaNumber} from '@utils/number';

export type CreateExerciseDialogProps = {
  isOpen: boolean;
  onOpenChange: (open: boolean) => void;
  concepts: Concept[];
  isSubmitting: boolean;
  onCreate: (input: ExerciseCreate) => void;
};

const MAX_CONCEPTS = 5;
const LANGUAGES: readonly CodeLanguage[] = ['javascript', 'typescript', 'python'];

/** Dialog letting the learner create a standalone code exercise by concepts, topic, and optional language. */
export const CreateExerciseDialog = ({
  isOpen,
  onOpenChange,
  concepts,
  isSubmitting,
  onCreate
}: CreateExerciseDialogProps) => {
  const [selectedIds, setSelectedIds] = useState<string[]>([]);
  const [topic, setTopic] = useState('');
  const [language, setLanguage] = useState<CodeLanguage | 'auto'>('auto');

  const handleOpenChange = (open: boolean) => {
    if (!open) {
      setSelectedIds([]);
      setTopic('');
      setLanguage('auto');
    }
    onOpenChange(open);
  };

  const toggleConcept = (id: string) => {
    setSelectedIds((prev) => {
      if (prev.includes(id)) return prev.filter((item) => item !== id);
      if (prev.length >= MAX_CONCEPTS) return prev;
      return [...prev, id];
    });
  };

  const handleSubmit = () => {
    const trimmedTopic = topic.trim();
    const payload: ExerciseCreate = {};
    if (selectedIds.length > 0) payload.conceptKeys = selectedIds;
    if (trimmedTopic) payload.topic = trimmedTopic;
    if (language !== 'auto') payload.language = language;
    onCreate(payload);
  };

  return (
    <Dialog
      isOpen={isOpen}
      onOpenChange={handleOpenChange}
      title={CODE_EXERCISE_COPY.createDialogTitle}
      description={CODE_EXERCISE_COPY.createDialogDescription}
    >
      <div className="flex flex-col gap-5">
        {concepts.length > 0 && (
          <div className="flex flex-col gap-2.5">
            <div className="flex items-center justify-between gap-2 text-xs">
              <span className="font-bold text-ink">{CODE_EXERCISE_COPY.createConceptsLabel}</span>
              {selectedIds.length > 0 && (
                <span className="font-semibold text-accent">
                  {toFaNumber(selectedIds.length)} / {toFaNumber(MAX_CONCEPTS)}
                </span>
              )}
            </div>

            <div className="flex max-h-48 flex-wrap gap-2 overflow-y-auto py-1">
              {concepts.map((concept) => {
                const selected = selectedIds.includes(concept.id);
                const disabled = !selected && selectedIds.length >= MAX_CONCEPTS;
                return (
                  <Chip
                    key={concept.id}
                    variant={selected ? 'selected' : 'subtle'}
                    isDisabled={disabled}
                    onPress={() => toggleConcept(concept.id)}
                  >
                    <BidiText>{concept.title}</BidiText>
                  </Chip>
                );
              })}
            </div>
          </div>
        )}

        <div className="flex flex-col gap-2">
          <label htmlFor="exercise-topic-input" className="text-xs font-bold text-ink">
            {CODE_EXERCISE_COPY.createTopicLabel}
          </label>
          <input
            id="exercise-topic-input"
            type="text"
            dir="rtl"
            maxLength={300}
            value={topic}
            onChange={(event) => setTopic(event.target.value)}
            placeholder={CODE_EXERCISE_COPY.createTopicPlaceholder}
            className="h-11 w-full rounded-2xl border border-line bg-paper px-4 text-sm text-ink outline-none transition placeholder:text-ink-soft/60 focus:border-ink"
          />
        </div>

        <div className="flex flex-col gap-2">
          <span className="text-xs font-bold text-ink">{CODE_EXERCISE_COPY.createLanguageLabel}</span>
          <div
            className="flex flex-wrap gap-2"
            role="group"
            aria-label={CODE_EXERCISE_COPY.createLanguageLabel}
          >
            <Chip variant={language === 'auto' ? 'selected' : 'subtle'} onPress={() => setLanguage('auto')}>
              {CODE_EXERCISE_COPY.createLanguageAuto}
            </Chip>
            {LANGUAGES.map((lang) => (
              <Chip
                key={lang}
                variant={language === lang ? 'selected' : 'subtle'}
                onPress={() => setLanguage(lang)}
              >
                {CODE_LANGUAGE_META[lang].label}
              </Chip>
            ))}
          </div>
        </div>

        <div className="flex items-center justify-end gap-2 pt-1">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            isDisabled={isSubmitting}
            onPress={() => handleOpenChange(false)}
          >
            {REVIEW_COPY.cancel}
          </Button>
          <Button type="button" variant="primary" size="sm" isDisabled={isSubmitting} onPress={handleSubmit}>
            {isSubmitting ? <Loader2 className="size-4 animate-spin" /> : <Sparkles className="size-4" />}
            {isSubmitting ? CODE_EXERCISE_COPY.createSubmitting : CODE_EXERCISE_COPY.createCta}
          </Button>
        </div>
      </div>
    </Dialog>
  );
};
