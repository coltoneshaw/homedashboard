/**
A length from computed style, in pixels, as a number; anything else is 0.
*/
export function px(value: string): number {
  return Number(value.replace(/px$/, '')) || 0;
}

/**
Whether these widths fit in a row this wide, with a gap between each two.
Nothing (0) takes no gap.
*/
function isFitting(row: number, gap: number, widths: readonly number[]): boolean {
  const shown = widths.filter((width) => width > 0);
  return shown.reduce((total, width) => total + width, 0) + gap * (shown.length - 1) <= row;
}

/**
What a header row folds under More, from the widths of its parts: nothing
while the lead fits whole; the controls once it would be cut; the page's
actions (with the screen's keys) too once the lead would get less than
`room`; what the screen can spare (the sound pill) last, only when even alone
it would leave the lead less than `room` (a phone with someone signed in).
What the screen tells (`says`, the bell) never folds and is counted at every
step. A row not laid out yet folds nothing.
*/
export function foldFor({
  row,
  gap,
  room,
  whole,
  says = 0,
  spare,
  actions,
  tools,
  more,
}: {
  row: number;
  gap: number;
  room: number;
  whole: number;
  says?: number;
  spare: number;
  actions: number;
  tools: number;
  more: number;
}): 'none' | 'tools' | 'all' | 'status' {
  const lead = tools > 0 ? Math.max(room, whole) : room;
  if (row <= 0 || isFitting(row, gap, [lead, says, spare, actions, tools])) return 'none';
  if (isFitting(row, gap, [room, says, spare, actions, more])) return 'tools';
  if (spare === 0 || isFitting(row, gap, [room, says, spare, more])) return 'all';
  return 'status';
}
