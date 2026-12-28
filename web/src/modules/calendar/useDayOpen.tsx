import { useState } from 'react';
import type { Day } from '@/lib/dates';
import type { CalendarEvent } from '@/lib/wire';
import { OffBoard, useFamily, useNow } from '@/shared/board';
import { DayPopOut } from '@/shared/ds';
import { agendaOf } from './calendarViews';

/**
A day of a month opened in its pop-out: `onOpen` for the grid and `popOut`
to draw beside the tile. Picking an event or Add event closes it for the
event's own dialog.
*/
export function useDayOpen(
  events: readonly CalendarEvent[],
  onPick: (id: string) => void,
  add?: (day: Day) => void,
) {
  const now = useNow();
  const family = useFamily();
  const [day, setDay] = useState<Day>();
  const close = () => {
    setDay(undefined);
  };
  const lines =
    day === undefined
      ? []
      : (agendaOf(events, family.people, day, now.today, now.timezone)[0]?.lines ?? []);
  return {
    onOpen: setDay,
    popOut: (
      <OffBoard>
        <DayPopOut
          {...(day !== undefined && { day })}
          lines={lines}
          onClose={close}
          onPick={(id) => {
            close();
            onPick(id);
          }}
          {...(add && {
            onAdd: (on: Day) => {
              close();
              add(on);
            },
          })}
        />
      </OffBoard>
    ),
  };
}
