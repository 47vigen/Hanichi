import {Plus} from 'lucide-react';
import {useState, type KeyboardEvent} from 'react';

import {
  putProfileBodyKnownTopicsItemMax,
  putProfileBodyKnownTopicsMax
} from '@API/Proxy/zod/profile/profile.zod';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Chip} from '@components/ui/Chip';
import {toFaNumber} from '@utils/number';

import type {OnboardingQuestion} from '../../types';

type TagsQuestionType = Extract<OnboardingQuestion, {kind: 'tags'}>;

type TagsQuestionProps = {
  question: TagsQuestionType;
  values: string[];
  onChange: (values: string[]) => void;
  onNext: () => void;
};

const SPLIT_PATTERN = /[,،]+/;

export const TagsQuestion = ({question, values, onChange, onNext}: TagsQuestionProps) => {
  const [input, setInput] = useState('');

  const addTags = (raw: string) => {
    const candidates = raw
      .split(SPLIT_PATTERN)
      .map((part) => part.trim())
      .filter(Boolean);

    if (candidates.length === 0) return;

    const existingLower = new Set(values.map((tag) => tag.toLowerCase()));
    const next = [...values];

    for (const candidate of candidates) {
      if (next.length >= putProfileBodyKnownTopicsMax) break;
      const clipped = candidate.slice(0, putProfileBodyKnownTopicsItemMax);
      const lower = clipped.toLowerCase();
      if (!existingLower.has(lower)) {
        existingLower.add(lower);
        next.push(clipped);
      }
    }

    onChange(next);
  };

  const handleInputChange = (nextValue: string) => {
    if (SPLIT_PATTERN.test(nextValue)) {
      const parts = nextValue.split(SPLIT_PATTERN);
      const trailing = parts.pop() ?? '';
      addTags(parts.join(','));
      setInput(trailing);
      return;
    }
    setInput(nextValue);
  };

  const handleKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
    if (event.key === 'Enter') {
      event.preventDefault();
      if (input.trim()) {
        addTags(input);
        setInput('');
      }
    } else if (event.key === 'Backspace' && input === '' && values.length > 0) {
      onChange(values.slice(0, -1));
    }
  };

  const handleAddButton = () => {
    if (!input.trim()) return;
    addTags(input);
    setInput('');
  };

  const toggleSuggestion = (suggestion: string) => {
    const existingIndex = values.findIndex((tag) => tag.toLowerCase() === suggestion.toLowerCase());
    if (existingIndex >= 0) {
      onChange(values.filter((_, idx) => idx !== existingIndex));
    } else if (values.length < putProfileBodyKnownTopicsMax) {
      onChange([...values, suggestion]);
    }
  };

  const removeTag = (index: number) => {
    onChange(values.filter((_, idx) => idx !== index));
  };

  const isAtLimit = values.length >= putProfileBodyKnownTopicsMax;

  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-col gap-3">
        <div className="flex gap-2">
          <input
            type="text"
            value={input}
            onChange={(event) => handleInputChange(event.target.value)}
            onKeyDown={handleKeyDown}
            placeholder={question.placeholder}
            disabled={isAtLimit}
            maxLength={putProfileBodyKnownTopicsItemMax}
            aria-label={question.title}
            className="h-12 min-w-0 flex-1 rounded-2xl border-2 border-line bg-surface px-4 text-base text-ink outline-none transition placeholder:text-ink-soft/60 focus:border-ink disabled:opacity-50"
          />
          <Button
            type="button"
            variant="outline"
            onPress={handleAddButton}
            isDisabled={!input.trim() || isAtLimit}
            aria-label="افزودن موضوع"
            className="shrink-0 px-4"
          >
            <Plus className="size-4" />
            افزودن
          </Button>
        </div>

        <p className="text-xs text-ink-soft">
          با زدن <span className="font-semibold text-ink">Enter</span> یا ویرگول اضافه می‌شود.
          {values.length > 0 && (
            <span className="ms-1">
              ({toFaNumber(values.length)} از {toFaNumber(putProfileBodyKnownTopicsMax)})
            </span>
          )}
        </p>

        {values.length > 0 && (
          <div className="flex flex-wrap gap-2 pt-1">
            {values.map((tag, index) => (
              <Chip
                key={`${tag}-${index}`}
                variant="solid"
                onRemove={() => removeTag(index)}
                removeLabel={`حذف ${tag}`}
              >
                <BidiText>{tag}</BidiText>
              </Chip>
            ))}
          </div>
        )}
      </div>

      {question.suggestions.length > 0 && (
        <div className="flex flex-col gap-2.5">
          <p className="text-sm font-semibold text-ink-soft">پیشنهادهای سریع</p>
          <div className="flex flex-wrap gap-2">
            {question.suggestions.map((suggestion) => {
              const isSelected = values.some((tag) => tag.toLowerCase() === suggestion.toLowerCase());
              return (
                <Chip
                  key={suggestion}
                  variant={isSelected ? 'selected' : 'subtle'}
                  onPress={() => toggleSuggestion(suggestion)}
                  isDisabled={!isSelected && isAtLimit}
                >
                  {suggestion}
                </Chip>
              );
            })}
          </div>
        </div>
      )}

      <Button size="lg" block className="md:w-auto md:min-w-60 md:self-end" onPress={onNext}>
        {values.length > 0 ? 'ادامه' : 'رد کردن و ادامه'}
      </Button>
    </div>
  );
};
