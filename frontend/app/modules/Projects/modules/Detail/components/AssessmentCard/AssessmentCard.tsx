import {Link} from '@tanstack/react-router';
import {AlertCircle, ArrowLeft, CheckCircle2, Compass, Loader2, RefreshCw} from 'lucide-react';

import {useGetAssessment} from '@API/Proxy/endpoints/assessment/assessment';
import type {AssessmentStatus, LearnerLevel} from '@API/Proxy/types';
import {LEVEL_META} from '@Assessment/constants';

import {Badge} from '@components/ui/Badge';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';

const IN_PROGRESS_STEP_LABEL: Record<Exclude<AssessmentStatus, 'completed' | 'failed'>, string> = {
  mapping: 'در حال ساخت نقشه‌ی مفاهیم',
  self_check: 'مرحله‌ی خودارزیابی',
  questioning: 'در حال طراحی سؤال‌ها',
  answering: 'مرحله‌ی پاسخ به سؤال‌ها',
  grading: 'در حال بررسی پاسخ‌ها'
};

const FALLBACK_LEVEL_LABEL: Record<LearnerLevel, string> = {
  beginner: 'شروع‌کننده',
  intermediate: 'متوسط',
  advanced: 'پیشرفته'
};

export type AssessmentCardProps = {
  projectId: string;
  hasProcessingSources: boolean;
};

