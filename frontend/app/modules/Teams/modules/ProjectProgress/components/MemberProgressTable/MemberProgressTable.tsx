import {ArrowDown, ArrowUp, ArrowUpDown} from 'lucide-react';
import {useMemo, useState} from 'react';
import {cn} from 'tailwind-variants';

import type {MemberProgress} from '@API/Proxy/types';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Card} from '@components/ui/Card';
import {ProgressBar} from '@components/ui/ProgressBar';
import {UserAvatar} from '@components/ui/UserAvatar';
import {formatJalaliDateFa, formatRelativeTimeFa} from '@utils/date';
import {formatMinutesFa, toFaNumber} from '@utils/number';

import {TEAM_ROLE_META} from '../../../../constants';
import {formatPercentFa} from '../../../../utils';

type SortKey = 'name' | 'progress' | 'active7d' | 'quizAvg' | 'cardRetention' | 'exercises' | 'lastActive';

type SortDir = 'asc' | 'desc';

export type MemberProgressTableProps = {
  members: MemberProgress[];
  currentUserId: string;
};

const getProgressRatio = (m: MemberProgress): number =>
  m.totalSteps > 0 ? m.completedSteps / m.totalSteps : 0;

export const MemberProgressTable = ({members, currentUserId}: MemberProgressTableProps) => {
  const [sortKey, setSortKey] = useState<SortKey>('progress');
  const [sortDir, setSortDir] = useState<SortDir>('desc');

  const handleSort = (key: SortKey) => {
    if (sortKey === key) {
      setSortDir((d) => (d === 'asc' ? 'desc' : 'asc'));
    } else {
      setSortKey(key);
      setSortDir(key === 'name' ? 'asc' : 'desc');
    }
  };

  const sortedMembers = useMemo(() => {
    const list = [...members];
    const dir = sortDir === 'asc' ? 1 : -1;

    list.sort((a, b) => {
      switch (sortKey) {
        case 'name':
          return dir * a.name.localeCompare(b.name, 'fa');
        case 'progress':
          return dir * (getProgressRatio(a) - getProgressRatio(b) || a.completedSteps - b.completedSteps);
        case 'active7d':
          return dir * (a.activeMinutes7d - b.activeMinutes7d || a.activeMinutesTotal - b.activeMinutesTotal);
        case 'quizAvg':
          return dir * ((a.quizAvgScore ?? -1) - (b.quizAvgScore ?? -1));
        case 'cardRetention':
          return dir * ((a.cardRetention ?? -1) - (b.cardRetention ?? -1));
        case 'exercises':
          return (
            dir *
            (a.exercisesPassed - b.exercisesPassed || (a.exerciseAvgScore ?? -1) - (b.exerciseAvgScore ?? -1))
          );
        case 'lastActive': {
          const tA = a.lastActiveAt ? Date.parse(a.lastActiveAt) : 0;
          const tB = b.lastActiveAt ? Date.parse(b.lastActiveAt) : 0;
          return dir * (tA - tB);
        }
      }
    });

    return list;
  }, [members, sortKey, sortDir]);

  const renderSortHeader = (key: SortKey, label: string, className?: string) => {
    const isActive = sortKey === key;
    const ariaSort = isActive ? (sortDir === 'asc' ? 'ascending' : 'descending') : 'none';

    return (
      <th
        scope="col"
        aria-sort={ariaSort}
        className={cn('px-4 py-3.5 text-start text-xs font-bold whitespace-nowrap text-ink-soft', className)}
      >
        <button
          type="button"
          onClick={() => handleSort(key)}
          className={cn(
            'inline-flex cursor-pointer items-center gap-1 rounded-md px-1 -mx-1 py-0.5 transition outline-none hover:text-ink focus-visible:ring-2 focus-visible:ring-accent/40',
            isActive && 'text-ink'
          )}
        >
          <span>{label}</span>
          {isActive ? (
            sortDir === 'asc' ? (
              <ArrowUp className="size-3.5 text-accent" aria-hidden="true" />
            ) : (
              <ArrowDown className="size-3.5 text-accent" aria-hidden="true" />
            )
          ) : (
            <ArrowUpDown className="size-3 text-ink-soft/60" aria-hidden="true" />
          )}
        </button>
      </th>
    );
  };

  return (
    <Card className="overflow-hidden">
      <div className="flex items-center justify-between border-b border-line px-6 py-4">
        <h2 className="text-base font-black text-ink">جدول پیشرفت اعضا</h2>
        <span className="text-xs font-semibold text-ink-soft">{toFaNumber(members.length)} عضو</span>
      </div>

      <div className="overflow-x-auto">
        <table className="w-full min-w-[46rem] border-collapse text-sm">
          <thead>
            <tr className="border-b border-line bg-paper/60">
              {renderSortHeader('name', 'عضو', 'ps-6')}
              {renderSortHeader('progress', 'قدم‌ها')}
              {renderSortHeader('active7d', 'زمان فعال (۷ روز / کل)')}
              {renderSortHeader('quizAvg', 'میانگین آزمون')}
              {renderSortHeader('cardRetention', 'ماندگاری کارت')}
              {renderSortHeader('exercises', 'تمرین‌ها')}
              {renderSortHeader('lastActive', 'آخرین فعالیت', 'pe-6')}
            </tr>
          </thead>

          <tbody className="divide-y divide-line">
            {sortedMembers.map((member) => {
              const isSelf = member.userId === currentUserId;
              const pct = Math.round(getProgressRatio(member) * 100);
              const roleMeta = member.role ? TEAM_ROLE_META[member.role] : null;

              return (
                <tr key={member.userId} className="transition hover:bg-paper/40">
                  <td className="py-3.5 ps-6 pe-4">
                    <div className="flex items-center gap-3">
                      <UserAvatar avatarKey={member.avatarKey} name={member.name} size="sm" />
                      <div className="min-w-0">
                        <div className="flex items-center gap-1.5">
                          <span className="truncate font-bold text-ink">
                            <BidiText>{member.name}</BidiText>
                          </span>
                          {isSelf && <Badge variant="neutral">شما</Badge>}
                          {roleMeta && member.role !== 'member' && (
                            <Badge variant={roleMeta.tone}>{roleMeta.label}</Badge>
                          )}
                        </div>
                      </div>
                    </div>
                  </td>

                  <td className="px-4 py-3.5">
                    <div className="flex min-w-36 flex-col gap-1.5">
                      <div className="flex items-baseline justify-between gap-2 text-xs">
                        <span className="font-bold text-ink">
                          {toFaNumber(member.completedSteps)} از {toFaNumber(member.totalSteps)}
                        </span>
                        <span className="text-ink-soft">{toFaNumber(pct)}٪</span>
                      </div>
                      <ProgressBar
                        aria-label={`پیشرفت ${member.name}: ${toFaNumber(pct)} درصد`}
                        value={pct}
                        size="sm"
                        tone="accent"
                      />
                    </div>
                  </td>

                  <td className="px-4 py-3.5 whitespace-nowrap">
                    <div className="flex flex-col">
                      <span className="font-semibold text-ink">
                        {formatMinutesFa(member.activeMinutes7d)}
                      </span>
                      <span className="text-xs text-ink-soft">
                        کل: {formatMinutesFa(member.activeMinutesTotal)}
                      </span>
                    </div>
                  </td>

                  <td className="px-4 py-3.5 whitespace-nowrap">
                    {member.quizAnswered > 0 ? (
                      <div className="flex flex-col">
                        <span className="font-semibold text-ink">{formatPercentFa(member.quizAvgScore)}</span>
                        <span className="text-xs text-ink-soft">{toFaNumber(member.quizAnswered)} پاسخ</span>
                      </div>
                    ) : (
                      <span className="text-ink-soft">—</span>
                    )}
                  </td>

                  <td className="px-4 py-3.5 whitespace-nowrap">
                    {member.cardsReviewed > 0 ? (
                      <div className="flex flex-col">
                        <span className="font-semibold text-ink">
                          {formatPercentFa(member.cardRetention)}
                        </span>
                        <span className="text-xs text-ink-soft">{toFaNumber(member.cardsReviewed)} مرور</span>
                      </div>
                    ) : (
                      <span className="text-ink-soft">—</span>
                    )}
                  </td>

                  <td className="px-4 py-3.5 whitespace-nowrap">
                    {member.exercisesPassed > 0 || member.exerciseAvgScore != null ? (
                      <div className="flex flex-col">
                        <span className="font-semibold text-ink">
                          {toFaNumber(member.exercisesPassed)} موفق
                        </span>
                        {member.exerciseAvgScore != null && (
                          <span className="text-xs text-ink-soft">
                            میانگین {formatPercentFa(member.exerciseAvgScore)}
                          </span>
                        )}
                      </div>
                    ) : (
                      <span className="text-ink-soft">—</span>
                    )}
                  </td>

                  <td className="py-3.5 ps-4 pe-6 whitespace-nowrap">
                    {member.lastActiveAt ? (
                      <span
                        title={formatJalaliDateFa(member.lastActiveAt)}
                        className="text-xs font-semibold text-ink"
                      >
                        {formatRelativeTimeFa(member.lastActiveAt)}
                      </span>
                    ) : (
                      <span className="text-xs text-ink-soft">هنوز فعال نیست</span>
                    )}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </Card>
  );
};
