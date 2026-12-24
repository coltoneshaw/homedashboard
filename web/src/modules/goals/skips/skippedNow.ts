import type { GoalDetail } from '@/lib/wire';

/**
Who a goal's skips already cover in the window that holds today: everyone on it when a skip names no one,
else the people named. A goal with one number for all is covered by any skip. Paused gaps are not a skip
and cover no one here. The server refuses a second skip of the same window, so these are not offered again.
*/
export function skippedNow(
  goal: GoalDetail,
  today: string,
): { isAll: boolean; personIds: number[] } {
  const running = goal.skips.filter(
    (skip) => skip.kind === 'skip' && skip.fromOn <= today && today <= skip.toOn,
  );
  const isAll =
    running.some((skip) => skip.personId === undefined) ||
    (goal.tracking === 'each' &&
      goal.ownerIds.length > 0 &&
      goal.ownerIds.every((id) => running.some((skip) => skip.personId === id)));
  return {
    isAll,
    personIds: running.map((skip) => skip.personId).filter((id) => id !== undefined),
  };
}
