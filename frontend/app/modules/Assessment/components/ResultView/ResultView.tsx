import {useQueryClient} from '@tanstack/react-query';
import {Link, useNavigate} from '@tanstack/react-router';
import {
  AlertCircle,
  ArrowLeft,
  Check,
  CheckCircle2,
  ChevronDown,
  Flag,
  Lightbulb,
  RotateCcw,
  Target
} from 'lucide-react';
import {useMemo, useState} from 'react';
import {Button as AriaButton, Disclosure, DisclosurePanel} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import {
  getGetAssessmentQueryKey,
  useStartAssessment,
  useUpdateConceptMastery
} from '@API/Proxy/endpoints/assessment/assessment';
import {getGetPlanFeasibilityQueryKey, useGetPlan} from '@API/Proxy/endpoints/plan/plan';
import type {Assessment, AssessmentQuestion, Concept, LearnerLevel, Mastery} from '@API/Proxy/types';
import {LEVEL_META, MASTERY_META} from '@Assessment/constants';
import {PlanSetupCard} from '@Plan/components/PlanSetupCard';
import {MarkdownContent} from '@Reader/components/MarkdownContent';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Chip} from '@components/ui/Chip';
import {Dialog} from '@components/ui/Dialog';
import {toFaNumber} from '@utils/number';

const FALLBACK_LEVEL_LABEL: Record<LearnerLevel, string> = {
  beginner: 'شروع‌کننده',
  intermediate: 'متوسط',
  advanced: 'پیشرفته'
};

const FALLBACK_MASTERY_LABEL: Record<Mastery, string> = {
  none: 'جدید',
  weak: 'ضعیف',
  partial: 'نسبی',
  solid: 'مسلط'
};

const MASTERY_OPTIONS: readonly Mastery[] = ['none', 'weak', 'partial', 'solid'];

const ASSESSMENT_MODE_LABEL: Record<string, string> = {
  skipped_beginner: 'شروع از صفر (بدون آزمون)',
  all_none_completed: 'شروع از پایه (بدون آزمون)',
  self_check_only: 'بر اساس خودارزیابی'
};

const getScoreBadgeVariant = (score: number): 'success' | 'accent' | 'danger' => {
  if (score >= 0.8) return 'success';
  if (score >= 0.4) return 'accent';
  return 'danger';
};

