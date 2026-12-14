import {useEffect, useRef} from 'react';

import {Button} from '@components/ui/Button';
import {TextField} from '@components/ui/TextField';
import {ToggleCard} from '@components/ui/ToggleCard';

import type {OnboardingQuestion} from '../../types';

type SingleQuestionType = Extract<OnboardingQuestion, {kind: 'single'}>;

type SingleQuestionProps = {
  question: SingleQuestionType;
  value: string | number | undefined;
  deadline: string | null | undefined;
  onSelect: (value: string | number) => void;
  onDeadlineChange: (deadline: string | null) => void;
  onNext: () => void;
};

const AUTO_ADVANCE_DELAY_MS = 260;

export const SingleQuestion = ({
  question,
  value,
  deadline,
  onSelect,
  onDeadlineChange,
  onNext
}: SingleQuestionProps) => {
  const timerRef = useRef<number | null>(null);

  useEffect(() => {
    return () => {
      if (timerRef.current !== null) window.clearTimeout(timerRef.current);
    };
  }, []);

  const isDeadlineSelected = question.field === 'seriousness' && value === 'deadline';
  const isDeadlineValid = Boolean(deadline && /^\d{4}-\d{2}-\d{2}$/.test(deadline));

  const handleSelect = (optionValue: string | number) => {
    if (timerRef.current !== null) {
      window.clearTimeout(timerRef.current);
      timerRef.current = null;
    }

    onSelect(optionValue);

    if (question.field === 'seriousness') {
      if (optionValue === 'deadline') return;
      onDeadlineChange(null);
    }

    timerRef.current = window.setTimeout(() => {
      timerRef.current = null;
      onNext();
    }, AUTO_ADVANCE_DELAY_MS);
  };

  return (
    <div className="flex flex-col gap-6">
      <div className="grid gap-3 md:grid-cols-2">
        {question.options.map((option) => (
          <ToggleCard
            key={String(option.value)}
            label={option.label}
            hint={option.hint}
            emoji={option.emoji}
            isSelected={value === option.value}
            onChange={() => handleSelect(option.value)}
          />
        ))}
      </div>

      {isDeadlineSelected && (
        <div className="flex flex-col gap-4 rounded-card border border-line bg-surface p-5">
          <TextField
            label="تاریخ ددلاین"
            type="date"
            ltr
            isRequired
            value={deadline ?? ''}
            onChange={(nextValue) => onDeadlineChange(nextValue || null)}
            minLength={10}
          />
          <Button
            size="lg"
            block
            className="md:w-auto md:min-w-60 md:self-end"
            onPress={onNext}
            isDisabled={!isDeadlineValid}
          >
            ادامه
          </Button>
        </div>
      )}
    </div>
  );
};
