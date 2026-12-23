import type { GoalCan } from '@/lib/wire';

/**
Whether a goal's Edit and End (or Open again) are drawn: where the server
says this reader manages it, and where the parent buttons show (a bare wall,
`useShouldShowParentButtons`), since there a parent's PIN can step in. A signed-in kid sees neither.

It decides only what is drawn. `can.canManage` stays the truth about the
reader as signed in, and the change route's parent_needed answer is the judge.
Delete is not drawn by this: it stays on `can.canManage` alone. Not offering it at
a bare wall is a choice about what a shared screen shows, not a gate: the server
would take a parent's PIN for a delete too.
*/
export function shouldShowGoalEdits(can: GoalCan, shouldShowParentButtons: boolean): boolean {
  return can.canManage || shouldShowParentButtons;
}
