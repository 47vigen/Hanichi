import {useQueryClient} from '@tanstack/react-query';
import {createFileRoute, Link, useNavigate} from '@tanstack/react-router';
import {useAtom} from 'jotai';
import {ArrowRight} from 'lucide-react';
import {useEffect, useRef, useState} from 'react';

import {getGetMeQueryKey} from '@API/Proxy/endpoints/auth/auth';
import {getGetProfileQueryKey, useGetProfile, usePutProfile} from '@API/Proxy/endpoints/profile/profile';
import type {LearnerProfileInput} from '@API/Proxy/types';
import {PutProfileBody} from '@API/Proxy/zod/profile/profile.zod';

import {Button} from '@components/ui/Button';
import {ProgressBar} from '@components/ui/ProgressBar';
import {AppBar} from '@components/widget/AppBar';
import {meQueryOptions, useCurrentUser} from '@libs/Authentication';
import {toFaNumber} from '@utils/number';

import {MultiQuestion} from './components/MultiQuestion';
import {SingleQuestion} from './components/SingleQuestion';
import {SummaryStep} from './components/SummaryStep';
import {TagsQuestion} from './components/TagsQuestion';
import {ONBOARDING_QUESTIONS} from './constants';
import {INITIAL_ONBOARDING_DRAFT, onboardingDraftAtom, onboardingStepAtom} from './hooks';

export const Route = createFileRoute('/_protected/_focus/onboarding')({
  component: OnboardingPage
});

