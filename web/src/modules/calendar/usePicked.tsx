import { useState } from 'react';
import type { CalendarEvent } from '@/lib/wire';
import { OffBoard } from '@/shared/board';
import { entryOf } from './calendarViews';
import { EventDetails } from './EventDetails';

/**
Which event is being looked at, and the dialog that shows it. Pressing an
event in any view shows what its calendar says about it.
*/
export function usePicked(events: readonly CalendarEvent[]) {
  const [picked, setPicked] = useState<number>();
  return {
    onPick: (id: string) => {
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
