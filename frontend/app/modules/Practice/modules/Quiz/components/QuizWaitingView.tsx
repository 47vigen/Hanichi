import {RefreshCw, Sparkles} from 'lucide-react';
import {useEffect, useState} from 'react';
import {cn} from 'tailwind-variants';

import {QUIZ_COPY} from '@Practice/constants';
import {McpAwaitingNotice} from '@Settings/modules/Mcp/components/McpAwaitingNotice';

import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {ProgressBar} from '@components/ui/ProgressBar';

const ROTATE_INTERVAL_MS = 3800;
const FADE_DURATION_MS = 220;

export type QuizWaitingViewProps = {
  isPollingPaused?: boolean;
  isChecking?: boolean;
  onManualCheck?: () => void;
};

/** Calm waiting screen while today's quiz is being generated in the background. */
export const QuizWaitingView = ({
  isPollingPaused = false,
  isChecking = false,
  onManualCheck
}: QuizWaitingViewProps) => {
  const messages = QUIZ_COPY.waitingMessages;
  const [state, setState] = useState({index: 0, isFading: false});

  useEffect(() => {
    if (messages.length <= 1) return;

    let fadeTimer: number | null = null;
    const interval = window.setInterval(() => {
      setState((prev) => ({...prev, isFading: true}));
      fadeTimer = window.setTimeout(() => {
        setState((prev) => ({
          index: (prev.index + 1) % messages.length,
          isFading: false
        }));
      }, FADE_DURATION_MS);
    }, ROTATE_INTERVAL_MS);

    return () => {
      window.clearInterval(interval);
      if (fadeTimer !== null) window.clearTimeout(fadeTimer);
    };
  }, [messages.length]);

  return (
    <Card className="mx-auto flex w-full max-w-xl flex-col items-center gap-6 px-6 py-10 text-center sm:px-10">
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
        <h1 className="text-xl font-black tracking-tight text-ink sm:text-2xl">{QUIZ_COPY.waitingTitle}</h1>
        <p
          aria-live="polite"
          className={cn(
            'min-h-12 text-base leading-relaxed text-ink-soft transition-opacity duration-200',
            state.isFading ? 'opacity-0' : 'opacity-100'
          )}
        >
          {messages[state.index]}
        </p>
      </div>

      <ProgressBar
        aria-label={QUIZ_COPY.waitingTitle}
        isIndeterminate
        size="xs"
        tone="accent"
        className="max-w-xs"
      />

      <McpAwaitingNotice taskLabel="ساخت آزمون روزانه" />

      {onManualCheck && (
        <div className="flex flex-col items-center gap-2">
          {isPollingPaused && (
            <p className="text-xs font-semibold text-ink-soft">
              بررسی خودکار بعد از ۲ دقیقه متوقف شد. برای بررسی دوباره کلیک کن:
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

      {!isPollingPaused && <p className="text-xs text-ink-soft">{QUIZ_COPY.waitingHint}</p>}
    </Card>
  );
};
