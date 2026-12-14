import {createFileRoute, Outlet, redirect} from '@tanstack/react-router';
import {BookOpenCheck, CalendarCheck, Map} from 'lucide-react';

import {APP_NAME, APP_TAGLINE} from '@constants/app';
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
        <span className="relative text-3xl font-black tracking-tight">{APP_NAME}</span>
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
          <div className="mb-8 text-center lg:text-start">
            <h1 className="text-4xl font-black tracking-tight lg:hidden">{APP_NAME}</h1>
            <p className="mt-2 text-ink-soft lg:hidden">{APP_TAGLINE}</p>
          </div>
          <Outlet />
        </div>
      </main>
    </div>
  );
}
