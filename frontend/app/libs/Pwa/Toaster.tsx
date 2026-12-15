import {Toaster as SonnerToaster} from 'sonner';

/** One toaster for the app; sits above the mobile tab bar. Styled with theme tokens so every reader theme works. */
export const Toaster = () => (
  <SonnerToaster
    dir="rtl"
    position="bottom-left"
    gap={10}
    offset={{bottom: '1.5rem', left: '1.5rem'}}
    mobileOffset={{bottom: 'calc(5.5rem + env(safe-area-inset-bottom))'}}
    toastOptions={{
      classNames: {
        toast:
          'rounded-card! border! border-line! bg-surface! text-ink! shadow-lg! font-sans! gap-3! text-sm! font-bold!',
        description: 'text-ink-soft! font-normal!',
        success: '[&_[data-icon]]:text-success!',
        error: '[&_[data-icon]]:text-danger!'
      }
    }}
  />
);
