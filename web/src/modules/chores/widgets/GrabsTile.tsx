import { useOpenSheet } from '@/shared/board';
import type { SheetProperties } from '@/shared/board';
import { Sheet } from '@/shared/ds';
import { GrabsList } from '../GrabsList';
import { AddJobButton } from '../parts/AddJobButton';
import { GRABS } from './ids';

/**
The jobs nobody owns on a board. It opens the list full screen.
*/
export function GrabsTile() {
  const { open } = useOpenSheet();
  return (
    <GrabsList
      actions={<AddJobButton />}
      onOpen={() => {
        open(GRABS);
      }}
    />
  );
}

/**
The jobs nobody owns, full screen.
*/
export function GrabsSheet({ subject, onClose }: SheetProperties) {
  return (
    <Sheet
      isOpen={subject !== undefined}
      onClose={onClose}
      title="Up for grabs"
      aside="Anyone can do these"
    >
      <GrabsList />
    </Sheet>
  );
}
