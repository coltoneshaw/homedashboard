import type { ChoresBoard } from '@/lib/wire';

/**
One person in the race. Only people the server sent stars for are rows.
*/
export interface RaceRow {
  id: number;
  name: string;
  color: string;
  stars: number;
  place?: number | undefined;
  last?: number | undefined;
  left: number;
  leftStars: number;
}

/**
The rows of the race in the order of the server's places, then stars; people with the same stars stay in the family's order. A person sent without stars is not drawn.
*/
export function raceRows(
  board: ChoresBoard,
  people: readonly { id: number; name: string; color: string }[],
): RaceRow[] {
  const rows: RaceRow[] = [];
  for (const who of people) {
    const each = board.people.find((one) => one.personId === who.id);
    if (each?.starsThisWeek === undefined) continue;
    rows.push({
      id: who.id,
      name: who.name,
      color: who.color,
      stars: each.starsThisWeek,
      place: each.place,
      last: each.starsLastWeek,
      left: each.leftThisWeek,
      leftStars: each.leftStars,
    });
  }
  return rows.toSorted(
    (a, b) => (a.place ?? Infinity) - (b.place ?? Infinity) || b.stars - a.stars,
  );
}
