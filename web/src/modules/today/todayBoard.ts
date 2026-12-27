import type { Placement } from '@/shared/board';

/**
What Today shows until a parent arranges it: the day at the top left beside
tomorrow's plan and dinner, a tall tile for each of the family, so their lists
show whole, and the week's dinners and jobs under the day. A family of more
than four gets short tiles, two rows of them. The week is on Calendar. The tiles belong to other modules and
are named here only by id.
*/
// Hour masks, bit 0 being 00:00 to 01:00: 6 to 9 and 19 to 22.
const MORNING = 0b111 << 6;
const EVENING = 0b111 << 19;
const weekdays = [MORNING, MORNING, MORNING, MORNING, MORNING, 0, 0];
const everyEvening = Array.from({ length: 7 }, () => EVENING);

export function startingBoard(personIds: readonly number[]): readonly Placement[] {
  const personSize = personIds.length > 4 ? '1x1' : '1x2';
  return [
    { id: 'calendar.day', widget: 'calendar.day', size: '2x2' },
    // Leave times show on school mornings; Tomorrow's plan takes its place, for the evening.
    {
      id: 'today.leave',
      widget: 'today.leave',
      size: '2x1',
      schedule: {
        hours: weekdays,
        whileOff: 'replace',
        replaceWith: 'today.plan',
      },
    },
    {
      id: 'today.plan',
      widget: 'today.plan',
      size: '2x1',
      schedule: { hours: everyEvening, whileOff: 'closeUp' },
    },
    { id: 'meals.tonight', widget: 'meals.tonight', size: '2x1' },
    ...personIds.map((id): Placement => ({
      id: `me.person:${id}`,
      widget: 'me.person',
      size: personSize,
      settings: { personId: id },
    })),
    { id: 'meals.week', widget: 'meals.week', size: '1x1' },
    { id: 'chores.grabs', widget: 'chores.grabs', size: '1x1' },
  ];
}

/**
The Today page's board: its key, and what the platform fetches before it is
opened, without the person cards, which wait for the family.
*/
export const todayBoard = { key: 'today', defaults: startingBoard([]) };
