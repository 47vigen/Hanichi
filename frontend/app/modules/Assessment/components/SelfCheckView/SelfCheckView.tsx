import {useAtom} from 'jotai';
import {AlertCircle, ArrowLeft, Lightbulb} from 'lucide-react';
import {useMemo} from 'react';
import {Radio, RadioGroup} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import {useSubmitSelfCheck} from '@API/Proxy/endpoints/assessment/assessment';
import type {Assessment, Concept, SelfRating} from '@API/Proxy/types';
import {SELF_RATING_META} from '@Assessment/constants';
import {getSelfCheckDraftAtom, INITIAL_SELF_CHECK_DRAFT} from '@Assessment/hooks';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Chip} from '@components/ui/Chip';
import {ProgressBar} from '@components/ui/ProgressBar';
import {toFaNumber} from '@utils/number';

const RATING_OPTIONS: readonly SelfRating[] = ['know', 'some', 'none'];

export type SelfCheckViewProps = {
  projectId: string;
  assessment: Assessment;
  onSubmitted: (assessment: Assessment, headers: Headers) => void;
};

export const SelfCheckView = ({projectId, assessment, onSubmitted}: SelfCheckViewProps) => {
  const draftAtom = useMemo(() => getSelfCheckDraftAtom(assessment.id), [assessment.id]);
  const [draft, setDraft] = useAtom(draftAtom);

  const sortedConcepts = useMemo(
    () => [...assessment.concepts].sort((a, b) => a.position - b.position),
    [assessment.concepts]
  );

  const conceptById = useMemo(() => {
    const map = new Map<string, Concept>();
    for (const concept of sortedConcepts) {
      map.set(concept.id, concept);
    }
    return map;
  }, [sortedConcepts]);

  const ratings = useMemo(() => {
    const merged: Record<string, SelfRating> = {};
    for (const concept of sortedConcepts) {
      const value = draft[concept.id] ?? concept.selfRating ?? undefined;
      if (value) merged[concept.id] = value;
    }
    return merged;
  }, [draft, sortedConcepts]);

  const ratedCount = Object.keys(ratings).length;
  const totalCount = sortedConcepts.length;
  const allRated = totalCount > 0 && ratedCount === totalCount;

  const submitMutation = useSubmitSelfCheck({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 202) {
          setDraft(INITIAL_SELF_CHECK_DRAFT);
          onSubmitted(res.data, res.headers);
        }
      }
    }
  });

  const handleRate = (conceptId: string, value: string) => {
    const rating = value as SelfRating;
    setDraft((prev) => ({...prev, [conceptId]: rating}));
  };

  const handleSubmit = () => {
    if (!allRated) return;
    submitMutation.mutate({
      projectId,
      data: {
        ratings: sortedConcepts.map((concept) => ({
          conceptId: concept.id,
          rating: ratings[concept.id]
        }))
      }
    });
  };

  return (
    <div className="mx-auto flex w-full max-w-2xl flex-col lg:max-w-5xl gap-6">
      <header className="flex flex-col gap-4">
        <div className="flex flex-wrap items-end justify-between gap-3">
          <div className="flex flex-col gap-1.5">
            <h1 className="text-2xl font-black tracking-tight sm:text-3xl">چقدر با این مفاهیم آشنایی؟</h1>
            <p className="text-sm leading-relaxed text-ink-soft sm:text-base">
              صادقانه انتخاب کن؛ این کمک می‌کند فقط سؤال‌های لازم را از تو بپرسیم.
            </p>
          </div>
          <span className="shrink-0 rounded-full bg-surface px-3.5 py-1.5 text-xs font-bold text-ink border border-line">
            {toFaNumber(ratedCount)} از {toFaNumber(totalCount)}
          </span>
        </div>

        <ProgressBar
          aria-label="پیشرفت خودارزیابی"
          value={ratedCount}
          maxValue={Math.max(1, totalCount)}
          size="xs"
          tone="accent"
        />
      </header>

      <div className="grid gap-4 lg:grid-cols-2">
        {sortedConcepts.map((concept) => {
          const prerequisites = concept.prerequisiteIds
            .map((id) => conceptById.get(id))
            .filter((item): item is Concept => Boolean(item));
          const selected = ratings[concept.id] ?? '';

          return (
            <Card key={concept.id} className="flex flex-col gap-4 p-5 sm:p-6">
              <div className="flex items-start justify-between gap-3">
                <div className="flex min-w-0 flex-1 flex-col gap-1.5">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="grid size-6 shrink-0 place-items-center rounded-full bg-paper text-xs font-bold text-ink-soft">
                      {toFaNumber(concept.position)}
                    </span>
                    <h2 className="text-lg font-bold text-ink">
                      <BidiText>{concept.title}</BidiText>
                    </h2>
                  </div>
                  <p className="text-sm leading-relaxed text-ink-soft">
                    <BidiText>{concept.summary}</BidiText>
                  </p>
                </div>
              </div>

              {prerequisites.length > 0 && (
                <div className="flex flex-wrap items-center gap-1.5">
                  <span className="text-xs font-semibold text-ink-soft">پیش‌نیازها:</span>
                  {prerequisites.map((prereq) => (
                    <Chip key={prereq.id} variant="subtle" className="px-2.5 py-0.5 text-xs">
                      <BidiText>{prereq.title}</BidiText>
                    </Chip>
                  ))}
                </div>
              )}

              {concept.analogy && (
                <div className="flex items-start gap-2.5 rounded-2xl border border-accent/25 bg-accent-soft/35 px-4 py-3 text-sm">
                  <Lightbulb className="mt-0.5 size-4 shrink-0 text-accent" />
                  <div className="flex flex-col gap-0.5">
                    <span className="text-xs font-bold text-accent">مقایسه با چیزی که بلدی</span>
                    <p className="leading-relaxed text-ink">
                      <BidiText>{concept.analogy}</BidiText>
                    </p>
                  </div>
                </div>
              )}

              <RadioGroup
                aria-label={`میزان آشنایی با ${concept.title}`}
                value={selected}
                onChange={(val) => handleRate(concept.id, val)}
                orientation="horizontal"
                className="grid grid-cols-3 gap-2 rounded-2xl bg-paper p-1.5"
              >
                {RATING_OPTIONS.map((optionKey) => {
                  const meta = SELF_RATING_META[optionKey];
                  return (
                    <Radio
                      key={optionKey}
                      value={optionKey}
                      className={({isSelected, isFocusVisible}) =>
                        cn(
                          'flex cursor-pointer flex-col items-center justify-center gap-0.5 rounded-xl px-2 py-2.5 text-center transition outline-none',
                          isSelected ? 'bg-ink text-paper shadow-sm' : 'text-ink hover:bg-surface/80',
                          isFocusVisible && 'ring-4 ring-accent/30'
                        )
                      }
                    >
                      {({isSelected}) => (
                        <>
                          <span className="flex items-center gap-1.5 text-sm font-bold">
                            {meta.emoji && <span aria-hidden>{meta.emoji}</span>}
                            <span>{meta.label}</span>
                          </span>
                          {meta.hint && (
                            <span
                              className={cn(
                                'hidden text-[11px] sm:block',
                                isSelected ? 'text-paper/80' : 'text-ink-soft'
                              )}
                            >
                              {meta.hint}
                            </span>
                          )}
                        </>
                      )}
                    </Radio>
                  );
                })}
              </RadioGroup>
            </Card>
          );
        })}
      </div>

      {submitMutation.error && (
        <Card className="flex items-start gap-3 border-danger/30 bg-red-50/60 p-4 text-sm text-danger">
          <AlertCircle className="mt-0.5 size-4 shrink-0" />
          <p>
            {submitMutation.error.status === 429
              ? 'سهمیه‌ی رایگان امروزت تمام شده است. لطفاً فردا امتحان کن یا کلید شخصی خودت را در تنظیمات مدل‌ها وارد کن.'
              : submitMutation.error.message}
          </p>
        </Card>
      )}

      <div className="sticky bottom-4 z-10">
        <Card className="flex flex-wrap items-center justify-between gap-3 bg-surface/95 p-4 backdrop-blur">
          <p className="text-sm text-ink-soft">
            {allRated
              ? 'همه‌ی مفاهیم مشخص شدند. آماده‌ای بریم سراغ سؤال‌ها؟'
              : `${toFaNumber(totalCount - ratedCount)} مفهوم دیگر باقی مانده است.`}
          </p>
          <Button
            type="button"
            variant="primary"
            size="md"
            isDisabled={!allRated || submitMutation.isPending}
            onPress={handleSubmit}
          >
            {submitMutation.isPending ? 'در حال ثبت…' : 'ادامه به سؤال‌ها'}
            <ArrowLeft className="size-4" />
          </Button>
        </Card>
      </div>
    </div>
  );
};
