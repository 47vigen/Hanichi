import {Sparkles} from 'lucide-react';
import {useEffect, useState} from 'react';
import {cn} from 'tailwind-variants';

import {McpAwaitingNotice} from '@Settings/modules/Mcp/components/McpAwaitingNotice';

import {Card} from '@components/ui/Card';
import {ProgressBar} from '@components/ui/ProgressBar';

const ROTATE_INTERVAL_MS = 4000;
const FADE_DURATION_MS = 220;

export type WaitingPanelProps = {
  title: string;
  messages: string[];
  fallbackMessage: string;
  hint?: string;
  className?: string;
};

/** Calm waiting panel with rotating Persian status lines while AI generates a plan or lesson. */
export const WaitingPanel = ({title, messages, fallbackMessage, hint, className}: WaitingPanelProps) => {
  const [index, setIndex] = useState(0);
  const [isFading, setIsFading] = useState(false);

  const nonEmptyMessages = messages.filter((msg) => msg.trim().length > 0);
  const count = nonEmptyMessages.length;

  useEffect(() => {
    if (count <= 1) return;

    let fadeTimer: number | null = null;
    const interval = window.setInterval(() => {
      setIsFading(true);
      fadeTimer = window.setTimeout(() => {
        setIndex((prev) => (prev + 1) % count);
        setIsFading(false);
      }, FADE_DURATION_MS);
    }, ROTATE_INTERVAL_MS);

    return () => {
      window.clearInterval(interval);
      if (fadeTimer !== null) window.clearTimeout(fadeTimer);
    };
  }, [count]);

  const currentMessage = nonEmptyMessages[index % Math.max(1, count)] ?? fallbackMessage;

  return (
    <Card className={cn('flex flex-col items-center gap-6 px-6 py-10 text-center sm:px-10', className)}>
      <div className="relative grid size-16 place-items-center">
        <span
          aria-hidden="true"
          className="absolute inset-0 animate-ping rounded-full bg-accent/15 [animation-duration:2.6s]"
        />
        <span className="relative grid size-14 place-items-center rounded-full bg-accent-soft text-accent">
          <Sparkles className="size-6 animate-pulse" />
        </span>
      </div>

      <div className="flex max-w-md flex-col gap-2">
        <h2 className="text-xl font-black tracking-tight text-ink sm:text-2xl">{title}</h2>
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

      <ProgressBar aria-label={title} isIndeterminate size="xs" tone="accent" className="max-w-xs" />

      <McpAwaitingNotice taskLabel={title} />

      {hint && <p className="text-xs text-ink-soft">{hint}</p>}
    </Card>
  );
};
