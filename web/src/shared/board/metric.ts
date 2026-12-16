import type { GoalLinkOption, GoalProgress, GoalStatusName, TrendPoint } from '@/shared/ds';

/**
A number a module keeps that something else can follow instead of being
kept up by hand: a savings pot, a budget category. A tile or a goal that
follows one takes its progress, status and history from it.
*/
export interface Metric extends GoalLinkOption {
  progress: GoalProgress;
  status: GoalStatusName;
  history?: readonly TrendPoint[];
}

/**
Where a module's numbers come from: its server, asked as whoever is at the
screen. The server leaves out what that reader may not see
(`docs/visibility.md`), so every number that arrives can be offered and
shown, on any board. The key starts with the module's id, so a change the
module tells of reads them again.
*/
export interface MetricSource {
  queryKey: readonly unknown[];
  read: () => Promise<readonly Metric[]>;
}
