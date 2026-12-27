/**
Whether a day of a track's history gets a dot on its trend: the first day of each month, and the latest day.
*/
export function isMonthMark(days: readonly { on: string }[], index: number): boolean {
  return (
    index === days.length - 1 || days[index]?.on.slice(0, 7) !== days[index - 1]?.on.slice(0, 7)
  );
}
