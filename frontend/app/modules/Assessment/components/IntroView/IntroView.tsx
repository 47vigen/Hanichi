import {Link, useNavigate} from '@tanstack/react-router';
import {
  AlertCircle,
  Clock,
  Compass,
  HelpCircle,
  ListChecks,
  Map as MapIcon,
  Settings,
  Sprout
} from 'lucide-react';

import {useSkipAssessment, useStartAssessment} from '@API/Proxy/endpoints/assessment/assessment';
import type {Assessment} from '@API/Proxy/types';

import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import type {ApiError} from '@libs/Http';
import {toFaNumber} from '@utils/number';

const STEPS = [
  {
    icon: MapIcon,
    title: 'نقشه‌ی مفاهیم',
    description: 'مفاهیم کلیدی و پیش‌نیازهای این پروژه به‌ترتیب یادگیری چیده می‌شوند.'
  },
  {
    icon: ListChecks,
    title: 'یک نگاه سریع: «چقدر بلدی؟»',
    description: 'برای هر مفهوم می‌گویی چقدر با آن آشنایی تا وقتت روی چیزهای تکراری نرود.'
  },
  {
    icon: HelpCircle,
    title: 'چند سؤال هدفمند',
    description: 'با چند پرسش کوتاه دقیق‌تر می‌سنجیم از کجا شروع کنی و چه جاهایی را محکم‌تر کنی.'
  }
] as const;

export type IntroViewProps = {
  projectId: string;
  onStarted: (assessment: Assessment, headers: Headers) => void;
  onRefetch: () => void;
};

function StartErrorCard({error, projectId}: {error: ApiError; projectId: string}) {
  if (error.code === 'sources_processing') {
    return (
      <Card className="flex flex-col items-start gap-3 border-accent/40 bg-accent-soft/35 p-5">
        <div className="flex items-center gap-2 font-bold text-ink">
          <Clock className="size-5 shrink-0 text-accent" />
          <span>منابع هنوز در حال خواندن هستند</span>
        </div>
        <p className="text-sm leading-relaxed text-ink-soft">
          بگذار پردازش منابع تمام شود تا نقشه‌ی مفاهیم دقیق‌تر و بر اساس خود منابع تو ساخته شود.
        </p>
        <Link
          to="/projects/$projectId"
          params={{projectId}}
          className="inline-flex h-9 items-center justify-center rounded-full bg-ink px-4 text-sm font-bold text-paper transition hover:bg-ink/90"
        >
          بازگشت به پروژه
        </Link>
      </Card>
    );
  }

  if (error.code === 'awaiting_agent') {
    return (
      <Card className="flex flex-col items-start gap-3 border-accent/40 bg-accent-soft/35 p-5">
        <div className="flex items-center gap-2 font-bold text-ink">
          <Settings className="size-5 shrink-0 text-accent" />
          <span>این کار منتظر مدل متصل از طریق MCP است</span>
        </div>
        <Link
          to="/settings/mcp"
          className="inline-flex h-9 items-center justify-center rounded-full bg-ink px-4 text-sm font-bold text-paper transition hover:bg-ink/90"
        >
          اتصال MCP
        </Link>
      </Card>
    );
  }

  if (error.code === 'ai_not_configured') {
    return (
      <Card className="flex flex-col items-start gap-3 border-accent/40 bg-accent-soft/35 p-5">
        <div className="flex items-center gap-2 font-bold text-ink">
          <Settings className="size-5 shrink-0 text-accent" />
          <span>برای تعیین سطح به مدل قوی نیاز است</span>
        </div>
        <p className="text-sm leading-relaxed text-ink-soft">
          هنوز مدلی برای سطح «قوی» تنظیم نشده است. در تنظیمات مدل‌ها یک کلید API برای مدل قوی اضافه کن و برگرد.
        </p>
        <Link
          to="/settings/models"
          className="inline-flex h-9 items-center justify-center rounded-full bg-ink px-4 text-sm font-bold text-paper transition hover:bg-ink/90"
        >
          رفتن به تنظیمات مدل‌ها
        </Link>
      </Card>
    );
  }

  if (error.status === 429) {
    return (
      <Card className="flex flex-col items-start gap-3 border-danger/30 bg-red-50/60 p-5">
        <div className="flex items-center gap-2 font-bold text-danger">
          <AlertCircle className="size-5 shrink-0" />
          <span>سهمیه‌ی رایگان امروز تمام شده است</span>
        </div>
        <p className="text-sm leading-relaxed text-ink-soft">
          سقف استفاده‌ی رایگان روزانه پر شده است. می‌توانی فردا دوباره امتحان کنی یا کلید API شخصی خودت را در
          تنظیمات وارد کنی.
        </p>
        <Link
          to="/settings/models"
          className="inline-flex h-9 items-center justify-center rounded-full border-2 border-ink px-4 text-sm font-bold text-ink transition hover:bg-ink/5"
        >
          تنظیمات مدل‌ها
        </Link>
      </Card>
    );
  }

  return (
    <Card className="flex items-start gap-3 border-danger/30 bg-red-50/60 p-4 text-sm text-danger">
      <AlertCircle className="mt-0.5 size-4 shrink-0" />
      <p>{error.message}</p>
    </Card>
  );
}

