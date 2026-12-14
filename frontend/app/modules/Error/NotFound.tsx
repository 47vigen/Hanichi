import {Link} from '@tanstack/react-router';

export const NotFound = () => (
  <main className="grid min-h-dvh place-items-center px-4 text-center">
    <div>
      <p className="text-7xl font-black">۴۰۴</p>
      <p className="mt-3 text-ink-soft">این صفحه پیدا نشد.</p>
      <Link to="/" className="mt-6 inline-block font-bold underline underline-offset-4">
        برگرد به امروز
      </Link>
    </div>
  </main>
);
