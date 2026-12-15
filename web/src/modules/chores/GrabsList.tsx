import { Modal } from '@mantine/core';
import { useState } from 'react';
import { OffBoard } from '@/shared/board';
import { FacePicker, samplePeople, TaskListBlock } from '@/shared/ds';
import { useGrabs } from './grabsStore';

/**
The jobs nobody owns. Ticking one asks who did it, and that person gets the credit.
*/
export function GrabsList({ onOpen }: { onOpen?: () => void }) {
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
        <Modal
          opened={asking !== undefined}
          onClose={() => {
            setAsking(undefined);
          }}
          title="Who did it?"
          size="xl"
          centered
        >
          <FacePicker
            people={samplePeople}
            onPick={(personId) => {
              if (asking !== undefined) credit(asking, personId);
              setAsking(undefined);
            }}
          />
        </Modal>
      </OffBoard>
    </>
  );
}
