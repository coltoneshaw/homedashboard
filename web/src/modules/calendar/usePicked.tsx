import { useState } from 'react';
import { useNavigate } from 'react-router';
import type { CalendarEvent } from '@/lib/wire';
import { OffBoard } from '@/shared/board';
import { entryOf } from './calendarViews';
import { EventDetails } from './EventDetails';

/**
Which event is being looked at, and the dialog that shows it. Pressing an
event in any view shows what its calendar says about it; a date another page
put on the calendar (a project's day, a trip) opens that page, as the server
named it.
*/
export function usePicked(events: readonly CalendarEvent[]) {
  const [picked, setPicked] = useState<number>();
  const navigate = useNavigate();
  return {
    onPick: (id: string) => {
      const page = events.find((event) => event.id === id)?.page;
      if (page !== undefined) {
        void navigate(page);
        return;
      }
      setPicked(entryOf(events, id));
    },
    details: (
      <OffBoard>
        <EventDetails
          id={picked}
          onClose={() => {
            setPicked(undefined);
          }}
        />
      </OffBoard>
    ),
  };
}