function QuestionReviewItem({
  question,
  index,
  conceptTitle
}: {
  question: AssessmentQuestion;
  index: number;
  conceptTitle?: string;
}) {
  const grade = question.grade;
  const answer = question.answer;
  const scorePercent = grade ? Math.round(grade.score * 100) : null;

  return (
    <Disclosure className="overflow-hidden rounded-card border border-line bg-surface">
      {({isExpanded}) => (
        <>
          <AriaButton
            slot="trigger"
            className="flex w-full cursor-pointer items-center justify-between gap-3 px-5 py-4 text-start transition outline-none hover:bg-paper/60 focus-visible:ring-4 focus-visible:ring-inset focus-visible:ring-accent/30"
          >
            <div className="flex min-w-0 flex-1 flex-wrap items-center gap-2">
              <span className="text-sm font-bold text-ink">سؤال {toFaNumber(index + 1)}</span>
              {conceptTitle && (
                <Badge variant="neutral">
                  <BidiText>{conceptTitle}</BidiText>
                </Badge>
              )}
              {answer?.dontKnow && <Badge variant="neutral">نمی‌دونم</Badge>}
            </div>

            <div className="flex shrink-0 items-center gap-2.5">
              {scorePercent !== null && grade && (
                <Badge variant={getScoreBadgeVariant(grade.score)}>{toFaNumber(scorePercent)}٪</Badge>
              )}
              <ChevronDown
                className={cn(
                  'size-4 text-ink-soft transition-transform duration-200',
                  isExpanded && 'rotate-180'
                )}
              />
            </div>
          </AriaButton>

          <DisclosurePanel className="border-t border-line px-5 py-5">
            <div className="flex flex-col gap-5">
              <div className="[&>*:first-child]:mt-0 [&>*:last-child]:mb-0">
                <MarkdownContent content={question.prompt} />
              </div>

              {question.kind === 'single_choice' ? (
                <ul className="flex flex-col gap-2">
                  {question.options.map((option, optionIndex) => {
                    const isCorrect = grade?.correctChoiceIndex === optionIndex;
                    const isChosen = !answer?.dontKnow && answer?.choiceIndex === optionIndex;
                    const isWrongChoice = isChosen && grade?.correctChoiceIndex != null && !isCorrect;

                    return (
                      <li
                        key={`${question.id}-opt-${optionIndex}`}
                        className={cn(
                          'flex items-center justify-between gap-3 rounded-2xl border px-4 py-3 text-sm',
                          isCorrect
                            ? 'border-emerald-300 bg-emerald-50/80 text-emerald-950'
                            : isWrongChoice
                              ? 'border-danger/40 bg-red-50/70 text-ink'
                              : isChosen
                                ? 'border-ink/40 bg-paper text-ink'
                                : 'border-line bg-paper/40 text-ink-soft'
                        )}
                      >
                        <div className="flex min-w-0 flex-1 items-center gap-2.5">
                          {isCorrect && <Check className="size-4 shrink-0 text-emerald-700" />}
                          <span className="leading-relaxed">
                            <BidiText>{option}</BidiText>
                          </span>
                        </div>
                        <div className="flex shrink-0 items-center gap-1.5">
                          {isChosen && <Badge variant={isWrongChoice ? 'danger' : 'ink'}>پاسخ تو</Badge>}
                          {isCorrect && <Badge variant="success">پاسخ درست</Badge>}
                        </div>
                      </li>
                    );
                  })}
                </ul>
              ) : (
                <div className="flex flex-col gap-1.5 rounded-2xl border border-line bg-paper/60 p-4">
                  <span className="text-xs font-bold text-ink-soft">پاسخ تو</span>
                  {answer?.dontKnow || !answer?.text ? (
                    <p className="text-sm text-ink-soft">نمی‌دونم (بدون پاسخ)</p>
                  ) : (
                    <p className="whitespace-pre-wrap text-sm leading-relaxed text-ink">
                      <BidiText>{answer.text}</BidiText>
                    </p>
                  )}
                </div>
              )}

              {grade?.feedback && (
                <div className="rounded-2xl border border-line bg-paper/50 px-4 py-3.5">
                  <span className="mb-1.5 block text-xs font-bold text-ink-soft">بازخورد مربی</span>
                  <div className="text-sm [&>*:first-child]:mt-0 [&>*:last-child]:mb-0 [&_p]:my-2 [&_p]:text-sm">
                    <MarkdownContent content={grade.feedback} />
                  </div>
                </div>
              )}
            </div>
          </DisclosurePanel>
        </>
      )}
    </Disclosure>
  );
}

export type ResultViewProps = {
  projectId: string;
  assessment: Assessment;
  onRestarted: (assessment: Assessment, headers: Headers) => void;
};

