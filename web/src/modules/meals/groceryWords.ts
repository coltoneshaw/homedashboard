import type { Day } from '@/lib/dates';
import type { ListItem } from '@/lib/wire';
import { dayWords } from './planDays';

/**
The second line of a grocery row: how much, the note, and the day it is for.
*/
export function groceryDetail(item: ListItem, today: Day): string {
  const amount = [item.amount, item.unit].filter(Boolean).join(' ');
  const forDay = item.day ? `for ${dayWords(item.day, today).toLowerCase()}` : '';
  return [amount, item.note, forDay].filter(Boolean).join(', ');
}
