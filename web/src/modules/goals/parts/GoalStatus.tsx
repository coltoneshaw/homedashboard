import type { GoalTrack } from '@/lib/wire';
import { Badge } from '@/shared/ds';

const badges = {
  on_track: { label: 'On track', badge: { variant: 'default' } },
  push: { label: 'Needs a push', badge: { color: 'sun' } },
  behind: { label: 'Behind', badge: { color: 'coral' } },
  over: { label: 'Over', badge: { color: 'coral' } },
} as const;

/**
How a goal is going, as a pill: on track, needs a push, behind, over its cap,
or done once its number is reached. Nothing when there is nothing to say.
*/
export function GoalStatus({ track }: { track: GoalTrack }) {
  if (track.hasReachedTarget) return <Badge>Done</Badge>;
  if (track.health === 'none') return null;
  const { label, badge } = badges[track.health];
  return <Badge {...badge}>{label}</Badge>;
}
