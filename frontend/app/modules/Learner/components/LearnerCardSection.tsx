import {useQueryClient} from '@tanstack/react-query';
import {Check, IdCard, Loader2, Pencil, RotateCcw, X} from 'lucide-react';
import {type FormEvent, useState} from 'react';
import {cn} from 'tailwind-variants';

import {getGetLearnerMemoryQueryKey, useUpdateLearnerCard} from '@API/Proxy/endpoints/learner/learner';
import type {LearnerCard, LearnerCardField, LearnerCardInput} from '@API/Proxy/types';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {toFaNumber} from '@utils/number';

import {LearnerErrorAlert} from './LearnerErrorAlert';

type LearnerCardFieldKey = keyof LearnerCardInput;

const LEARNER_CARD_FIELDS: ReadonlyArray<{
  key: LearnerCardFieldKey;
  label: string;
  placeholder: string;
}> = [
  {key: 'goal', label: 'هدف', placeholder: 'مثلاً: تسلط بر طراحی سیستم و معماری بک‌اند'},
  {key: 'level', label: 'سطح', placeholder: 'مثلاً: متوسط در Go و TypeScript'},
  {key: 'style', label: 'سبک یادگیری', placeholder: 'مثلاً: مثال‌های کوتاه و تمرین عملی'},
  {key: 'schedule', label: 'برنامه', placeholder: 'مثلاً: روزی ۳۰ دقیقه، بیشتر شب‌ها'},
  {key: 'focus', label: 'تمرکز فعلی', placeholder: 'مثلاً: الگوریتم‌های گراف و بهینه‌سازی SQL'}
];

const MAX_FIELD_LENGTH = 120;

export type LearnerCardSectionProps = {
  card?: LearnerCard | null;
};

type DraftValues = Record<LearnerCardFieldKey, string>;

const buildDraft = (card?: LearnerCard | null): DraftValues => ({
  goal: card?.goal?.value ?? '',
  level: card?.level?.value ?? '',
  style: card?.style?.value ?? '',
  schedule: card?.schedule?.value ?? '',
  focus: card?.focus?.value ?? ''
});

const getField = (card: LearnerCard | null | undefined, key: LearnerCardFieldKey): LearnerCardField | null =>
  card?.[key] ?? null;

