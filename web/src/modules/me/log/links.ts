import type { PersonLogLink } from '@/lib/wire';
import { TODO_SHEET } from '../todo/ids';

/**
The sheet an entry's link opens, by id, and what it shows: goals open the goal, and a to-do opens the person's list. A module with no sheet for the thing is not here, so its entries are not links.
*/
export function sheetFor(
  link: PersonLogLink | undefined,
  personId: number,
): { id: string; subject: string } | undefined {
  if (link === undefined) return undefined;
  switch (link.module) {
    case 'goals': {
      return { id: 'goals.goal', subject: link.id };
    }
    case 'me': {
      return { id: TODO_SHEET, subject: String(personId) };
    }
    default: {
      return undefined;
    }
  }
}
