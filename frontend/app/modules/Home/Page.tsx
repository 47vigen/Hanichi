import {createFileRoute} from '@tanstack/react-router';
import {Sparkles} from 'lucide-react';

import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {APP_TAGLINE} from '@constants/app';
import {useCurrentUser} from '@libs/Authentication';

export const Route = createFileRoute('/_protected/_page/')({
  component: HomePage
});

/** «امروز» — the daily view. M0 shows only the empty state. */
function HomePage() {
  const user = useCurrentUser();

  return (
    <section className="flex flex-col gap-8">
      <div>
        <p className="text-ink-soft">سلام {user.name} 👋</p>
        <h1 className="mt-1 text-4xl font-black tracking-tight">امروز</h1>
      </div>

      <Card className="flex flex-col items-start gap-5 p-8 md:p-10">
        <span className="grid size-12 place-items-center rounded-2xl bg-accent-soft text-accent">
          <Sparkles className="size-6" />
        </span>
        <div>
          <h2 className="text-2xl font-bold">{APP_TAGLINE}</h2>
          <p className="mt-2 max-w-prose text-ink-soft">
            یک لینک، یک موضوع یا یک PDF بده تا برات برنامه‌ی یادگیری بسازم.
          </p>
        </div>
        <Button size="lg" isDisabled>
          شروع یک یادگیری تازه (به‌زودی)
        </Button>
      </Card>
    </section>
  );
}
