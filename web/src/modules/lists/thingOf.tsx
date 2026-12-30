import { nearDay, weekdayShortDay } from '@/lib/dates';
import type { Day } from '@/lib/dates';
import type { ListItem, ListSummary } from '@/lib/wire';
import type { FamilyPerson } from '@/shared/board';
import { Text } from '@/shared/ds';
import type { ThingItem, ThingListWords } from '@/shared/ds';

/**
One list row as the shared list part draws it: how much and the note under the
name, the store as a tag, and whose and the day at the end.
*/
export function thingOf(item: ListItem, people: readonly FamilyPerson[], today: Day): ThingItem {
  const amount = [item.amount, item.unit].filter(Boolean).join(' ');
  const detail = [amount, item.note].filter(Boolean).join(', ');
  const person = people.find((one) => one.id === item.personId);
  const day = item.day ? (nearDay(item.day, today) ?? weekdayShortDay(item.day)) : '';
  // Whose and when are columns: each row keeps them at the same width, so they line up down the list.
  const aside =
    person || day ? (
      <>
        <Text size="sm" w="4.5em" truncate="end">
          {person?.name ?? ''}
        </Text>
        <Text size="sm" w="5.5em" ta="end" truncate="end">
          {day}
        </Text>
      </>
    ) : undefined;
  return {
    id: String(item.id),
    name: item.name,
    isDone: item.isDone,
    canRemove: item.canRemove,
    ...(detail && { detail }),
    ...(item.label && { tag: item.label }),
    ...(aside && { aside }),
  };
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
