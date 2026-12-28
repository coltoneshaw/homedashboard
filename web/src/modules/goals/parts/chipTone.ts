type BadgeTone = 'plain' | 'good' | 'attention' | 'urgent';

// Keyed by what the server may send, which can be more than this screen knows.
const tones: Record<string, BadgeTone | undefined> = {
  quiet: 'plain',
  calm: 'plain',
  good: 'good',
  attention: 'attention',
  alert: 'urgent',
};

/**
The look of a chip or a rollup from the tone the server sent, in the one place a goal's
tone becomes a badge's. A tone this screen does not know draws quiet.
*/
export function toneOfChip(tone: string): BadgeTone {
  return tones[tone] ?? 'plain';
}
