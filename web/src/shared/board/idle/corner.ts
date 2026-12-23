/**
Where the clock sits at an hour: it moves on every hour so that no pixel
stays lit all day. Never bottom-right, where the hint is.
*/
const corners = ['bottom-left', 'top-left', 'top-right'] as const;

/**
The corner for a moment, given as minutes since midnight.
*/
export function cornerAt(minutes: number) {
  return corners[Math.floor(minutes / 60) % corners.length] ?? 'bottom-left';
}