export const ResultView = ({projectId, assessment, onRestarted}: ResultViewProps) => {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [confirmRestartOpen, setConfirmRestartOpen] = useState(false);

  const planQuery = useGetPlan(projectId, {
    query: {
      retry: (failureCount, error) => error.status !== 404 && failureCount < 2
    }
  });
  const hasExistingPlan = planQuery.data?.status === 200;

  const updateMasteryMutation = useUpdateConceptMastery({
    mutation: {
      onSuccess: async (res) => {
        if (res.status === 200) {
          queryClient.setQueryData(getGetAssessmentQueryKey(projectId), res);
          await queryClient.invalidateQueries({queryKey: getGetPlanFeasibilityQueryKey(projectId)});
        }
      }
    }
  });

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

  const sortedQuestions = useMemo(
    () => [...assessment.questions].sort((a, b) => a.position - b.position),
    [assessment.questions]
  );

  const restartMutation = useStartAssessment({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 202) {
          setConfirmRestartOpen(false);
          onRestarted(res.data, res.headers);
        }
      }
    }
  });

  const result = assessment.result;
  const levelMeta = result ? LEVEL_META[result.level] : null;
  const levelLabel = result ? levelMeta?.label || FALLBACK_LEVEL_LABEL[result.level] : '';

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-8 lg:max-w-5xl">
      {result && (
        <Card className="flex flex-col gap-5 border-accent/30 bg-surface p-6 sm:p-8">
          <div className="flex flex-wrap items-center gap-4">
            {levelMeta?.emoji && (
              <span
                aria-hidden
                className="grid size-14 shrink-0 place-items-center rounded-2xl bg-accent-soft text-3xl"
              >
                {levelMeta.emoji}
              </span>
            )}
            <div className="flex flex-col gap-1">
              <div className="flex flex-wrap items-center gap-2">
                <span className="text-xs font-bold text-accent">نتیجه‌ی تعیین سطح</span>
                {ASSESSMENT_MODE_LABEL[assessment.mode] && (
                  <Badge variant="neutral">{ASSESSMENT_MODE_LABEL[assessment.mode]}</Badge>
                )}
              </div>
              <h1 className="text-2xl font-black tracking-tight text-ink sm:text-3xl">{levelLabel}</h1>
              {levelMeta?.description && <p className="text-sm text-ink-soft">{levelMeta.description}</p>}
            </div>
          </div>

          <div className="border-t border-line pt-4 [&>*:first-child]:mt-0 [&>*:last-child]:mb-0">
            <MarkdownContent content={result.summary} />
          </div>

          {(result.strengths.length > 0 || result.gaps.length > 0) && (
            <div className="grid gap-4 pt-1 sm:grid-cols-2">
              <div className="flex flex-col gap-2.5 rounded-2xl border border-emerald-200/80 bg-emerald-50/50 p-4">
                <div className="flex items-center gap-2 text-sm font-bold text-emerald-900">
                  <CheckCircle2 className="size-4 shrink-0 text-emerald-700" />
                  <span>نقاط قوت</span>
                </div>
                {result.strengths.length > 0 ? (
                  <ul className="flex flex-col gap-1.5 text-sm leading-relaxed text-ink">
                    {result.strengths.map((item, idx) => (
                      <li key={`strength-${idx}`} className="flex items-start gap-2">
                        <span aria-hidden className="mt-2 size-1.5 shrink-0 rounded-full bg-emerald-600" />
                        <span>
                          <BidiText>{item}</BidiText>
                        </span>
                      </li>
                    ))}
                  </ul>
                ) : (
                  <p className="text-sm text-ink-soft">موردی ثبت نشده است.</p>
                )}
              </div>

              <div className="flex flex-col gap-2.5 rounded-2xl border border-accent/25 bg-accent-soft/30 p-4">
                <div className="flex items-center gap-2 text-sm font-bold text-ink">
                  <Target className="size-4 shrink-0 text-accent" />
                  <span>جاهایی که باید محکم‌تر شوند</span>
                </div>
                {result.gaps.length > 0 ? (
                  <ul className="flex flex-col gap-1.5 text-sm leading-relaxed text-ink">
                    {result.gaps.map((item, idx) => (
                      <li key={`gap-${idx}`} className="flex items-start gap-2">
                        <span aria-hidden className="mt-2 size-1.5 shrink-0 rounded-full bg-accent" />
                        <span>
                          <BidiText>{item}</BidiText>
                        </span>
                      </li>
                    ))}
                  </ul>
                ) : (
                  <p className="text-sm text-ink-soft">مورد خاصی ثبت نشده است.</p>
                )}
              </div>
            </div>
          )}
        </Card>
      )}

      <section className="flex flex-col gap-4">
        <div className="flex items-baseline justify-between gap-3">
          <h2 className="text-xl font-black tracking-tight text-ink">نقشه‌ی مفاهیم</h2>
          <span className="text-xs font-semibold text-ink-soft">
            به ترتیب پیشنهادی یادگیری ({toFaNumber(sortedConcepts.length)} مفهوم)
          </span>
        </div>

        <ol className="grid gap-3.5 lg:grid-cols-2">
          {sortedConcepts.map((concept) => {
            const isStartConcept = Boolean(result?.startConceptId && result.startConceptId === concept.id);
            const masteryMeta = concept.mastery ? MASTERY_META[concept.mastery] : null;
            const masteryLabel = concept.mastery
              ? masteryMeta?.label || FALLBACK_MASTERY_LABEL[concept.mastery]
              : null;
            const prerequisites = concept.prerequisiteIds
              .map((id) => conceptById.get(id))
              .filter((item): item is Concept => Boolean(item));

            return (
              <li key={concept.id}>
                <Card
                  className={cn(
                    'flex flex-col gap-3.5 p-5 sm:p-6',
                    isStartConcept && 'border-2 border-accent bg-accent-soft/20'
                  )}
                >
                  <div className="flex flex-wrap items-start justify-between gap-2.5">
                    <div className="flex min-w-0 flex-1 flex-wrap items-center gap-2">
                      <span
                        className={cn(
                          'grid size-7 shrink-0 place-items-center rounded-full text-xs font-bold',
                          isStartConcept ? 'bg-accent text-white' : 'bg-paper text-ink-soft'
                        )}
                      >
                        {toFaNumber(concept.position)}
                      </span>
                      <h3 className="text-base font-bold text-ink sm:text-lg">
                        <BidiText>{concept.title}</BidiText>
                      </h3>
                      {concept.phaseTitle && (
                        <Badge variant="neutral" className="text-[11px]">
                          <BidiText>{concept.phaseTitle}</BidiText>
                        </Badge>
                      )}
                      {isStartConcept && (
                        <Badge variant="accent">
                          <Flag className="size-3" />
                          از اینجا شروع کن
                        </Badge>
                      )}
                    </div>

                    <div className="flex flex-wrap items-center gap-1.5">
                      {masteryMeta && masteryLabel && (
                        <Badge variant={masteryMeta.tone}>{masteryLabel}</Badge>
                      )}
                      {concept.masteryConfidence === 'low' && concept.masterySource !== 'user' && (
                        <Badge variant="neutral" className="text-[11px]">
                          اطمینان کم
                        </Badge>
                      )}
                    </div>
                  </div>

                  <p className="text-sm leading-relaxed text-ink-soft">
                    <BidiText>{concept.summary}</BidiText>
                  </p>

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

                  {concept.masteryNote && (
                    <p className="rounded-xl bg-paper/80 px-3.5 py-2.5 text-sm leading-relaxed text-ink">
                      <BidiText>{concept.masteryNote}</BidiText>
                    </p>
                  )}

                  {/* Inline manual mastery correction */}
                  <div className="flex flex-wrap items-center justify-between gap-2 border-t border-line/60 pt-3">
                    <span className="text-[11px] font-semibold text-ink-soft">
                      {concept.masterySource === 'user' ? 'اصلاح‌شده توسط خودت:' : 'دقیق نیست؟ اصلاح کن:'}
                    </span>
                    <div className="flex flex-wrap gap-1">
                      {MASTERY_OPTIONS.map((m) => (
                        <Chip
                          key={m}
                          variant={concept.mastery === m ? 'selected' : 'subtle'}
                          isDisabled={updateMasteryMutation.isPending}
                          className="px-2.5 py-0.5 text-[11px]"
                          onPress={() => {
                            if (concept.mastery === m) return;
                            updateMasteryMutation.mutate({
                              projectId,
                              conceptId: concept.id,
                              data: {mastery: m}
                            });
                          }}
                        >
                          {MASTERY_META[m]?.label || FALLBACK_MASTERY_LABEL[m]}
                        </Chip>
                      ))}
                    </div>
                  </div>

                  {concept.analogy && (
                    <div className="flex items-start gap-2.5 rounded-2xl border border-accent/25 bg-accent-soft/30 px-4 py-3 text-sm">
                      <Lightbulb className="mt-0.5 size-4 shrink-0 text-accent" />
                      <div className="flex flex-col gap-0.5">
                        <span className="text-xs font-bold text-accent">مقایسه با چیزی که بلدی</span>
                        <p className="leading-relaxed text-ink">
                          <BidiText>{concept.analogy}</BidiText>
                        </p>
                      </div>
                    </div>
                  )}
                </Card>
              </li>
            );
          })}
        </ol>
      </section>

      {sortedQuestions.length > 0 && (
        <section className="flex flex-col gap-4">
          <div className="flex items-baseline justify-between gap-3">
            <h2 className="text-xl font-black tracking-tight text-ink">مرور سؤال‌ها و پاسخ‌ها</h2>
            <span className="text-xs font-semibold text-ink-soft">
              {toFaNumber(sortedQuestions.length)} سؤال
            </span>
          </div>

          <div className="flex flex-col gap-3">
            {sortedQuestions.map((question, index) => (
              <QuestionReviewItem
                key={question.id}
                question={question}
                index={index}
                conceptTitle={conceptById.get(question.conceptId)?.title}
              />
            ))}
          </div>
        </section>
      )}

      <Card className="flex flex-col gap-5 p-5 sm:p-6">
        {hasExistingPlan ? (
          <div className="flex flex-wrap items-center justify-between gap-4">
            <Link
              to="/projects/$projectId"
              params={{projectId}}
              className="inline-flex h-12 items-center justify-center gap-2 rounded-full bg-ink px-6 text-base font-bold text-paper transition outline-none hover:bg-ink/90 focus-visible:ring-4 focus-visible:ring-accent/30"
            >
              دیدن برنامه
              <ArrowLeft className="size-4" />
            </Link>
            <Button
              type="button"
              variant="outline"
              size="md"
              isDisabled={restartMutation.isPending}
              onPress={() => setConfirmRestartOpen(true)}
            >
              <RotateCcw className="size-4" />
              تعیین سطح دوباره
            </Button>
          </div>
        ) : (
          <>
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div>
                <h2 className="text-lg font-black text-ink">تنظیم زمان و ساخت برنامه</h2>
                <p className="text-xs text-ink-soft">
                  برنامه دقیقاً متناسب با زمان روزانه و بازهٔ انتخابی تو چیده می‌شود.
                </p>
              </div>
              <Button
                type="button"
                variant="outline"
                size="sm"
                isDisabled={restartMutation.isPending}
                onPress={() => setConfirmRestartOpen(true)}
              >
                <RotateCcw className="size-4" />
                تعیین سطح دوباره
              </Button>
            </div>
            <PlanSetupCard
              projectId={projectId}
              onCreated={async () => {
                await navigate({to: '/projects/$projectId', params: {projectId}});
              }}
            />
          </>
        )}
      </Card>

      <Dialog
        isOpen={confirmRestartOpen}
        onOpenChange={(open) => {
          if (!open) restartMutation.reset();
          setConfirmRestartOpen(open);
        }}
        title="تعیین سطح دوباره انجام شود؟"
        description="نتیجه و نقشه‌ی فعلی جایگزین می‌شود و یک تعیین سطح تازه از ابتدا شروع می‌شود."
      >
        <div className="flex flex-col gap-4">
          {restartMutation.error && (
            <div className="flex items-start gap-2 rounded-2xl border border-danger/30 bg-red-50/70 p-3.5 text-sm text-danger">
              <AlertCircle className="mt-0.5 size-4 shrink-0" />
              <div>
                {restartMutation.error.status === 429 ? (
                  <p>سهمیه‌ی رایگان امروزت تمام شده است.</p>
                ) : restartMutation.error.code === 'awaiting_agent' ? (
                  <p>
                    این کار منتظر مدل متصل از طریق MCP است.{' '}
                    <Link to="/settings/mcp" className="font-bold text-ink underline">
                      اتصال MCP
                    </Link>
                  </p>
                ) : restartMutation.error.code === 'ai_not_configured' ? (
                  <p>
                    مدل قوی تنظیم نشده است.{' '}
                    <Link to="/settings/models" className="font-bold text-ink underline">
                      تنظیمات مدل‌ها
                    </Link>
                  </p>
                ) : (
                  <p>{restartMutation.error.message}</p>
                )}
              </div>
            </div>
          )}

          <div className="flex flex-wrap justify-end gap-2">
            <Button
              type="button"
              variant="ghost"
              size="sm"
              isDisabled={restartMutation.isPending}
              onPress={() => setConfirmRestartOpen(false)}
            >
              انصراف
            </Button>
            <Button
              type="button"
              variant="accent"
              size="sm"
              isDisabled={restartMutation.isPending}
              onPress={() => restartMutation.mutate({projectId})}
            >
              {restartMutation.isPending ? 'در حال شروع…' : 'بله، دوباره شروع کن'}
            </Button>
          </div>
        </div>
      </Dialog>
    </div>
  );
};
