import {Check, Copy} from 'lucide-react';
import {useEffect, useRef, useState} from 'react';

import {Button, type ButtonProps} from '@components/ui/Button';

export type CopyButtonProps = {
  value: string;
  label?: string;
  copiedLabel?: string;
  variant?: ButtonProps['variant'];
  size?: ButtonProps['size'];
  className?: string;
};

export const CopyButton = ({
  value,
  label = 'کپی',
  copiedLabel = 'کپی شد',
  variant = 'outline',
  size = 'sm',
  className
}: CopyButtonProps) => {
  const [copied, setCopied] = useState(false);
  const timerRef = useRef<number | null>(null);

  useEffect(() => {
    return () => {
      if (timerRef.current !== null) window.clearTimeout(timerRef.current);
    };
  }, []);

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(value);
      setCopied(true);
      if (timerRef.current !== null) window.clearTimeout(timerRef.current);
      timerRef.current = window.setTimeout(() => setCopied(false), 2000);
    } catch {
      // Clipboard API may be unavailable in restricted contexts; fail silently.
    }
  };

  return (
    <Button
      type="button"
      variant={variant}
      size={size}
      onPress={() => void handleCopy()}
      className={className}
    >
      {copied ? <Check className="size-3.5 text-success" /> : <Copy className="size-3.5" />}
      <span>{copied ? copiedLabel : label}</span>
    </Button>
  );
};
