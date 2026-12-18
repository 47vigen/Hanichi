import {useQueryClient} from '@tanstack/react-query';
import {Link} from '@tanstack/react-router';
import {AlertCircle, ArrowLeft, Compass, History, Loader2, RefreshCw, Sparkles, Sprout} from 'lucide-react';
import {useState} from 'react';

import {getGetAssessmentQueryKey, useSkipAssessment} from '@API/Proxy/endpoints/assessment/assessment';
import {useRestorePreviousPlan, useRetryPlan} from '@API/Proxy/endpoints/plan/plan';
import {getGetProjectQueryKey, getListProjectsQueryKey} from '@API/Proxy/endpoints/projects/projects';
import type {Assessment, Plan, Source} from '@API/Proxy/types';
import {PlanErrorAlert} from '@Plan/components/PlanErrorAlert';
import {PlanSetupCard} from '@Plan/components/PlanSetupCard';
import {WaitingPanel} from '@Plan/components/WaitingPanel';
import {PLAN_WAITING_MESSAGES} from '@Plan/constants';
import {DiscoverSourcesDialog} from '@Projects/components/SuggestedSources';

import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {ProgressBar} from '@components/ui/ProgressBar';

export type ProjectNextActionProps = {
  projectId: string;
  projectGoal?: string;
  projectDailyMinutes?: number | null;
  projectStudyDaysPerWeek?: number | null;
  projectTargetDate?: string | null;
  sources: Source[];
  hasProcessingSources: boolean;
  assessment?: Assessment;
  plan?: Plan;
  onPlanUpdated: (plan: Plan, headers: Headers) => void;
  isPlanPollingPaused?: boolean;
  isCheckingPlan?: boolean;
  onManualCheckPlan?: () => void;
};

