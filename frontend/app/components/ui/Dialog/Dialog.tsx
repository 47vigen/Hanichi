import {X} from 'lucide-react';
import type {ReactNode} from 'react';
import {
  Button as AriaButton,
  Dialog as AriaDialog,
  Heading,
  Modal,
  ModalOverlay
} from 'react-aria-components';
import {cn} from 'tailwind-variants';

export type DialogProps = {
  isOpen: boolean;
  onOpenChange: (isOpen: boolean) => void;
  title: string;
  description?: ReactNode;
  children: ReactNode;
  className?: string;
};

export const Dialog = ({isOpen, onOpenChange, title, description, children, className}: DialogProps) => (
  <ModalOverlay
    isOpen={isOpen}
    onOpenChange={onOpenChange}
    isDismissable
    className="motion-overlay fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4 backdrop-blur-[2px]"
  >
    <Modal
      className={cn(
        'motion-modal w-full max-w-lg rounded-card border border-line bg-surface p-6 shadow-xl outline-none',
        className
      )}
    >
      <AriaDialog className="outline-none">
        {({close}) => (
          <div className="flex flex-col gap-5">
            <div className="flex items-start justify-between gap-4">
              <div>
                <Heading slot="title" className="text-xl font-bold text-ink">
                  {title}
                </Heading>
                {description && <p className="mt-1 text-sm text-ink-soft">{description}</p>}
              </div>
              <AriaButton
                type="button"
                onPress={close}
                aria-label="بستن"
                className="grid size-9 shrink-0 cursor-pointer place-items-center rounded-full text-ink-soft transition-colors outline-none hover:bg-ink/5 pressed:scale-95 hover:text-ink focus-visible:ring-4 focus-visible:ring-accent/30"
              >
                <X className="size-4" />
              </AriaButton>
            </div>
            {children}
          </div>
        )}
      </AriaDialog>
    </Modal>
  </ModalOverlay>
);