export const AssessmentCard = ({projectId, hasProcessingSources}: AssessmentCardProps) => {
  const assessmentQuery = useGetAssessment(projectId, {
    query: {
      retry: (failureCount, error) => error.status !== 404 && failureCount < 3,
      refetchInterval: (query) => {
        const res = query.state.data;
        if (res?.status !== 200) return false;
        const {status} = res.data;
        return status === 'mapping' || status === 'questioning' || status === 'grading' ? 3000 : false;
      }
    }
  });

  if (assessmentQuery.isPending) {
    return <Card className="h-28 animate-pulse bg-surface/70" />;
  }

  const isNotFound = assessmentQuery.error?.status === 404;

  if (assessmentQuery.error && !isNotFound) {
    return (
      <Card className="flex flex-wrap items-center justify-between gap-4 p-5 sm:p-6">
        <div className="flex items-start gap-3">
          <AlertCircle className="mt-0.5 size-5 shrink-0 text-danger" />
          <div className="flex flex-col gap-1">
            <h2 className="text-base font-bold text-ink">تعیین سطح</h2>
            <p className="text-sm text-ink-soft">{assessmentQuery.error.message}</p>
          </div>
        </div>
        <Button type="button" variant="outline" size="sm" onPress={() => void assessmentQuery.refetch()}>
          <RefreshCw className="size-3.5" />
          تلاش دوباره
        </Button>
      </Card>
    );
  }

  const assessment = assessmentQuery.data?.status === 200 ? assessmentQuery.data.data : undefined;

  if (!assessment) {
    return (
      <Card className="flex flex-wrap items-center justify-between gap-4 p-5 sm:p-6">
        <div className="flex items-start gap-3.5">
          <span className="grid size-11 shrink-0 place-items-center rounded-2xl bg-accent-soft text-accent">
            <Compass className="size-5" />
          </span>
          <div className="flex flex-col gap-1">
            <h2 className="text-base font-bold text-ink">تعیین سطح</h2>
            <p className="text-sm text-ink-soft">
              {hasProcessingSources
                ? 'منابع هنوز در حال خواندن هستند. به‌محض آماده شدن، می‌توانی تعیین سطح را شروع کنی.'
                : 'چند دقیقه‌ی کوتاه بگذار تا نقشه‌ی مفاهیم و سطح فعلی‌ات مشخص شود.'}
            </p>
          </div>
        </div>

        {hasProcessingSources ? (
          <Button type="button" size="sm" isDisabled>
            شروع تعیین سطح
          </Button>
        ) : (
          <Link
            to="/projects/$projectId/assessment"
            params={{projectId}}
            className="inline-flex h-9 items-center justify-center gap-1.5 rounded-full bg-ink px-4 text-sm font-bold text-paper transition hover:bg-ink/90"
          >
            شروع تعیین سطح
            <ArrowLeft className="size-3.5" />
          </Link>
        )}
      </Card>
    );
  }

  if (assessment.status === 'completed') {
    const level = assessment.result?.level;
    const levelMeta = level ? LEVEL_META[level] : null;
    const levelLabel = level ? levelMeta?.label || FALLBACK_LEVEL_LABEL[level] : 'تکمیل‌شده';

    return (
      <Card className="flex flex-wrap items-center justify-between gap-4 border-emerald-200/80 bg-surface p-5 sm:p-6">
        <div className="flex items-start gap-3.5">
          <span className="grid size-11 shrink-0 place-items-center rounded-2xl bg-emerald-100 text-emerald-800">
            {levelMeta?.emoji ? (
              <span aria-hidden className="text-xl">
                {levelMeta.emoji}
              </span>
            ) : (
              <CheckCircle2 className="size-5" />
            )}
          </span>
          <div className="flex flex-col gap-1">
            <div className="flex flex-wrap items-center gap-2">
              <h2 className="text-base font-bold text-ink">تعیین سطح</h2>
              <Badge variant="success">{levelLabel}</Badge>
            </div>
            <p className="text-sm text-ink-soft">
              {levelMeta?.description || 'نقشه‌ی مفاهیم و نتیجه‌ی تعیین سطح آماده است.'}
            </p>
          </div>
        </div>

        <Link
          to="/projects/$projectId/assessment"
          params={{projectId}}
          className="inline-flex h-9 items-center justify-center gap-1.5 rounded-full bg-ink px-4 text-sm font-bold text-paper transition hover:bg-ink/90"
        >
          دیدن نتیجه
          <ArrowLeft className="size-3.5" />
        </Link>
      </Card>
    );
  }

  if (assessment.status === 'failed') {
    return (
      <Card className="flex flex-wrap items-center justify-between gap-4 border-danger/30 bg-surface p-5 sm:p-6">
        <div className="flex items-start gap-3.5">
          <span className="grid size-11 shrink-0 place-items-center rounded-2xl bg-red-100 text-danger">
            <AlertCircle className="size-5" />
          </span>
          <div className="flex flex-col gap-1">
            <div className="flex flex-wrap items-center gap-2">
              <h2 className="text-base font-bold text-ink">تعیین سطح</h2>
              <Badge variant="danger">ناموفق</Badge>
            </div>
            <p className="text-sm text-ink-soft">
              {assessment.error?.trim() || 'اجرای تعیین سطح با خطا متوقف شد.'}
            </p>
          </div>
        </div>

        <Link
          to="/projects/$projectId/assessment"
          params={{projectId}}
          className="inline-flex h-9 items-center justify-center gap-1.5 rounded-full border-2 border-ink px-4 text-sm font-bold text-ink transition hover:bg-ink/5"
        >
          بررسی و تلاش دوباره
          <ArrowLeft className="size-3.5" />
        </Link>
      </Card>
    );
  }

  const isRunningStage =
    assessment.status === 'mapping' || assessment.status === 'questioning' || assessment.status === 'grading';

  return (
    <Card className="flex flex-wrap items-center justify-between gap-4 border-accent/35 bg-surface p-5 sm:p-6">
      <div className="flex items-start gap-3.5">
        <span className="grid size-11 shrink-0 place-items-center rounded-2xl bg-accent-soft text-accent">
          {isRunningStage ? <Loader2 className="size-5 animate-spin" /> : <Compass className="size-5" />}
        </span>
        <div className="flex flex-col gap-1">
          <div className="flex flex-wrap items-center gap-2">
            <h2 className="text-base font-bold text-ink">تعیین سطح</h2>
            <Badge variant="accent">{IN_PROGRESS_STEP_LABEL[assessment.status]}</Badge>
          </div>
          <p className="text-sm text-ink-soft">تعیین سطح در جریان است. هر وقت خواستی می‌توانی ادامه‌اش بدهی.</p>
        </div>
      </div>

      <Link
        to="/projects/$projectId/assessment"
        params={{projectId}}
        className="inline-flex h-9 items-center justify-center gap-1.5 rounded-full bg-accent px-4 text-sm font-bold text-white transition hover:bg-accent/90"
      >
        ادامه‌ی تعیین سطح
        <ArrowLeft className="size-3.5" />
      </Link>
    </Card>
  );
};
