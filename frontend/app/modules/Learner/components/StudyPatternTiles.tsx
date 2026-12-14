import {CalendarDays, Clock, Flame, Timer} from 'lucide-react';

import type {StudyPattern} from '@API/Proxy/types';

import {Card} from '@components/ui/Card';
import {formatMinutesFa, toFaNumber} from '@utils/number';

export type StudyPatternTilesProps = {
  pattern: StudyPattern;
};

/** 4-tile overview of the learner's recent study rhythm from the learner model. */
export const StudyPatternTiles = ({pattern}: StudyPatternTilesProps) => {
  const preferredHoursLabel =
    pattern.preferredHours.length > 0
      ? pattern.preferredHours.map((hour) => `ساعت ${toFaNumber(hour)}`).join('، ')
      : 'هنوز مشخص نیست';

  return (
    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <Card className="flex flex-col gap-3 p-5">
        <div className="flex items-center justify-between gap-2">
          <span className="text-xs font-semibold text-ink-soft">مطالعه‌ی ۷ روز اخیر</span>
          <span className="grid size-8 place-items-center rounded-xl bg-accent-soft text-accent">
            <Clock className="size-4" aria-hidden="true" />
          </span>
        </div>
        <p className="text-xl font-black text-ink">
          {pattern.activeMinutes7d > 0 ? formatMinutesFa(pattern.activeMinutes7d) : '۰ دقیقه'}
        </p>
      </Card>

      <Card className="flex flex-col gap-3 p-5">
        <div className="flex items-center justify-between gap-2">
          <span className="text-xs font-semibold text-ink-soft">روزهای فعال در هفته</span>
          <span className="grid size-8 place-items-center rounded-xl bg-success-soft text-success">
            <CalendarDays className="size-4" aria-hidden="true" />
          </span>
        </div>
        <p className="text-xl font-black text-ink">
          {toFaNumber(pattern.activeDays7d)}{' '}
          <span className="text-sm font-semibold text-ink-soft">از ۷ روز</span>
        </p>
      </Card>

      <Card className="flex flex-col gap-3 p-5">
        <div className="flex items-center justify-between gap-2">
          <span className="text-xs font-semibold text-ink-soft">میانگین هر نشست</span>
          <span className="grid size-8 place-items-center rounded-xl bg-paper text-ink-soft">
            <Timer className="size-4" aria-hidden="true" />
          </span>
        </div>
        <p className="text-xl font-black text-ink">
          {pattern.avgSessionMinutes > 0 ? formatMinutesFa(pattern.avgSessionMinutes) : '—'}
        </p>
      </Card>

      <Card className="flex flex-col gap-3 p-5">
        <div className="flex items-center justify-between gap-2">
          <span className="text-xs font-semibold text-ink-soft">ساعت‌های محبوب مطالعه</span>
          <span className="grid size-8 place-items-center rounded-xl bg-accent-soft text-accent">
            <Flame className="size-4" aria-hidden="true" />
          </span>
        </div>
        <p className="text-base font-black leading-snug text-ink">{preferredHoursLabel}</p>
      </Card>
    </div>
  );
};
