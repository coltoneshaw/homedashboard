import { IconPlus } from '@tabler/icons-react';
import { useState } from 'react';
import type { Day } from '@/lib/dates';
import { OffBoard, useAskParent, useNow, useShouldShowParentButtons } from '@/shared/board';
import { nextHour } from './eventDraft';
import { EventForm } from './EventForm';
import type { Opening } from './EventForm';

/**
Adding an event from a calendar tile: the + on its head and a tap on an
empty hour or day open the form, filled in with that day and time. For a
signed-in parent only: for anyone else `add` is left out, and nothing that
adds is drawn.
*/
export function useAdding() {
  const now = useNow();
  const isParent = useShouldShowParentButtons();
  const parent = useAskParent('add an event');
  const [opening, setOpening] = useState<Opening>();
  const add = (day: Day, minutes = day === now.today ? nextHour(now.minutes) : 9 * 60) => {
    // The bare wall asks for a parent's PIN first: the calendars the form lists are a parent's to read.
    parent.ask(() => {
      setOpening({ kind: 'add', day, minutes });
    });
  };
  const action = {
    label: 'Add event',
    icon: IconPlus,
    onRun: () => {
      add(now.today);
    },
  };
  return {
    ...(isParent && { add, actions: [action] }),
    adding: (
      <OffBoard>
        {parent.gate}
        <EventForm
          opening={isParent ? opening : undefined}
          onClose={() => {
            setOpening(undefined);
          }}
        />
      </OffBoard>
    ),
  };
}
