import type { ReactNode } from 'react';
import { useFamily, useFrame, useNow } from '@/shared/board';
import { TaskListBlock } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useChoresBoard } from './api/useChoresBoard';
import { useTickChore } from './api/useTickChore';
import { useUntickChore } from './api/useUntickChore';
import { dueWords } from './parts/grabWords';

interface GrabsListProperties {
  onOpen?: () => void;
  actions?: ReactNode;
}

/**
The jobs nobody owns, as the chores board sends them. Ticking one is "I'll do it": whoever is here gets the stars, and at a bare wall it asks who first. A parent on a person's page gives the stars to that person. What the server says when a tick is refused is shown above the list.
*/
export function GrabsList({ onOpen, actions }: GrabsListProperties) {
  const query = useChoresBoard();
  const { people } = useFamily();
  const { today } = useNow();
  const pageId = useFrame()?.personId;
  const ticking = useTickChore(undefined, pageId);
  const unticking = useUntickChore();
  const error = ticking.error ?? unticking.error;
  return (
    <>
      <QueryState query={query} errorTitle="Could not load the jobs up for grabs">
        {(board) => (
          <TaskListBlock
            kind="grabs"
            error={error?.message}
            tasks={board.grabs.map((job) => {
              const by = job.isDone ? people.find((one) => one.id === job.creditId) : undefined;
              const due = dueWords(job, today);
              return {
                id: String(job.id),
                title: job.title,
                stars: job.stars,
                isDone: job.isDone,
                isOverdue: job.due === 'late',
                ...(by ? { detail: `${by.name} did it` } : due && { due }),
              };
            })}
            onToggle={(id, isDone) => {
              (isDone ? ticking.tick : unticking.untick)({ jobId: Number(id) });
            }}
            {...(onOpen ? { onOpen } : {})}
            {...(actions ? { actions } : {})}
          />
        )}
      </QueryState>
      {ticking.dialog}
      {unticking.dialog}
    </>
  );
}