/** Compact 5-row learner card shown at the top of the Memory page with inline edit and per-field AI reset. */
export const LearnerCardSection = ({card}: LearnerCardSectionProps) => {
  const queryClient = useQueryClient();
  const [isEditing, setIsEditing] = useState(false);
  const [draft, setDraft] = useState<DraftValues>(() => buildDraft(card));
  const [resettingKey, setResettingKey] = useState<LearnerCardFieldKey | null>(null);

  const updateCard = useUpdateLearnerCard();

  const handleStartEdit = () => {
    updateCard.reset();
    setDraft(buildDraft(card));
    setIsEditing(true);
  };

  const handleCancel = () => {
    updateCard.reset();
    setDraft(buildDraft(card));
    setIsEditing(false);
  };

  const handleResetField = async (key: LearnerCardFieldKey) => {
    setResettingKey(key);
    updateCard.reset();
    try {
      await updateCard.mutateAsync({data: {[key]: ''}});
      await queryClient.invalidateQueries({queryKey: getGetLearnerMemoryQueryKey()});
      setDraft((prev) => ({...prev, [key]: ''}));
    } finally {
      setResettingKey((prev) => (prev === key ? null : prev));
    }
  };

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const payload: LearnerCardInput = {};
    let hasChanges = false;

    for (const {key} of LEARNER_CARD_FIELDS) {
      const currentVal = (getField(card, key)?.value ?? '').trim();
      const nextVal = draft[key].trim();
      if (nextVal !== currentVal) {
        payload[key] = nextVal;
        hasChanges = true;
      }
    }

    if (!hasChanges) {
      setIsEditing(false);
      return;
    }

    await updateCard.mutateAsync({data: payload});
    await queryClient.invalidateQueries({queryKey: getGetLearnerMemoryQueryKey()});
    setIsEditing(false);
  };

  const isBusy = updateCard.isPending;

  return (
    <Card className="motion-fade flex flex-col gap-4 p-5 sm:p-6">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="flex flex-col gap-1">
          <div className="flex items-center gap-2">
            <IdCard className="size-4 text-accent" aria-hidden="true" />
            <h2 className="text-base font-black text-ink">کارت یادگیرنده</h2>
          </div>
          <p className="text-xs text-ink-soft">این خلاصه در همهٔ درخواست‌ها به AI داده می‌شود.</p>
        </div>

        {!isEditing && (
          <Button type="button" variant="outline" size="sm" onPress={handleStartEdit}>
            <Pencil className="size-3.5" aria-hidden="true" />
            ویرایش
          </Button>
        )}
      </div>

      {updateCard.error && <LearnerErrorAlert error={updateCard.error} />}

      {isEditing ? (
        <form onSubmit={(event) => void handleSubmit(event)} className="flex flex-col gap-4">
          <div className="grid gap-3.5 sm:grid-cols-2">
            {LEARNER_CARD_FIELDS.map(({key, label, placeholder}, index) => {
              const field = getField(card, key);
              const isUserSource = field?.source === 'user';
              const value = draft[key];
              const isFieldResetting = resettingKey === key;

              return (
                <div
                  key={key}
                  className={cn(
                    'flex flex-col gap-1.5',
                    index === LEARNER_CARD_FIELDS.length - 1 && 'sm:col-span-2'
                  )}
                >
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <label
                      htmlFor={`learner-card-${key}`}
                      className="flex items-center gap-1.5 text-xs font-bold text-ink-soft"
                    >
                      <span>{label}</span>
                      {isUserSource && <Badge variant="accent">ویرایش‌شده توسط تو</Badge>}
                    </label>

                    <div className="flex items-center gap-2">
                      {isUserSource && (
                        <button
                          type="button"
                          disabled={isBusy}
                          onClick={() => void handleResetField(key)}
                          className="inline-flex cursor-pointer items-center gap-1 rounded-full px-2 py-0.5 text-[11px] font-semibold text-ink-soft transition hover:bg-ink/5 hover:text-ink disabled:cursor-not-allowed disabled:opacity-50"
                        >
                          {isFieldResetting ? (
                            <Loader2 className="size-3 animate-spin" aria-hidden="true" />
                          ) : (
                            <RotateCcw className="size-3" aria-hidden="true" />
                          )}
                          بازگشت به نسخهٔ AI
                        </button>
                      )}
                      <span className="text-[11px] font-medium text-ink-soft">
                        {toFaNumber(value.length)}/{toFaNumber(MAX_FIELD_LENGTH)}
                      </span>
                    </div>
                  </div>

                  <input
                    id={`learner-card-${key}`}
                    type="text"
                    dir="rtl"
                    maxLength={MAX_FIELD_LENGTH}
                    value={value}
                    disabled={isBusy}
                    placeholder={placeholder}
                    onChange={(event) => setDraft((prev) => ({...prev, [key]: event.target.value}))}
                    className="h-11 w-full rounded-2xl border-2 border-line bg-paper px-3.5 text-sm text-ink transition outline-none placeholder:text-ink-soft/55 focus:border-ink disabled:opacity-50"
                  />
                </div>
              );
            })}
          </div>

          <div className="flex items-center justify-end gap-2 border-t border-line/60 pt-3">
            <Button type="button" variant="ghost" size="sm" isDisabled={isBusy} onPress={handleCancel}>
              <X className="size-3.5" aria-hidden="true" />
              انصراف
            </Button>
            <Button type="submit" variant="primary" size="sm" isDisabled={isBusy}>
              {isBusy && !resettingKey ? (
                <Loader2 className="size-3.5 animate-spin" aria-hidden="true" />
              ) : (
                <Check className="size-3.5" aria-hidden="true" />
              )}
              ذخیره
            </Button>
          </div>
        </form>
      ) : (
        <dl className="divide-y divide-line/60 rounded-2xl border border-line/70 bg-paper/40">
          {LEARNER_CARD_FIELDS.map(({key, label}) => {
            const field = getField(card, key);
            const hasValue = Boolean(field?.value?.trim());
            const isUserSource = field?.source === 'user';

            return (
              <div
                key={key}
                className="flex flex-col gap-1 px-4 py-3 sm:flex-row sm:items-center sm:justify-between sm:gap-4"
              >
                <dt className="shrink-0 text-xs font-bold text-ink-soft sm:w-28">{label}</dt>
                <dd className="flex min-w-0 flex-1 flex-wrap items-center justify-between gap-2 text-sm">
                  {hasValue && field ? (
                    <span className="font-semibold text-ink">
                      <BidiText>{field.value}</BidiText>
                    </span>
                  ) : (
                    <span className="text-ink-soft/75">هنوز مشخص نیست</span>
                  )}

                  {isUserSource && (
                    <Badge variant="accent" className="shrink-0">
                      ویرایش‌شده توسط تو
                    </Badge>
                  )}
                </dd>
              </div>
            );
          })}
        </dl>
      )}
    </Card>
  );
};
