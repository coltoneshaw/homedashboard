import { Stack } from '@mantine/core';
import type { ReactNode } from 'react';
import { useFamily, useFrame, useNow } from '@/shared/board';
import { Badge, Callout, TaskListBlock, Text, TickRow } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useChoresBoard } from './api/useChoresBoard';
import { useTickChore } from './api/useTickChore';
import { useUntickChore } from './api/useUntickChore';
import { dueWords } from './parts/grabWords';

type GrabTask = Parameters<typeof TaskListBlock>[0]['tasks'][number];

/**
A sheet row's second line, as the tile draws it: who did it, otherwise when it is due.
*/
function lineOf(task: GrabTask): { detail?: string; isDetailUrgent?: boolean } {
  if (task.detail) return { detail: task.detail };
  if (task.due && !task.isDone)
    return { detail: task.due, isDetailUrgent: task.isOverdue ?? false };
  return {};
}

interface GrabsListProperties {
  onOpen?: () => void;
  actions?: ReactNode;
  /**
  Full screen: the rows alone, under the sheet's own title, with no tile
  around them to say "Up for grabs" again.
  */
  isSheet?: boolean;
}

/**
The jobs nobody owns, as the chores board sends them. Ticking one is "I'll do it": whoever is here gets the stars, and at a bare wall it asks who first. A parent on a person's page gives the stars to that person. What the server says when a tick is refused is shown above the list.
*/
export function GrabsList({ onOpen, actions, isSheet = false }: GrabsListProperties) {
  const query = useChoresBoard();
  const { people } = useFamily();
  const { today } = useNow();
  const pageId = useFrame()?.personId;
  const ticking = useTickChore(undefined, pageId);
  const unticking = useUntickChore();
  const error = ticking.error ?? unticking.error;
  const toggle = (id: string, isDone: boolean) => {
    (isDone ? ticking.tick : unticking.untick)({ jobId: Number(id) });
  };
  return (
    <>
      <QueryState query={query} errorTitle="Could not load the jobs up for grabs">
        {(board) => {
          const tasks = board.grabs.map((job): GrabTask => {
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
          });
          if (!isSheet) {
            return (
              <TaskListBlock
                kind="grabs"
                error={error?.message}
                tasks={tasks}
                onToggle={toggle}
                {...(onOpen ? { onOpen } : {})}
                {...(actions ? { actions } : {})}
              />
            );
          }
          return (
            <Stack gap="xs">
              {error ? (
                <Callout kind="error" title="Could not tick it">
                  {error.message}
                </Callout>
              ) : null}
              {tasks.length === 0 ? <Text tone="quiet">Nothing up for grabs</Text> : null}
              {tasks.map((task) => (
                <TickRow
                  key={task.id}
                  label={task.title}
                  isDone={task.isDone}
                  onChange={(isDone) => {
                    toggle(task.id, isDone);
                  }}
                  {...lineOf(task)}
                  aside={
                    <Badge
                      tone={task.isDone ? 'plain' : 'family'}
                    >{`${String(task.stars ?? 0)} ★`}</Badge>
                  }
                />
              ))}
            </Stack>
          );
        }}
      </QueryState>
      {ticking.dialog}
      {unticking.dialog}
    </>
  );
}
