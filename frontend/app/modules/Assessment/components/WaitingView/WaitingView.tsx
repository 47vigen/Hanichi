import {Check, RefreshCw, Sparkles} from 'lucide-react';
import {useEffect, useState} from 'react';
import {cn} from 'tailwind-variants';

import type {AssessmentStage} from '@API/Proxy/types';
import {WAITING_MESSAGES} from '@Assessment/constants';
import {McpAwaitingNotice} from '@Settings/modules/Mcp/components/McpAwaitingNotice';

import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {ProgressBar} from '@components/ui/ProgressBar';
import {toFaNumber} from '@utils/number';

const STEPPER_ITEMS = ['نقشه‌ی مفاهیم', 'خودارزیابی', 'سؤال‌ها', 'نتیجه'] as const;

const ACTIVE_STEP_BY_STAGE: Record<AssessmentStage, number> = {
  mapping: 0,
  questioning: 2,
  grading: 3
};

const STAGE_TITLE: Record<AssessmentStage, string> = {
  mapping: 'در حال ساخت نقشه‌ی مفاهیم',
  questioning: 'در حال طراحی سؤال‌های هدفمند',
  grading: 'در حال بررسی پاسخ‌ها و ساخت نتیجه'
};

const FALLBACK_MESSAGE: Record<AssessmentStage, string> = {
  mapping: 'داریم مفاهیم اصلی و ترتیب یادگیری را آماده می‌کنیم…',
  questioning: 'بر اساس خودارزیابی تو چند سؤال کوتاه و دقیق می‌چینیم…',
  grading: 'پاسخ‌هایت را می‌خوانیم تا نقشه‌ی تسلطت آماده شود…'
};

const ROTATE_INTERVAL_MS = 4000;
const FADE_DURATION_MS = 240;

export type WaitingViewProps = {
  stage: AssessmentStage;
  isPollingPaused?: boolean;
  isChecking?: boolean;
  onManualCheck?: () => void;
};

export const WaitingView = ({
  stage,
  isPollingPaused = false,
  isChecking = false,
  onManualCheck
}: WaitingViewProps) => {
  const messages = WAITING_MESSAGES[stage];
  const [rotation, setRotation] = useState<{stage: AssessmentStage; index: number; isFading: boolean}>({
    stage,
    index: 0,
    isFading: false
  });

  useEffect(() => {
    if (messages.length <= 1) return;

    let fadeTimer: number | null = null;
    const interval = window.setInterval(() => {
      setRotation((prev) => ({
        stage,
        index: prev.stage === stage ? prev.index : 0,
        isFading: true
      }));
      fadeTimer = window.setTimeout(() => {
        setRotation((prev) => ({
          stage,
          index: ((prev.stage === stage ? prev.index : 0) + 1) % messages.length,
          isFading: false
        }));
      }, FADE_DURATION_MS);
    }, ROTATE_INTERVAL_MS);

    return () => {
      window.clearInterval(interval);
      if (fadeTimer !== null) window.clearTimeout(fadeTimer);
    };
  }, [messages.length, stage]);

  const activeStep = ACTIVE_STEP_BY_STAGE[stage];
  const messageIndex = rotation.stage === stage ? rotation.index : 0;
  const isFading = rotation.stage === stage && rotation.isFading;
  const currentMessage = messages[messageIndex] || FALLBACK_MESSAGE[stage];

  return (
    <div className="mx-auto flex w-full max-w-xl flex-col lg:max-w-2xl gap-8">
      <nav aria-label="مراحل تعیین سطح" className="w-full">
        <ol className="grid grid-cols-4">
          {STEPPER_ITEMS.map((label, index) => {
            const isDone = index < activeStep;
            const isActive = index === activeStep;
            const hasConnector = index < STEPPER_ITEMS.length - 1;
            return (
              <li key={label} className="relative flex flex-col items-center gap-2 px-1 text-center">
                {hasConnector && (
                  <span
                    aria-hidden="true"
                    className={cn(
                      'pointer-events-none absolute start-[calc(50%+1.25rem)] top-4 h-0.5 w-[calc(100%-2.5rem)] -translate-y-1/2 rounded-full transition-colors',
                      isDone ? 'bg-ink' : 'bg-line'
                    )}
                  />
                )}
                <span
                  className={cn(
                    'relative z-10 grid size-8 place-items-center rounded-full border-2 text-xs font-bold transition',
                    isDone && 'border-ink bg-ink text-paper',
                    isActive && 'border-accent bg-accent-soft text-accent',
                    !isDone && !isActive && 'border-line bg-surface text-ink-soft'
                  )}
                >
                  {isDone ? <Check className="size-4 stroke-[2.5]" /> : toFaNumber(index + 1)}
                </span>
                <span
                  className={cn(
                    'text-xs leading-snug',
                    isActive ? 'font-bold text-ink' : isDone ? 'font-semibold text-ink' : 'text-ink-soft'
                  )}
                >
                  {label}
                </span>
              </li>
            );
          })}
        </ol>
      </nav>

      <Card className="flex flex-col items-center gap-6 px-6 py-10 text-center sm:px-10">
        <div className="relative grid size-16 place-items-center">
          <span
            aria-hidden
            className="absolute inset-0 animate-ping rounded-full bg-accent/15 [animation-duration:2.6s]"
          />
          <span className="relative grid size-14 place-items-center rounded-full bg-accent-soft text-accent">
            <Sparkles className="size-6 animate-pulse" />
          </span>
        </div>

        <div className="flex flex-col gap-2">
          <h1 className="text-xl font-black tracking-tight text-ink sm:text-2xl">{STAGE_TITLE[stage]}</h1>
          <p
            aria-live="polite"
            className={cn(
              'min-h-12 text-base leading-relaxed text-ink-soft transition-opacity duration-200',
              isFading ? 'opacity-0' : 'opacity-100'
            )}
          >
            {currentMessage}
          </p>
        </div>

        <ProgressBar
          aria-label={STAGE_TITLE[stage]}
          isIndeterminate
          size="xs"
          tone="accent"
          className="max-w-xs"
        />

        <McpAwaitingNotice taskLabel={STAGE_TITLE[stage]} />

        {onManualCheck && (
          <div className="flex flex-col items-center gap-2">
            {isPollingPaused && (
              <p className="text-xs font-semibold text-ink-soft">
                بررسی خودکار بعد از ۲ دقیقه متوقف شد. هر وقت آماده بود، دستی بررسی کن:
              </p>
            )}
            <Button
              type="button"
              variant={isPollingPaused ? 'primary' : 'outline'}
              size="sm"
              isDisabled={isChecking}
              onPress={onManualCheck}
            >
              <RefreshCw className={cn('size-3.5', isChecking && 'animate-spin')} />
              بررسی وضعیت
            </Button>
          </div>
        )}

        {!isPollingPaused && (
          <p className="text-xs text-ink-soft">
            به‌محض آماده شدن، مرحله‌ی بعد خودکار باز می‌شود. لازم نیست صفحه را رفرش کنی.
          </p>
        )}
      </Card>
    </div>
  );
};
