import { Badge } from '../base/Badge';

const statuses = {
  'on-track': { label: 'On track', badge: { variant: 'default' } },
  push: { label: 'Needs a push', badge: { color: 'sun' } },
  behind: { label: 'Behind', badge: { color: 'coral' } },
  done: { label: 'Done', badge: {} },
} as const;

/**
How a goal is going: on track, needs a push, behind or done.
*/
export type GoalStatusName = keyof typeof statuses;

/**
The written status of a goal, as a pill.
*/
export function GoalStatus({ status }: { status: GoalStatusName }) {
  const { label, badge } = statuses[status];
  return <Badge {...badge}>{label}</Badge>;
}
