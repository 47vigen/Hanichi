import {createFileRoute} from '@tanstack/react-router';
import {AlertCircle, RefreshCw} from 'lucide-react';
import {useMemo, useState} from 'react';
import {cn} from 'tailwind-variants';

import {useGetProgress} from '@API/Proxy/endpoints/progress/progress';
import {useListProjects} from '@API/Proxy/endpoints/projects/projects';

import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {PageTitle} from '@components/ui/PageTitle';
import {Select, type SelectOption} from '@components/ui/Select';
import {PageHeader} from '@components/widget/AppBar';
import {Heatmap} from '@components/widget/Heatmap';
import {daysAgoIsoDate, getUserTimeZone} from '@utils/date';
import {toFaNumber} from '@utils/number';

import {BadgesSection} from './components/BadgesSection';
import {DailyMinutesChart} from './components/DailyMinutesChart';
import {ProjectProgressList} from './components/ProjectProgressList';
import {StatTiles} from './components/StatTiles';
import {HEATMAP_RANGE_OPTIONS, type HeatmapRangeKey, PROGRESS_COPY} from './constants';

export const Route = createFileRoute('/_protected/_page/progress')({
  component: ProgressPage
});

const ALL_PROJECTS_VALUE = 'all';

function ProgressPage() {
  const tz = useMemo(() => getUserTimeZone(), []);
  const [range, setRange] = useState<HeatmapRangeKey>('year');
  const [selectedProjectId, setSelectedProjectId] = useState<string>(ALL_PROJECTS_VALUE);

  const rangeParams = useMemo(() => {
    const opt = HEATMAP_RANGE_OPTIONS.find((item) => item.key === range) ?? HEATMAP_RANGE_OPTIONS[0];
    return {
      tz,
      from: daysAgoIsoDate(opt.days),
      to: daysAgoIsoDate(0),
      ...(selectedProjectId !== ALL_PROJECTS_VALUE ? {projectId: selectedProjectId} : {})
    };
  }, [tz, range, selectedProjectId]);

  const progressQuery = useGetProgress(rangeParams);
  const projectsListQuery = useListProjects();

  const progress = progressQuery.data?.status === 200 ? progressQuery.data.data : undefined;
  const allProjects = projectsListQuery.data?.status === 200 ? projectsListQuery.data.data : undefined;

  const projectOptions = useMemo<SelectOption[]>(() => {
    const items: SelectOption[] = [{id: ALL_PROJECTS_VALUE, label: PROGRESS_COPY.allProjects}];
    if (allProjects) {
      for (const p of allProjects) {
        items.push({id: p.id, label: p.title});
      }
    }
    return items;
  }, [allProjects]);

  const visibleProjects = useMemo(() => {
    if (!progress) return [];
    if (selectedProjectId === ALL_PROJECTS_VALUE) return progress.projects;
    return progress.projects.filter((p) => p.projectId === selectedProjectId);
  }, [progress, selectedProjectId]);

  return (
    <section className="flex flex-col gap-7 lg:gap-8">
      <PageHeader title={PROGRESS_COPY.pageTitle} />

      <PageTitle
        title={PROGRESS_COPY.pageTitle}
        subtitle={PROGRESS_COPY.pageSubtitle}
        actions={
          allProjects && allProjects.length > 0 ? (
            <Select
              label={PROGRESS_COPY.filterLabel}
              options={projectOptions}
              value={selectedProjectId}
              onChange={setSelectedProjectId}
              className="w-full sm:w-60"
            />
          ) : undefined
        }
      />

      {/* Loading skeleton */}
      {progressQuery.isPending && (
        <div className="flex flex-col gap-6">
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
            <Card className="h-28 animate-pulse bg-surface/70" />
            <Card className="h-28 animate-pulse bg-surface/70" />
            <Card className="h-28 animate-pulse bg-surface/70" />
            <Card className="h-28 animate-pulse bg-surface/70" />
          </div>
          <Card className="h-52 animate-pulse bg-surface/70" />
          <Card className="h-60 animate-pulse bg-surface/70" />
        </div>
      )}

      {/* Error state */}
      {!progressQuery.isPending && progressQuery.error && (
        <Card className="flex flex-col items-start gap-4 p-6">
          <div className="flex items-center gap-2 text-danger">
            <AlertCircle className="size-5 shrink-0" />
            <h2 className="font-bold">{PROGRESS_COPY.loadErrorTitle}</h2>
          </div>
          <p className="text-sm text-ink-soft">{progressQuery.error.message}</p>
          <Button type="button" variant="outline" size="sm" onPress={() => void progressQuery.refetch()}>
            <RefreshCw className="size-3.5" />
            {PROGRESS_COPY.retry}
          </Button>
        </Card>
      )}

      {/* Main Progress content */}
      {!progressQuery.isPending && !progressQuery.error && progress && (
        <div className="flex flex-col gap-6">
          <StatTiles
            totals={progress.totals}
            streak={progress.streak}
            dailyGoalMinutes={progress.dailyGoalMinutes}
          />

          {/* Full-width Heatmap card */}
          <Card className="flex flex-col gap-5 p-6">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div className="flex flex-col gap-0.5">
                <h2 className="text-base font-black text-ink">{PROGRESS_COPY.heatmapTitle}</h2>
                <p className="text-xs text-ink-soft">
                  {toFaNumber(progress.totals.activeDays)} {PROGRESS_COPY.heatmapActiveDaysSuffix}
                </p>
              </div>

              <div
                role="group"
                aria-label="بازه‌ی تقویم مطالعه"
                className="inline-flex rounded-full border border-line bg-paper p-0.5"
              >
                {HEATMAP_RANGE_OPTIONS.map((opt) => {
                  const selected = range === opt.key;
                  return (
                    <button
                      key={opt.key}
                      type="button"
                      aria-pressed={selected}
                      onClick={() => setRange(opt.key)}
                      className={cn(
                        'h-7 cursor-pointer rounded-full px-3 text-xs font-bold transition outline-none focus-visible:ring-2 focus-visible:ring-accent/40',
                        selected ? 'bg-surface text-ink shadow-xs' : 'text-ink-soft hover:text-ink'
                      )}
                    >
                      {opt.label}
                    </button>
                  );
                })}
              </div>
            </div>

            <Heatmap
              days={progress.days}
              from={progress.from}
              to={progress.to}
              dailyGoalMinutes={progress.dailyGoalMinutes}
              ariaLabel={PROGRESS_COPY.heatmapAriaLabel}
              fit
            />
          </Card>

          <DailyMinutesChart days={progress.days} dailyGoalMinutes={progress.dailyGoalMinutes} />

          <BadgesSection tz={tz} />

          <ProjectProgressList projects={visibleProjects} />
        </div>
      )}
    </section>
  );
}
