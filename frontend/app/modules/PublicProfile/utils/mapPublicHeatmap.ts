import type {ProgressDay, PublicHeatDay} from '@API/Proxy/types';

/**
 * Adapts level-only public heatmap entries (`PublicHeatDay`) into the `ProgressDay` shape
 * consumed by the shared `<Heatmap>` widget without leaking study minutes or counts.
 */
export const mapPublicHeatmapToProgressDays = (days: PublicHeatDay[]): ProgressDay[] =>
  days.map((day) => ({
    date: day.date,
    level: Math.max(0, Math.min(4, Math.round(day.level))),
    activeSeconds: 0,
    tasksDone: 0,
    reviews: 0,
    quizItems: 0
  }));

export const countActivePublicHeatDays = (days: PublicHeatDay[]): number =>
  days.reduce((total, day) => (day.level > 0 ? total + 1 : total), 0);
