import {Check, Globe, Lock} from 'lucide-react';
import {Radio, RadioGroup} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import type {GroupAccess} from '@API/Proxy/types';

import {GROUP_ACCESS_META, GROUP_ACCESS_ORDER} from '../constants';

export type GroupAccessRadioProps = {
  value: GroupAccess;
  onChange: (value: GroupAccess) => void;
  label?: string;
  isDisabled?: boolean;
};

export const GroupAccessRadio = ({
  value,
  onChange,
  label = 'نوع دسترسی گروه',
  isDisabled
}: GroupAccessRadioProps) => (
  <RadioGroup
    value={value}
    onChange={(val) => onChange(val as GroupAccess)}
    isDisabled={isDisabled}
    aria-label={label}
    className="flex flex-col gap-2.5"
  >
    <span className="text-sm font-semibold text-ink-soft">{label}</span>
    <div className="grid gap-3 sm:grid-cols-2">
      {GROUP_ACCESS_ORDER.map((option) => {
        const meta = GROUP_ACCESS_META[option];
        const Icon = option === 'public' ? Globe : Lock;
        return (
          <Radio key={option} value={option} className="cursor-pointer rounded-2xl outline-none">
            {({isSelected, isFocusVisible}) => (
              <div
                className={cn(
                  'flex h-full flex-col gap-1.5 rounded-2xl border-2 p-3.5 transition',
                  isSelected
                    ? 'border-accent bg-accent-soft/35'
                    : 'border-line bg-surface hover:border-ink/30',
                  isFocusVisible && 'ring-4 ring-accent/30',
                  isDisabled && 'opacity-50'
                )}
              >
                <div className="flex items-center justify-between gap-2">
                  <span className="inline-flex items-center gap-1.5 text-sm font-bold text-ink">
                    <Icon className="size-4 text-ink-soft" aria-hidden="true" />
                    {meta.label}
                  </span>
                  <span
                    aria-hidden="true"
                    className={cn(
                      'grid size-5 place-items-center rounded-full border-2 transition',
                      isSelected ? 'border-accent bg-accent text-on-accent' : 'border-line bg-surface'
                    )}
                  >
                    {isSelected && <Check className="size-3 stroke-[3]" />}
                  </span>
                </div>
                <p className="text-xs leading-relaxed text-ink-soft">{meta.description}</p>
              </div>
            )}
          </Radio>
        );
      })}
    </div>
  </RadioGroup>
);
