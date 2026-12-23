import type { GoalTrack } from '@/lib/wire';

type BadgeTone = 'plain' | 'good' | 'attention' | 'urgent';

const tones: Record<GoalTrack['tone'], BadgeTone> = {
  quiet: 'plain',
  calm: 'plain',
  good: 'good',
  attention: 'attention',
  alert: 'urgent',
};

/**
The look of a chip from the tone the server sent, in the one place a goal's
tone becomes a badge's. A tone this screen does not know draws quiet.
*/
export function toneOfChip(tone: string): BadgeTone {
  return (tones as Record<string, BadgeTone | undefined>)[tone] ?? 'plain';
}
