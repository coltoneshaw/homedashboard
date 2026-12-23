import type { GoalTrack } from '@/lib/wire';
import { Badge } from '@/shared/ds';
import type { BadgeTone } from '@/shared/ds';

const tones: Record<GoalTrack['tone'], BadgeTone> = {
  quiet: 'plain',
  calm: 'plain',
  good: 'good',
  attention: 'attention',
  alert: 'urgent',
};

/**
The look of a chip from the tone the server sent. A tone this screen does not
know draws quiet.
*/
export function toneOfChip(tone: string): BadgeTone {
  return (tones as Record<string, BadgeTone | undefined>)[tone] ?? 'plain';
}

/**
How a goal is going, as a pill, in the server's words and tone: on track,
needs a push, behind, reached, not reached, put away. Nothing when the server
sends no words, as for a goal that was dropped.
*/
export function GoalStatus({ track }: { track: GoalTrack }) {
  if (track.healthLabel === '') return null;
  return <Badge tone={toneOfChip(track.tone)}>{track.healthLabel}</Badge>;
}