export const IntroView = ({projectId, onStarted, onRefetch}: IntroViewProps) => {
  const navigate = useNavigate();
  const startMutation = useStartAssessment({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 202) {
          onStarted(res.data, res.headers);
        }
      },
      onError: (err) => {
        if (err.code === 'assessment_running') {
          onRefetch();
        }
      }
    }
  });

  const skipMutation = useSkipAssessment({
    mutation: {
      onSuccess: async (res) => {
        if (res.status === 200) {
          onStarted(res.data, res.headers);
          await navigate({to: '/projects/$projectId', params: {projectId}});
        }
      },
      onError: (err) => {
        if (err.code === 'assessment_running') {
          onRefetch();
        }
      }
    }
  });

  const rawError = startMutation.error ?? skipMutation.error;
  const visibleError = rawError && rawError.code !== 'assessment_running' ? rawError : null;
  const isBusy = startMutation.isPending || skipMutation.isPending;

  return (
    <div className="mx-auto flex w-full max-w-xl flex-col lg:max-w-2xl gap-7">
      <div className="flex flex-col gap-3">
        <span className="grid size-12 place-items-center rounded-2xl bg-accent-soft text-accent">
          <Compass className="size-6" />
        </span>
        <h1 className="text-2xl font-black leading-snug tracking-tight sm:text-3xl">تعیین سطح</h1>
        <p className="text-base leading-relaxed text-ink-soft">
          قبل از شروع یادگیری، با هم می‌بینیم الان کجای مسیری تا دقیقاً از جای درست شروع کنیم.
        </p>
      </div>

      <Card className="flex flex-col gap-5 p-6">
        <ol className="flex flex-col gap-5">
          {STEPS.map((step, index) => {
            const Icon = step.icon;
            return (
              <li key={step.title} className="flex items-start gap-4">
                <span className="grid size-10 shrink-0 place-items-center rounded-2xl bg-paper text-ink">
                  <Icon className="size-5" />
                </span>
                <div className="flex flex-col gap-1">
                  <div className="flex items-center gap-2">
                    <span className="text-xs font-bold text-accent">قدم {toFaNumber(index + 1)}</span>
                    <h2 className="text-base font-bold text-ink">{step.title}</h2>
                  </div>
                  <p className="text-sm leading-relaxed text-ink-soft">{step.description}</p>
                </div>
              </li>
            );
          })}
        </ol>

        <div className="flex items-center gap-2 border-t border-line pt-4 text-sm text-ink-soft">
          <Clock className="size-4 shrink-0 text-accent" />
          <span>
            حدود {toFaNumber(5)} تا {toFaNumber(10)} دقیقه زمان می‌برد.
          </span>
        </div>
      </Card>

      {visibleError && <StartErrorCard error={visibleError} projectId={projectId} />}

      <div className="flex flex-col gap-3">
        <Button
          type="button"
          size="lg"
          block
          isDisabled={isBusy}
          onPress={() => startMutation.mutate({projectId})}
        >
          {startMutation.isPending ? 'در حال شروع…' : 'شروع تعیین سطح'}
        </Button>

        <Button
          type="button"
          variant="outline"
          size="md"
          block
          isDisabled={isBusy}
          onPress={() => skipMutation.mutate({projectId})}
        >
          <Sprout className="size-4" />
          {skipMutation.isPending ? 'در حال آماده‌سازی…' : 'تازه‌کارم؛ بدون آزمون از صفر شروع کن'}
        </Button>
      </div>
    </div>
  );
};
