import {Link} from '@tanstack/react-router';
import {BookHeart, FolderKanban} from 'lucide-react';

import {useListReflections} from '@API/Proxy/endpoints/learner/learner';

import {BidiText} from '@components/ui/BidiText';
import {Card} from '@components/ui/Card';
import {formatJalaliDateFa} from '@utils/date';
import {toFaNumber} from '@utils/number';

/** Recent «امروز چی یاد گرفتم؟» reflections list shown on the Memory page. */
export const ReflectionsListSection = () => {
  const reflectionsQuery = useListReflections();
  const items = reflectionsQuery.data?.status === 200 ? reflectionsQuery.data.data.items : [];

  return (
    <section aria-label="بازتاب‌های اخیر" className="flex flex-col gap-4">
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <BookHeart className="size-4 text-accent" aria-hidden="true" />
          <h2 className="text-base font-black text-ink">امروز چی یاد گرفتم؟</h2>
          {items.length > 0 && (
            <span className="text-xs font-semibold text-ink-soft">({toFaNumber(items.length)})</span>
          )}
        </div>
      </div>

      {reflectionsQuery.isPending && <Card className="h-32 animate-pulse bg-surface/70" />}

      {!reflectionsQuery.isPending && items.length === 0 && (
        <Card className="flex flex-col gap-1.5 p-5 text-sm text-ink-soft">
          <p className="font-semibold text-ink">هنوز بازتابی ثبت نکرده‌ای</p>
          <p className="leading-relaxed">
            در صفحه‌ی امروز یا بعد از تمام کردن هر کار، در یک جمله بنویس چه چیزی یاد گرفتی تا هنی بهتر بشناسدت.
          </p>
        </Card>
      )}

      {!reflectionsQuery.isPending && items.length > 0 && (
        <Card className="divide-y divide-line/60 p-0">
          {items.slice(0, 15).map((reflection) => (
            <div key={reflection.id} className="flex flex-col gap-2 p-4 sm:p-5">
              <p className="text-sm leading-relaxed text-ink">
                <BidiText>{reflection.text}</BidiText>
              </p>
              <div className="flex flex-wrap items-center gap-2 text-xs text-ink-soft">
                <span>{formatJalaliDateFa(reflection.date)}</span>
                {reflection.projectTitle &&
                  (reflection.projectId ? (
                    <Link
                      to="/projects/$projectId"
                      params={{projectId: reflection.projectId}}
                      className="inline-flex items-center gap-1 rounded-full border border-line bg-paper px-2.5 py-0.5 text-[11px] font-semibold text-ink-soft transition hover:border-ink/30 hover:text-ink"
                    >
                      <FolderKanban className="size-3" aria-hidden="true" />
                      <BidiText>{reflection.projectTitle}</BidiText>
                    </Link>
                  ) : (
                    <span className="inline-flex items-center gap-1 rounded-full border border-line bg-paper px-2.5 py-0.5 text-[11px] font-semibold text-ink-soft">
                      <FolderKanban className="size-3" aria-hidden="true" />
                      <BidiText>{reflection.projectTitle}</BidiText>
                    </span>
                  ))}
              </div>
            </div>
          ))}
        </Card>
      )}
    </section>
  );
};
