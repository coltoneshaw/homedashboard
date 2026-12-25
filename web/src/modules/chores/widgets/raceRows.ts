import type { ChoreAhead, ChoresBoard } from '@/lib/wire';

/**
One person in the race. Only people the server sent stars for are rows.
*/
export interface RaceRow {
  id: number;
  name: string;
  color: string;
  stars: number;
  place?: number | undefined;
  /**
  This week's stars less last week's, as the server counts it.
  */
  change?: number | undefined;
  /**
  The person just above and how many stars up they are, when the server says.
  */
  behind?: { name: string; stars: number } | undefined;
  left: number;
  leftStars: number;
}

function aheadOf(
  ahead: ChoreAhead | undefined,
  people: readonly { id: number; name: string }[],
): RaceRow['behind'] {
  const who = people.find((one) => one.id === ahead?.personId);
  return ahead && who ? { name: who.name, stars: ahead.stars } : undefined;
}

/**
The rows of the race, ordered by the server's place and by nothing else (with no place sent, `me` leads: a kid looking sees their own stars before the rows run out). The sort is stable, so people with the same place (or none) keep the order the server sent them, which is the family's. The web never compares stars, breaks a tie or works out a place. A person sent without stars is not drawn.
*/
export function raceRows(
  board: ChoresBoard,
  people: readonly { id: number; name: string; color: string }[],
  me?: number,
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
      change: each.starsChange,
      behind: aheadOf(each.behindNext, people),
      left: each.leftThisWeek,
      leftStars: each.leftStars,
    });
  }
  // A person with no place goes after those with one, in the order sent, and never by stars: that would give the places away.
  const ordered = rows.toSorted((a, b) => {
    if (a.place === undefined) return b.place === undefined ? 0 : 1;
    if (b.place === undefined) return -1;
    return a.place - b.place;
  });
  // With no places at all, the one looking leads: not a ranking, only their own stars kept in view.
  const mine = ordered.find((row) => row.id === me);
  if (!mine || ordered.some((row) => row.place !== undefined)) return ordered;
  return [mine, ...ordered.filter((row) => row !== mine)];
}
