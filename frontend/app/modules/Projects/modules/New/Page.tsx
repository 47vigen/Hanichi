import {createFileRoute} from '@tanstack/react-router';

import {GoalIntake} from '@Projects/components/GoalIntake';

import {PageTitle} from '@components/ui/PageTitle';
import {PageHeader} from '@components/widget/AppBar';

export const Route = createFileRoute('/_protected/_page/projects/new')({
  component: NewProjectPage
});

function NewProjectPage() {
  return (
    <section className="flex flex-col gap-7 lg:gap-8">
      <PageHeader back={{to: '/', label: 'بازگشت به امروز'}} title="یادگیری تازه" />

      <PageTitle
        title="یادگیری تازه"
        subtitle="یک موضوع، لینک مستندات یا فایل PDF بده تا برنامه‌ی یادگیری‌ات ساخته شود."
      />

      <GoalIntake className="max-w-4xl" />
    </section>
  );
}
