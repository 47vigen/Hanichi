import {createFileRoute, Outlet, redirect} from '@tanstack/react-router';
import {BookOpenCheck, CalendarCheck, Map} from 'lucide-react';

import {Logo} from '@components/ui/Logo';
import {APP_TAGLINE} from '@constants/app';
import {fetchCurrentUser} from '@libs/Authentication';

export const Route = createFileRoute('/_auth')({
  beforeLoad: async ({context}) => {
    if (await fetchCurrentUser(context.queryClient)) throw redirect({to: '/'});
  },
  component: AuthLayout
});

const HIGHLIGHTS = [
  {icon: Map, text: 'از یک لینک، کتاب یا موضوع، نقشه‌ی یادگیری می‌سازد'},
  {icon: CalendarCheck, text: 'هر روز می‌گوید امروز چه بخوانی و چه تمرین کنی'},
  {icon: BookOpenCheck, text: 'با آزمون و فلش‌کارت مطمئن می‌شود واقعاً یاد گرفته‌ای'}
];

/** Sign-in / sign-up shell: a brand panel beside the form on desktop, the form alone on small screens. */
function AuthLayout() {
  return (
    <div className="grid min-h-dvh lg:grid-cols-2">
      <aside className="relative hidden flex-col justify-between overflow-hidden bg-ink p-12 text-paper lg:flex xl:p-16">
        <div className="pointer-events-none absolute -top-32 -left-32 size-96 rounded-full bg-accent/25 blur-3xl" />
        <Logo
          variant="mark"
          tone="inverted"
          aria-hidden="true"
          className="pointer-events-none absolute -bottom-24 -left-24 size-80 opacity-[0.06]"
        />
        <Logo variant="full" size="lg" tone="inverted" className="relative" />
        <div className="relative flex max-w-md flex-col gap-8">
          <h2 className="text-4xl leading-tight font-black xl:text-5xl">{APP_TAGLINE}</h2>
          <ul className="flex flex-col gap-4">
            {HIGHLIGHTS.map(({icon: Icon, text}) => (
              <li key={text} className="flex items-center gap-3 text-paper/80">
                <span className="grid size-10 shrink-0 place-items-center rounded-xl bg-paper/10">
                  <Icon className="size-5" />
                </span>
                {text}
              </li>
            ))}
          </ul>
        </div>
        <span className="relative text-sm text-paper/50">«هنی‌چیشی» به گویش اراکی یعنی «دیگه چی؟»</span>
      </aside>

      <main className="grid place-items-center px-4 py-10 sm:px-8">
        <div className="w-full max-w-md">
          <div className="mb-8 flex flex-col items-center text-center lg:items-start lg:text-start">
            <h1 className="lg:hidden">
              <Logo variant="full" size="xl" />
            </h1>
            <p className="mt-3 text-ink-soft lg:hidden">{APP_TAGLINE}</p>
          </div>
          <Outlet />
        </div>
      </main>
    </div>
  );
}
