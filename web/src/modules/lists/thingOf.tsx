import { nearDay, weekdayShortDay } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import { formatDollars } from '@/lib/money';
import type { ListItem, ListSummary } from '@/lib/wire';
import type { FamilyPerson } from '@/shared/board';
import type { ThingItem, ThingListWords } from '@/shared/ds';

/**
One list row as the shared list part draws it: how much and the note under the
name, the store as a tag, and whose, the day and the price at the end.
*/
export function thingOf(item: ListItem, people: readonly FamilyPerson[], today: Day): ThingItem {
  const amount = [item.amount, item.unit].filter(Boolean).join(' ');
  const detail = [amount, item.note].filter(Boolean).join(', ');
  const person = people.find((one) => one.id === item.personId);
  const day = item.day ? (nearDay(item.day, today) ?? weekdayShortDay(item.day)) : '';
  return {
    id: String(item.id),
    name: item.name,
    isDone: item.isDone,
    canRemove: item.canRemove,
    ...(detail && { detail }),
    ...(item.label && { tag: item.label }),
    ...(person && { whose: person.name }),
    ...(day && { when: day }),
    ...(item.priceCents !== undefined && { price: dollarsOf(item.priceCents) }),
  };
}

/**
An amount in cents as the list shows it, cents and all: "$24.50".
*/
export function dollarsOf(cents: number): string {
  return formatDollars(cents / 100, { cents: true });
}

/**
The line under a priced list: every row's price, ticked or not.
*/
export function totalOf(list: ListSummary): string | undefined {
  return list.totals && dollarsOf(list.totals.openCents + list.totals.doneCents);
}

/**
What a list's tile says about itself: its name, and how many are left, "to get"
on a list with amounts and "to go" on any other.
*/
export function wordsOf(list: ListSummary): ThingListWords {
  const verb = list.fields.includes('amount') ? 'to get' : 'to go';
  return {
    label: list.name,
    noun: list.name.toLowerCase(),
    left: (count) => `${count} ${verb}`,
    none: 'All done',
    countLabel: `${list.name.toLowerCase()} ${verb}`,
  };
}
