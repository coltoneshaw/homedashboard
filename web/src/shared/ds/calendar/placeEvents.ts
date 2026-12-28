/**
What a lane places: minutes after midnight.
*/
export interface LaneEvent {
  id: string;
  title: string;
  start: number;
  end: number;
  isBackdrop?: boolean;
  joined?: { place: string };
}

export interface Placed {
  event: LaneEvent;
  column: number;
  width: number;
  offset: number;
}

const isOverlapping = (a: LaneEvent, b: LaneEvent) => a.start < b.end && b.start < a.end;

/**
Overlapping events side by side, as Mantine's day view lays them: each takes
the first column free at its time and widens to the next column taken.
*/
export function placeOf(events: readonly LaneEvent[]): Placed[] {
  const columns: LaneEvent[][] = [];
  const placed = events
    .toSorted((a, b) => a.start - b.start || b.end - b.start - (a.end - a.start))
    .map((event) => {
      let column = 0;
      while (columns[column]?.some((other) => isOverlapping(other, event))) column += 1;
      (columns[column] ??= []).push(event);
      return { event, column, width: 100, offset: 0 };
    });
  for (const one of placed) {
    const direct = placed.filter((other) => other !== one && isOverlapping(other.event, one.event));
    let last = one.column;
    for (const other of direct) {
      last = Math.max(last, other.column);
      for (const next of placed) {
        if (next !== other && isOverlapping(next.event, other.event))
          last = Math.max(last, next.column);
      }
    }
    const total = last + 1;
    const taken = Math.min(
      total,
      ...direct.filter((other) => other.column > one.column).map((other) => other.column),
    );
    one.width = ((taken - one.column) / total) * 100;
    one.offset = (one.column * 100) / total;
  }
  return placed;
}
