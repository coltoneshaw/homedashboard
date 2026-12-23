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
actions too once the lead would get less than `room`. The status never folds.
A row not laid out yet folds nothing.
*/
export function foldFor({
  row,
  gap,
  room,
  whole,
  status,
  actions,
  tools,
  more,
}: {
  row: number;
  gap: number;
  room: number;
  whole: number;
  status: number;
  actions: number;
  tools: number;
  more: number;
}): 'none' | 'tools' | 'all' {
  const lead = tools > 0 ? Math.max(room, whole) : room;
  if (row <= 0 || isFitting(row, gap, [lead, status, actions, tools])) return 'none';
  if (isFitting(row, gap, [room, status, actions, more])) return 'tools';
  return 'all';
}
