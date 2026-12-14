import {Link} from '@tanstack/react-router';
import {ArrowLeft, CalendarClock, Clock} from 'lucide-react';

import type {ProjectProgress} from '@API/Proxy/types';
import {PROJECT_STATUS_META} from '@Projects/utils/statusMeta';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Card} from '@components/ui/Card';
import {ProgressBar} from '@components/ui/ProgressBar';
import {formatJalaliDateFa} from '@utils/date';
import {formatMinutesFa, toFaNumber} from '@utils/number';

import {PROGRESS_COPY} from '../constants';

export type ProjectProgressListProps = {
  projects: ProjectProgress[];
};

const formatStepsSummaryFa = (completedSteps: number, totalSteps: number, remainingSteps: number) => {
  if (totalSteps <= 0) return PROGRESS_COPY.projectNoPlan;
  if (remainingSteps <= 0) {
    return `قدم ${toFaNumber(completedSteps)} از ${toFaNumber(totalSteps)} — ${PROGRESS_COPY.projectAllStepsDone}`;
  }
  return `قدم ${toFaNumber(completedSteps)} از ${toFaNumber(totalSteps)} — ${toFaNumber(remainingSteps)} قدم مانده`;
};

/** Full-width list of projects with step progress, progress bar, estimated Jalali finish date, and time spent. */
export const ProjectProgressList = ({projects}: ProjectProgressListProps) => {
  return (
    <Card className="flex flex-col gap-4 p-6">
      <div className="flex items-center justify-between gap-2">
        <h2 className="text-base font-black text-ink">{PROGRESS_COPY.projectsTitle}</h2>
        {projects.length > 0 && (
          <span className="text-xs font-semibold text-ink-soft">{toFaNumber(projects.length)} پروژه</span>
        )}
      </div>

      {projects.length === 0 ? (
        <p className="py-6 text-sm text-ink-soft">{PROGRESS_COPY.projectsEmpty}</p>
      ) : (
        <ul className="flex flex-col divide-y divide-line/60">
          {projects.map((project) => {
            const statusMeta = PROJECT_STATUS_META[project.status];
            const ratio =
              project.totalSteps > 0 ? Math.round((project.completedSteps / project.totalSteps) * 100) : 0;
            const activeMinutes = Math.round(project.activeSeconds / 60);
            const estimatedFinishFa = project.estimatedFinish
              ? formatJalaliDateFa(project.estimatedFinish)
              : null;

            return (
              <li key={project.projectId} className="py-4 first:pt-1 last:pb-0">
                <Link
                  to="/projects/$projectId"
                  params={{projectId: project.projectId}}
                  className="group flex flex-col gap-3 rounded-2xl p-2 -m-2 transition outline-none hover:bg-paper/70 focus-visible:ring-4 focus-visible:ring-accent/30"
                >
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <div className="flex min-w-0 items-center gap-2.5">
                      <span className="truncate text-sm font-black text-ink transition group-hover:text-accent sm:text-base">
                        <BidiText>{project.title}</BidiText>
                      </span>
                      <Badge variant={statusMeta.variant}>{statusMeta.label}</Badge>
                    </div>

                    <ArrowLeft className="size-4 shrink-0 text-ink-soft transition group-hover:-translate-x-0.5 group-hover:text-ink" />
                  </div>

                  <div className="flex flex-col gap-2">
                    <div className="flex flex-wrap items-center justify-between gap-2 text-xs font-semibold text-ink-soft">
                      <span>
                        {formatStepsSummaryFa(
                          project.completedSteps,
                          project.totalSteps,
                          project.remainingSteps
                        )}
                      </span>
                      {project.totalSteps > 0 && (
                        <span className="font-bold text-ink">{toFaNumber(ratio)}٪</span>
                      )}
                    </div>

                    {project.totalSteps > 0 && (
                      <ProgressBar
                        aria-label={project.title}
                        value={project.completedSteps}
                        maxValue={project.totalSteps}
                        size="sm"
                        tone="accent"
                      />
                    )}
                  </div>

                  <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-ink-soft">
                    <span className="inline-flex items-center gap-1.5">
                      <Clock className="size-3.5" aria-hidden="true" />
                      <span>
                        {PROGRESS_COPY.projectTimeSpentPrefix}{' '}
                        {project.activeSeconds > 0
                          ? activeMinutes < 1
                            ? 'کمتر از ۱ دقیقه'
                            : formatMinutesFa(activeMinutes)
                          : PROGRESS_COPY.projectNoTimeYet}
                      </span>
                    </span>

                    {estimatedFinishFa && (
                      <span className="inline-flex items-center gap-1.5">
                        <CalendarClock className="size-3.5" aria-hidden="true" />
                        <span>
                          {PROGRESS_COPY.projectEstimatedFinishPrefix} {estimatedFinishFa}
                        </span>
                      </span>
                    )}
                  </div>
                </Link>
              </li>
            );
          })}
        </ul>
      )}
    </Card>
  );
};
