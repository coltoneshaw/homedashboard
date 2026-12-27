import type { ReactNode } from 'react';
import type { GoalDetail, GoalTrack } from '@/lib/wire';
import { useFrame } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import { useGoalSeries } from '../api/useGoalSeries';
import type { GoalSpan } from '../api/useGoalSeries';
import { trackOf } from '../parts/trackOf';
import type { OneGoalSettings } from './oneGoalSettings';

interface OneGoalProperties extends WidgetProperties<OneGoalSettings> {
  /**
  How much of the goal's history it reads: this window, the year or all of it.
  */
  span?: GoalSpan;
  children: (view: { goal: GoalDetail; track: GoalTrack; isArranging: boolean }) => ReactNode;
}

/**
The goal behind a one-goal tile, with loading and failing handled. Draws nothing for a goal with no number to show.
*/
export function OneGoal({ settings, span = 'period', children }: OneGoalProperties) {
  const frame = useFrame();
  const query = useGoalSeries(settings.seriesId > 0 ? settings.seriesId : undefined, span);
  if (settings.seriesId <= 0) return null;
  return (
    <QueryState query={query}>
      {(goal) => {
        const track = trackOf(goal);
        return track ? children({ goal, track, isArranging: frame?.isArranging === true }) : null;
      }}
    </QueryState>
  );
}
