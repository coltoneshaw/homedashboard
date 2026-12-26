import { useState } from 'react';
import { ParentGate, useAskParent, useNow } from '@/shared/board';
import type { SheetProperties } from '@/shared/board';
import { nextHour } from './eventDraft';
import { EventForm } from './EventForm';
import type { Opening } from './EventForm';

/**
A new event at the next hour today, as a sheet for the dock's Add. A wall
nobody has unlocked asks for a parent's PIN first: the calendars the form
lists are a parent's to read.
*/
export function EventAddSheet({ onClose }: SheetProperties) {
  const now = useNow();
  const { isLocked } = useAskParent();
  const [isUnlocked, setIsUnlocked] = useState(false);
  const [opening] = useState<Opening>(() => ({
    kind: 'add',
    day: now.today,
    minutes: nextHour(now.minutes),
  }));
  const isAsking = isLocked && !isUnlocked;
  return (
    <>
      <ParentGate
        isOpen={isAsking}
        onClose={onClose}
        onUnlocked={() => {
          setIsUnlocked(true);
        }}
      />
      <EventForm opening={isAsking ? undefined : opening} onClose={onClose} />
    </>
  );
}