function OnboardingPage() {
  const user = useCurrentUser();
  const queryClient = useQueryClient();
  const navigate = useNavigate();

  const [draft, setDraft] = useAtom(onboardingDraftAtom);
  const [rawStep, setStep] = useAtom(onboardingStepAtom);
  const [validationError, setValidationError] = useState<string | null>(null);
  const seededRef = useRef(false);

  const totalQuestions = ONBOARDING_QUESTIONS.length;
  const step = Math.max(0, Math.min(rawStep, totalQuestions));
  const isSummary = step >= totalQuestions;
  const currentQuestion = isSummary ? null : ONBOARDING_QUESTIONS[step];

  // When redoing onboarding, prefill with the user's saved profile once.
  const existingProfile = useGetProfile({
    query: {
      enabled: Boolean(user.onboardedAt),
      retry: false
    }
  });

  useEffect(() => {
    if (seededRef.current) return;
    if (existingProfile.data?.status === 200) {
      seededRef.current = true;
      const profile = existingProfile.data.data;
      setDraft((prev) => ({
        studyHabit: prev.studyHabit ?? profile.studyHabit,
        preferredTimes: prev.preferredTimes ?? profile.preferredTimes,
        dailyMinutes: prev.dailyMinutes ?? profile.dailyMinutes,
        seriousness: prev.seriousness ?? profile.seriousness,
        deadline: prev.deadline !== undefined ? prev.deadline : (profile.deadline ?? null),
        structure: prev.structure ?? profile.structure,
        methods: prev.methods ?? profile.methods,
        knownTopics: prev.knownTopics && prev.knownTopics.length > 0 ? prev.knownTopics : profile.knownTopics
      }));
    }
  }, [existingProfile.data, setDraft]);

  const putProfile = usePutProfile({
    mutation: {
      onSuccess: async () => {
        setDraft(INITIAL_ONBOARDING_DRAFT);
        setStep(0);
        await queryClient.invalidateQueries({queryKey: getGetProfileQueryKey()});
        await queryClient.invalidateQueries({queryKey: getGetMeQueryKey()});
        // Refresh cached /me before navigating so the Protected layout sees onboardedAt immediately.
        await queryClient.fetchQuery(meQueryOptions());
        await navigate({to: '/'});
      }
    }
  });

  const handleBack = () => {
    setValidationError(null);
    setStep((prev) => Math.max(0, prev - 1));
  };

  const handleNext = () => {
    setValidationError(null);
    setStep((prev) => Math.min(totalQuestions, prev + 1));
  };

  const handleSubmit = () => {
    setValidationError(null);

    if (draft.seriousness === 'deadline' && !draft.deadline) {
      setValidationError('برای هدف با ددلاین مشخص، لطفاً تاریخ ددلاین را وارد کن.');
      return;
    }

    const payload = {
      ...draft,
      deadline: draft.seriousness === 'deadline' ? draft.deadline : null,
      knownTopics: draft.knownTopics ?? []
    };

    const parsed = PutProfileBody.safeParse(payload);
    if (!parsed.success) {
      setValidationError('لطفاً قبل از ساخت برنامه، به همه‌ی سؤال‌های ضروری پاسخ بده.');
      return;
    }

    putProfile.mutate({data: parsed.data});
  };

  const progressValue = isSummary ? totalQuestions : step + 1;
  const progressText = isSummary ? 'مرور نهایی' : `${toFaNumber(step + 1)} از ${toFaNumber(totalQuestions)}`;

  return (
    <div className="flex min-h-dvh flex-col bg-paper">
      <AppBar
        containerClassName="max-w-4xl"
        hideTodayProgress={!user.onboardedAt}
        back={
          step > 0 ? (
            <Button type="button" variant="ghost" size="sm" onPress={handleBack} className="px-2.5">
              <ArrowRight className="size-4" />
              بازگشت
            </Button>
          ) : user.onboardedAt ? (
            <Link
              to="/"
              className="inline-flex shrink-0 items-center gap-1.5 text-sm font-semibold text-ink-soft transition hover:text-ink"
            >
              <ArrowRight className="size-4" />
              انصراف
            </Link>
          ) : undefined
        }
        title={<span>{progressText}</span>}
      />

      <div className="mx-auto w-full max-w-xl px-4 pt-4 md:max-w-3xl lg:max-w-4xl">
        <ProgressBar
          aria-label="پیشرفت آشنایی"
          value={progressValue}
          maxValue={Math.max(1, totalQuestions)}
          size="xs"
          tone="accent"
        />
      </div>

      <main className="mx-auto flex w-full max-w-xl flex-1 flex-col justify-center px-4 py-8 sm:py-12 md:max-w-3xl lg:max-w-4xl">
        {currentQuestion ? (
          <div className="flex flex-col gap-7">
            <div className="flex flex-col gap-2">
              <h1 className="text-2xl font-black leading-snug tracking-tight sm:text-3xl">
                {currentQuestion.title}
              </h1>
              {currentQuestion.subtitle && (
                <p className="text-base text-ink-soft">{currentQuestion.subtitle}</p>
              )}
            </div>

            {currentQuestion.kind === 'single' && (
              <SingleQuestion
                question={currentQuestion}
                value={draft[currentQuestion.field]}
                deadline={draft.deadline}
                onSelect={(val) =>
                  setDraft((prev) => ({
                    ...prev,
                    [currentQuestion.field]: val as LearnerProfileInput[typeof currentQuestion.field]
                  }))
                }
                onDeadlineChange={(deadline) => setDraft((prev) => ({...prev, deadline}))}
                onNext={handleNext}
              />
            )}

            {currentQuestion.kind === 'multi' && (
              <MultiQuestion
                question={currentQuestion}
                values={(draft[currentQuestion.field] as string[] | undefined) ?? []}
                onChange={(vals) =>
                  setDraft((prev) => ({
                    ...prev,
                    [currentQuestion.field]: vals as LearnerProfileInput[typeof currentQuestion.field]
                  }))
                }
                onNext={handleNext}
              />
            )}

            {currentQuestion.kind === 'tags' && (
              <TagsQuestion
                question={currentQuestion}
                values={draft.knownTopics ?? []}
                onChange={(knownTopics) => setDraft((prev) => ({...prev, knownTopics}))}
                onNext={handleNext}
              />
            )}
          </div>
        ) : (
          <SummaryStep
            questions={ONBOARDING_QUESTIONS}
            draft={draft}
            onEditStep={(index) => {
              setValidationError(null);
              setStep(index);
            }}
            onSubmit={handleSubmit}
            isSubmitting={putProfile.isPending}
            errorMessage={validationError ?? putProfile.error?.message ?? null}
          />
        )}
      </main>
    </div>
  );
}
