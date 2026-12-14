import {Check, Copy} from 'lucide-react';
import {useEffect, useRef, useState} from 'react';
import {cn} from 'tailwind-variants';

export type GroupCodeCopyProps = {
  code: string;
  className?: string;
};

export const GroupCodeCopy = ({code, className}: GroupCodeCopyProps) => {
  const [copied, setCopied] = useState(false);
  const timerRef = useRef<number | null>(null);

  useEffect(() => {
    return () => {
      if (timerRef.current !== null) window.clearTimeout(timerRef.current);
    };
  }, []);

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(code);
      setCopied(true);
      if (timerRef.current !== null) window.clearTimeout(timerRef.current);
      timerRef.current = window.setTimeout(() => setCopied(false), 1800);
    } catch {
      // Clipboard unavailable in insecure contexts.
    }
  };

  return (
    <button
      type="button"
      onClick={() => void handleCopy()}
      title="کپی کد گروه"
      aria-label={`کپی کد گروه ${code}`}
      className={cn(
        'inline-flex h-8 cursor-pointer items-center gap-2 rounded-full border border-line bg-paper px-3 text-xs font-bold text-ink transition outline-none hover:border-ink/40 focus-visible:ring-4 focus-visible:ring-accent/30',
        className
      )}
    >
      <span className="text-ink-soft">کد گروه:</span>
      <span dir="ltr" className="font-mono tracking-wider text-ink">
        {code}
      </span>
      {copied ? (
        <span className="inline-flex items-center gap-1 text-success">
          <Check className="size-3.5" aria-hidden="true" />
          کپی شد
        </span>
      ) : (
        <Copy className="size-3.5 text-ink-soft" aria-hidden="true" />
      )}
    </button>
  );
};