/** Single prominent next-action panel shown while the project does not yet have a ready plan. */
export const ProjectNextAction = ({
  projectId,
  projectGoal,
  projectDailyMinutes,
  projectStudyDaysPerWeek,
  projectTargetDate,
  sources,
  hasProcessingSources,
  assessment,
  plan,
  onPlanUpdated,
  isPlanPollingPaused = false,
  isCheckingPlan = false,
  onManualCheckPlan
}: ProjectNextActionProps) => {
  const queryClient = useQueryClient();
  const [discoverOpen, setDiscoverOpen] = useState(false);

  const needsSources = sources.length === 0 || sources.every((s) => s.status === 'failed');

  const discoverDialog = (
    <DiscoverSourcesDialog
      projectId={projectId}
      projectGoal={projectGoal}
      isOpen={discoverOpen}
      onOpenChange={setDiscoverOpen}
    />
  );

  const discoverButton = (
    <Button type="button" variant="outline" size="md" onPress={() => setDiscoverOpen(true)} className="h-13">
      <Sparkles className="size-4" />
      پیدا کردن منابع پیشنهادی
    </Button>
  );

  const invalidateAfterPlanChange = async () => {
    await Promise.all([
      queryClient.invalidateQueries({queryKey: ['/api/today']}),
      queryClient.invalidateQueries({queryKey: getGetProjectQueryKey(projectId)}),
      queryClient.invalidateQueries({queryKey: getListProjectsQueryKey()})
    ]);
  };

  const retryPlan = useRetryPlan({
    mutation: {
      onSuccess: async (res) => {
        if (res.status === 202) {
          onPlanUpdated(res.data, res.headers);
          await invalidateAfterPlanChange();
        }
      }
    }
  });

  const restorePlan = useRestorePreviousPlan({
    mutation: {
      onSuccess: async (res) => {
        if (res.status === 200) {
          onPlanUpdated(res.data, res.headers);
          await invalidateAfterPlanChange();
        }
      }
    }
  });

  const skipAssessment = useSkipAssessment({
    mutation: {
      onSuccess: async (res) => {
        if (res.status === 200) {
          queryClient.setQueryData(getGetAssessmentQueryKey(projectId), res);
          await invalidateAfterPlanChange();
        }
      }
    }
  });

  // 1. Sources still processing
  if (hasProcessingSources) {
    const activeSource = sources.find((s) => s.status === 'processing' || s.status === 'queued');
    return (
      <Card className="flex flex-col gap-5 p-6 sm:p-8">
        <div className="flex flex-col gap-1.5">
          <span className="text-xs font-bold text-accent">مرحله‌ی اول</span>
          <h2 className="text-xl font-black tracking-tight text-ink sm:text-2xl">داریم منابع‌ت رو می‌خونیم</h2>
          <p className="max-w-prose text-sm leading-relaxed text-ink-soft">
            {activeSource?.progress ? (
              <BidiText>{activeSource.progress}</BidiText>
            ) : (
              'منابع در حال پردازش هستند. به‌محض آماده شدن، می‌توانی تعیین سطح را شروع کنی.'
            )}
          </p>
        </div>
        <ProgressBar aria-label="در حال خواندن منابع" isIndeterminate size="xs" tone="accent" />
      </Card>
    );
  }

  // 2. Plan generating
  if (plan?.status === 'generating') {
    return (
      <WaitingPanel
        title="در حال ساخت برنامه‌ی یادگیری تو"
        messages={PLAN_WAITING_MESSAGES}
        fallbackMessage="بر اساس سطحت، قدم‌های یادگیری‌ت رو می‌چینیم…"
        hint="به‌محض آماده شدن، برنامه‌ی روزانه‌ات همین‌جا باز می‌شود."
        isPollingPaused={isPlanPollingPaused}
        isChecking={isCheckingPlan}
        onManualCheck={onManualCheckPlan}
      />
    );
  }

  // 3. Plan failed
  if (plan?.status === 'failed') {
    return (
      <>
        <Card className="flex flex-col items-start gap-5 border-danger/30 p-6 sm:p-8">
          <div className="flex items-start gap-3">
            <AlertCircle className="mt-0.5 size-6 shrink-0 text-danger" />
            <div className="flex flex-col gap-1">
              <h2 className="text-xl font-black tracking-tight text-ink">ساختن برنامه ناموفق بود</h2>
              <p className="max-w-prose text-sm leading-relaxed text-ink-soft">
                {plan.error?.trim() ? (
                  <BidiText>{plan.error.trim()}</BidiText>
                ) : (
                  'مشکلی هنگام ساخت برنامه‌ی یادگیری پیش آمد. دوباره تلاش کن.'
                )}
              </p>
            </div>
          </div>

          {(retryPlan.error || restorePlan.error) && (
            <PlanErrorAlert
              error={retryPlan.error ?? restorePlan.error}
              projectId={projectId}
              className="w-full"
            />
          )}

          <div className="flex flex-wrap items-center gap-3">
            <Button
              type="button"
              variant="primary"
              size="md"
              isDisabled={retryPlan.isPending || restorePlan.isPending}
              onPress={() => retryPlan.mutate({projectId})}
            >
              {retryPlan.isPending ? (
                <Loader2 className="size-4 animate-spin" />
              ) : (
                <RefreshCw className="size-4" />
              )}
              تلاش دوباره
            </Button>
            {plan.hasPreviousPlan && (
              <Button
                type="button"
                variant="outline"
                size="md"
                isDisabled={retryPlan.isPending || restorePlan.isPending}
                onPress={() => restorePlan.mutate({projectId})}
              >
                {restorePlan.isPending ? (
                  <Loader2 className="size-4 animate-spin" />
                ) : (
                  <History className="size-4" />
                )}
                بازگشت به برنامهٔ قبلی
              </Button>
            )}
            {needsSources && (
              <Button type="button" variant="outline" size="md" onPress={() => setDiscoverOpen(true)}>
                <Sparkles className="size-4" />
                پیدا کردن منابع پیشنهادی
              </Button>
            )}
          </div>
        </Card>
        {discoverDialog}
      </>
    );
  }

  // 4. Assessment completed, no plan yet
  if (assessment?.status === 'completed') {
    return (
      <>
        <Card className="flex flex-col gap-6 p-6 sm:p-8">
          <div className="flex flex-wrap items-start justify-between gap-3">
            <div className="flex flex-col gap-2">
              <span className="inline-flex w-fit items-center gap-1.5 text-xs font-bold text-accent">
                <Sparkles className="size-3.5" />
                {assessment.mode === 'skipped_beginner' ? 'شروع از صفر آماده است' : 'تعیین سطح کامل شد'}
              </span>
              <h2 className="text-2xl font-black tracking-tight text-ink">تنظیم زمان و ساختن برنامه</h2>
              <p className="max-w-prose text-sm leading-relaxed text-ink-soft">
                زمان مطالعه و بازهٔ زمانی‌ات را مشخص کن تا ببینیم کل مسیر چقدر زمان می‌برد و برنامه دقیقاً متناسب
                با فرصت واقعی تو چیده شود.
              </p>
            </div>
            {needsSources && (
              <Button type="button" variant="outline" size="sm" onPress={() => setDiscoverOpen(true)}>
                <Sparkles className="size-3.5" />
                پیدا کردن منابع
              </Button>
            )}
          </div>

          <PlanSetupCard
            projectId={projectId}
            initialDailyMinutes={projectDailyMinutes}
            initialStudyDaysPerWeek={projectStudyDaysPerWeek}
            initialTargetDate={projectTargetDate}
            onCreated={(created) => onPlanUpdated(created, new Headers())}
          />
        </Card>
        {discoverDialog}
      </>
    );
  }

  // 5. Assessment in progress or failed
  if (assessment) {
    const isFailed = assessment.status === 'failed';
    return (
      <>
        <Card className="flex flex-col items-start gap-6 p-6 sm:p-8">
          <div className="flex flex-col gap-2">
            <span className="text-xs font-bold text-accent">
              {isFailed ? 'تعیین سطح متوقف شد' : 'تعیین سطح در جریان است'}
            </span>
            <h2 className="text-2xl font-black tracking-tight text-ink">
              {isFailed ? 'تعیین سطح را دوباره امتحان کن' : 'تعیین سطح را کامل کن'}
            </h2>
            <p className="max-w-prose text-base leading-relaxed text-ink-soft">
              {isFailed ? (
                assessment.error?.trim() ? (
                  <BidiText>{assessment.error.trim()}</BidiText>
                ) : (
                  'در یکی از مراحل تعیین سطح خطایی پیش آمد. می‌توانی از همان‌جا ادامه دهی.'
                )
              ) : (
                'تعیین سطح نیمه‌کاره مانده است. ادامه‌اش بده تا برنامه‌ی روزانه‌ات دقیقاً برای سطح خودت ساخته شود.'
              )}
            </p>
          </div>

          <div className="flex flex-wrap items-center gap-3">
            <Link
              to="/projects/$projectId/assessment"
              params={{projectId}}
              className="inline-flex h-13 items-center justify-center gap-2 rounded-full bg-ink px-7 text-base font-bold text-paper transition outline-none hover:bg-ink/90 focus-visible:ring-4 focus-visible:ring-accent/30"
            >
              {isFailed ? 'بررسی و تلاش دوباره' : 'ادامه‌ی تعیین سطح'}
              <ArrowLeft className="size-4" />
            </Link>
            {needsSources && discoverButton}
          </div>
        </Card>
        {discoverDialog}
      </>
    );
  }

  // 6. No assessment yet
  return (
    <>
      <Card className="flex flex-col items-start gap-6 p-6 sm:p-8">
        <div className="flex flex-col gap-2">
          <span className="inline-flex w-fit items-center gap-1.5 text-xs font-bold text-accent">
            <Compass className="size-3.5" />
            قدم اول پیش از برنامه
          </span>
          <h2 className="text-2xl font-black tracking-tight text-ink">تعیین سطح کوتاه</h2>
          <p className="max-w-prose text-base leading-relaxed text-ink-soft">
            چند دقیقه‌ی کوتاه بگذار تا ببینیم از این موضوع چه چیزهایی را از قبل بلدی و برنامه‌ی روزانه‌ات را
            دقیقاً از جای درست شروع کنیم.
          </p>
        </div>

        {skipAssessment.error && (
          <PlanErrorAlert error={skipAssessment.error} projectId={projectId} className="w-full" />
        )}

        <div className="flex flex-wrap items-center gap-3">
          <Link
            to="/projects/$projectId/assessment"
            params={{projectId}}
            className="inline-flex h-13 items-center justify-center gap-2 rounded-full bg-ink px-7 text-base font-bold text-paper transition outline-none hover:bg-ink/90 focus-visible:ring-4 focus-visible:ring-accent/30"
          >
            شروع تعیین سطح
            <ArrowLeft className="size-4" />
          </Link>
          <Button
            type="button"
            variant="outline"
            size="md"
            className="h-13"
            isDisabled={skipAssessment.isPending}
            onPress={() => skipAssessment.mutate({projectId})}
          >
            {skipAssessment.isPending ? (
              <Loader2 className="size-4 animate-spin" />
            ) : (
              <Sprout className="size-4" />
            )}
            تازه‌کارم؛ بدون آزمون از صفر شروع کن
          </Button>
          {discoverButton}
        </div>
      </Card>
      {discoverDialog}
    </>
  );
};
