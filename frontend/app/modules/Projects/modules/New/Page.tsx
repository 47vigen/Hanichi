import {createFileRoute, Link} from '@tanstack/react-router';
import {ArrowRight} from 'lucide-react';

import {GoalIntake} from '@Projects/components/GoalIntake';

export const Route = createFileRoute('/_protected/_page/projects/new')({
  component: NewProjectPage
});

function NewProjectPage() {
  return (
    <section className="mx-auto flex max-w-4xl flex-col gap-6">
      <div>
        <Link
          to="/"
          className="inline-flex items-center gap-1.5 text-sm font-semibold text-ink-soft transition hover:text-ink"
        >
          <ArrowRight className="size-4" />
          بازگشت به امروز
        </Link>
      </div>

      <GoalIntake />
    </section>
  );
}
