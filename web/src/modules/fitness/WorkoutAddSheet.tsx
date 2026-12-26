import { useRef, useState } from 'react';
import { useFamily, useHere } from '@/shared/board';
import type { SheetProperties } from '@/shared/board';
import { WhoDialog } from '@/shared/ds';
import { AddWorkoutDialog } from './AddWorkoutDialog';

/**
A workout for whoever a write here names, as a sheet for the dock's Add.
With nobody here it asks who first.
*/
export function WorkoutAddSheet({ onClose }: SheetProperties) {
  const { people } = useFamily();
  const { forId } = useHere();
  const [picked, setPicked] = useState(forId);
  // The who box closes itself after a pick: only a close without one closes the sheet.
  const pickMade = useRef(false);
  const who = people.find((person) => person.id === picked);
  if (!who) {
    return (
      <WhoDialog
        opened
        title="Who worked out?"
        people={people}
        onPick={(id) => {
          pickMade.current = true;
          setPicked(id);
        }}
        onClose={() => {
          if (!pickMade.current) onClose();
        }}
      />
    );
  }
  return (
    <AddWorkoutDialog personId={who.id} name={who.name} kind="lift" isOpen onClose={onClose} />
  );
}
