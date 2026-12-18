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
    className="motion-overlay fixed inset-0 z-50 flex items-end justify-center bg-black/50 p-0 backdrop-blur-[2px] sm:items-center sm:p-4"
  >
    <Modal
      className={cn(
        'motion-dialog flex max-h-[88dvh] w-full flex-col overflow-hidden rounded-t-3xl rounded-b-none border-t border-line bg-surface text-ink shadow-2xl outline-none',
        'sm:max-h-[90dvh] sm:max-w-lg sm:rounded-card sm:border sm:shadow-xl',
        className,
        'max-sm:max-w-none!'
      )}
    >
      <AriaDialog className="flex min-h-0 flex-1 flex-col outline-none">
        {({close}) => (
          <>
            <div className="flex shrink-0 justify-center pt-2.5 pb-1 sm:hidden" aria-hidden="true">
              <span className="h-1 w-10 rounded-full bg-line" />
            </div>

            <div className="flex shrink-0 items-start justify-between gap-4 px-5 pt-2 pb-4 sm:px-6 sm:pt-6 sm:pb-4">
              <div className="min-w-0">
                <Heading slot="title" className="text-lg font-bold text-ink sm:text-xl">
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

            <div className="min-h-0 flex-1 overflow-y-auto px-5 pb-[max(1.25rem,env(safe-area-inset-bottom))] sm:px-6 sm:pb-6">
              {children}
            </div>
          </>
        )}
      </AriaDialog>
    </Modal>
  </ModalOverlay>
);
