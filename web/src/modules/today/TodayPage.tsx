import { BoardPage, useNow, usePeopleIds } from '@/shared/board';
import type { Placement } from '@/shared/board';
import { WallHeader } from '@/shared/ds';
import { weekdayShortDay } from '@/lib/dates';

/**
What Today shows until a parent arranges it: the day down the left, then a
row for dinner and jobs, a row of people and the week across the bottom.
The tiles belong to other modules and are named here only by id.
*/
// Hour masks, bit 0 being 00:00 to 01:00: 6 to 9 and 19 to 22.
const MORNING = 0b111 << 6;
const EVENING = 0b111 << 19;
const weekdays = [MORNING, MORNING, MORNING, MORNING, MORNING, 0, 0];
const everyEvening = Array.from({ length: 7 }, () => EVENING);

function startingBoard(personIds: readonly number[]): readonly Placement[] {
  return [
    { id: 'calendar.day', widget: 'calendar.day', size: '2x3' },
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
    { id: 'meals.week', widget: 'meals.week', size: '1x1' },
    { id: 'chores.grabs', widget: 'chores.grabs', size: '1x1' },
    ...personIds.map((id): Placement => ({
      id: `me.person:${id}`,
      widget: 'me.person',
      size: '1x1',
      settings: { personId: id },
    })),
    { id: 'calendar.week', widget: 'calendar.week', size: '4x1' },
  ];
}

/**
The Today screen: a board that fills the wall without scrolling. Everything
on it is a widget from another module, so what Today shows is a matter of
arranging, not of code.
*/
export function TodayPage() {
  const now = useNow();
  // Until the people arrive the board has no person cards, never sample ones.
  const personIds = usePeopleIds();
  const defaults = startingBoard(personIds ?? []);
  return (
    <BoardPage
      board="today"
      defaults={defaults}
      header={(arrange, isArranging) => (
        <WallHeader
          time={now.time}
          period={now.period}
          date={now.date}
          shortDate={weekdayShortDay(now.today)}
          pills={[]}
          {...(isArranging ? { actions: arrange } : { aside: arrange })}
        />
      )}
    />
  );
}
