import { useOpenSheet } from '@/shared/board';
import type { SheetProperties } from '@/shared/board';
import { Sheet, TaskListBlock } from '@/shared/ds';
import { GrabsSheetBody, GrabsTileBody } from '../Grabs';
import { AddJobButton } from '../parts/AddJobButton';
import { GRABS } from './ids';

/**
The jobs nobody owns on a board. It opens the list full screen.
*/
export function GrabsTile() {
  const { open } = useOpenSheet();
  return (
    <GrabsTileBody
      actions={<AddJobButton />}
      onOpen={() => {
        open(GRABS);
      }}
    />
  );
}

/**
The tile with made-up jobs, for the gallery: nothing is asked of the server.
*/
export function GrabsPreview() {
  return (
    <TaskListBlock
      kind="grabs"
      tasks={[
        { id: '1', title: 'Wash the car', stars: 3, due: 'Due today', isDone: false },
        { id: '2', title: 'Weed the front bed', stars: 2, due: 'This week', isDone: false },
      ]}
      onToggle={() => undefined}
    />
  );
}

/**
The jobs nobody owns, full screen: the title once, the + to add one where the
parent buttons show, and every row (a sheet scrolls, so nothing is cut).
*/
export function GrabsSheet({ subject, onClose }: SheetProperties) {
  return (
    <Sheet
      isPopOut
      isOpen={subject !== undefined}
      onClose={onClose}
      title="Up for grabs"
      actions={<AddJobButton />}
    >
      <GrabsSheetBody />
    </Sheet>
  );
}
