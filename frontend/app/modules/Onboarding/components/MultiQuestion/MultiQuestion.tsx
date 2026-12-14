import {Button} from '@components/ui/Button';
import {ToggleCard} from '@components/ui/ToggleCard';

import type {OnboardingQuestion} from '../../types';

type MultiQuestionType = Extract<OnboardingQuestion, {kind: 'multi'}>;

type MultiQuestionProps = {
  question: MultiQuestionType;
  values: string[];
  onChange: (values: string[]) => void;
  onNext: () => void;
};

export const MultiQuestion = ({question, values, onChange, onNext}: MultiQuestionProps) => {
  const toggleValue = (optionValue: string) => {
    if (values.includes(optionValue)) {
      onChange(values.filter((item) => item !== optionValue));
    } else {
      onChange([...values, optionValue]);
    }
  };

  return (
    <div className="flex flex-col gap-6">
      <div className="grid gap-3 md:grid-cols-2">
        {question.options.map((option) => (
          <ToggleCard
            key={option.value}
            multi
            label={option.label}
            hint={option.hint}
            emoji={option.emoji}
            isSelected={values.includes(option.value)}
            onChange={() => toggleValue(option.value)}
          />
        ))}
      </div>

      <Button
        size="lg"
        block
        className="md:w-auto md:min-w-60 md:self-end"
        onPress={onNext}
        isDisabled={values.length === 0}
      >
        ادامه
      </Button>
    </div>
  );
};
