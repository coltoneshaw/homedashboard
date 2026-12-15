import { useState } from 'react';
import { OffBoard, useFamily } from '@/shared/board';
import { Dialog, FacePicker, TaskListBlock } from '@/shared/ds';
import { useGrabs } from './grabsStore';

/**
The jobs nobody owns. Ticking one asks who did it, and that person gets the credit.
*/
export function GrabsList({ onOpen }: { onOpen?: () => void }) {
  const { people } = useFamily();
  const { tasks, credit, undo } = useGrabs();
  const [asking, setAsking] = useState<string>();
  return (
    <>
      <TaskListBlock
        kind="grabs"
        tasks={tasks}
        onToggle={(id, isDone) => {
          if (isDone) setAsking(id);
          else undo(id);
        }}
        {...(onOpen ? { onOpen } : {})}
      />
      <OffBoard>
        <Dialog
          opened={asking !== undefined}
          onClose={() => {
            setAsking(undefined);
          }}
          title="Who did it?"
          size="xl"
          centered
        >
          <FacePicker
            people={people}
            onPick={(personId) => {
              if (asking !== undefined) credit(asking, personId);
              setAsking(undefined);
            }}
          />
        </Dialog>
      </OffBoard>
    </>
  );
}
