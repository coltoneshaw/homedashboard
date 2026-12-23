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
The rows of the race, ordered by the server's place and by nothing else. The sort is stable, so people with the same place (or none) keep the order the server sent them, which is the family's. The web never compares stars, breaks a tie or works out a place. A person sent without stars is not drawn.
*/
export function raceRows(
  board: ChoresBoard,
  people: readonly { id: number; name: string; color: string }[],
): RaceRow[] {
  const rows: RaceRow[] = [];
  for (const each of board.people) {
    const who = people.find((one) => one.id === each.personId);
    if (!who || each.starsThisWeek === undefined) continue;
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
  return rows.toSorted((a, b) => (a.place ?? Infinity) - (b.place ?? Infinity));
}
