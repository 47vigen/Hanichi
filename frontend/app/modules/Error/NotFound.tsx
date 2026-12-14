import {Link} from '@tanstack/react-router';

import {Logo} from '@components/ui/Logo';

export const NotFound = () => (
  <main className="grid min-h-dvh place-items-center px-4 text-center">
    <div className="flex flex-col items-center">
      <Link
        to="/"
        className="mb-8 inline-flex rounded-xl p-1 transition outline-none hover:opacity-85 focus-visible:ring-4 focus-visible:ring-accent/30"
      >
        <Logo variant="full" size="md" />
      </Link>
      <p className="text-7xl font-black">۴۰۴</p>
      <p className="mt-3 text-ink-soft">این صفحه پیدا نشد.</p>
      <Link to="/" className="mt-6 inline-block font-bold underline underline-offset-4">
        برگرد به امروز
      </Link>
    </div>
  </main>
);
