import type { GoalTrack } from '@/lib/wire';
import { Badge } from '@/shared/ds';
import { toneOfChip } from './chipTone';

/**
How a goal is going, as a pill, in the server's words and tone: on track,
needs a push, behind, reached, not reached, put away. Nothing when the server
sends no words, as for a goal that was dropped.
*/
export function GoalStatus({ track, size }: { track: GoalTrack; size?: 'sm' }) {
  return track.healthLabel === '' ? null : (
    <Badge tone={toneOfChip(track.tone)} {...(size && { size })}>
      {track.healthLabel}
    </Badge>
  );
}
