import type { Day } from '@/lib/dates';
import type { MealGroceryItem } from '@/lib/wire';
import { dayWords } from './planDays';

/**
The second line of a grocery row: how much, the note, and the day it is for.
*/
export function groceryDetail(item: MealGroceryItem, today: Day): string {
  const amount = [item.quantity, item.unit].filter(Boolean).join(' ');
  const forDay = item.forDate ? `for ${dayWords(item.forDate, today).toLowerCase()}` : '';
  return [amount, item.note, forDay].filter(Boolean).join(', ');
}
