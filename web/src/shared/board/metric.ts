import type { GoalLinkOption, GoalProgress, GoalStatusName, TrendPoint } from '@/shared/ds';

/**
A number a module keeps that something else can follow instead of being
kept up by hand: a savings pot, a budget category. A goal that follows one
takes its progress, status and history from it.
*/
export interface Metric extends GoalLinkOption {
  read: () => {
    progress: GoalProgress;
    status: GoalStatusName;
    history?: readonly TrendPoint[];
  };
}
