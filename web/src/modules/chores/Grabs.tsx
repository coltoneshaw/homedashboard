import { Stack } from '@mantine/core';
import type { ReactNode } from 'react';
import { useFamily, useFrame, useNow } from '@/shared/board';
import { Badge, Callout, TaskListBlock, taskSays, Text, TickRow } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import type { ChoresBoard } from '@/lib/wire';
import { useChoresBoard } from './api/useChoresBoard';
import { useTickChore } from './api/useTickChore';
import { useUntickChore } from './api/useUntickChore';
import { dueWords } from './parts/grabWords';

type GrabTask = Parameters<typeof TaskListBlock>[0]['tasks'][number];

/**
The jobs nobody owns, as the chores board sends them, with what a tick does.
Ticking one is "I'll do it": whoever is here gets the stars, and at a bare
wall it asks who first. A parent on a person's page gives the stars to that
person. `dialogs` is the "Who is it?" question, drawn beside the rows.
*/
function useGrabs() {
  const query = useChoresBoard();
  const { people } = useFamily();
  const { today } = useNow();
  const pageId = useFrame()?.personId;
  const ticking = useTickChore(undefined, pageId);
  const unticking = useUntickChore();
  const tasksOf = (board: ChoresBoard): GrabTask[] =>
    board.grabs.map((job) => {
      const by = job.isDone ? people.find((one) => one.id === job.creditId) : undefined;
      const due = dueWords(job, today);
      return {
        id: String(job.id),
        title: job.title,
        stars: job.stars,
        isDone: job.isDone,
        // A done grab is taken back only where the server says this reader may.
        ...(job.isDone && !job.canUntick && { isLocked: true }),
        isOverdue: job.due === 'late',
        ...(by ? { detail: `${by.name} did it` } : due && { due }),
      };
    });
  return {
    query,
    tasksOf,
    error: ticking.error ?? unticking.error,
    toggle: (id: string, isDone: boolean) => {
      (isDone ? ticking.tick : unticking.untick)({ jobId: Number(id) });
    },
    dialogs: (
      <>
        {ticking.dialog}
        {unticking.dialog}
      </>
    ),
  };
}

/**
A sheet row's second line, as the tile draws it: who did it, otherwise when it is due.
*/
function lineOf(task: GrabTask): { detail?: string; isDetailUrgent?: boolean } {
  if (task.detail) return { detail: task.detail };
  if (task.due && !task.isDone)
    return { detail: task.due, isDetailUrgent: task.isOverdue ?? false };
  return {};
}

/**
The jobs nobody owns as a tile: as many as fit, then "+N more". What the server
says when a tick is refused is shown above the list.
*/
export function GrabsTileBody({ onOpen, actions }: { onOpen?: () => void; actions?: ReactNode }) {
  const grabs = useGrabs();
  return (
    <>
      <QueryState query={grabs.query} errorTitle="Could not load the jobs up for grabs">
        {(board) => (
          <TaskListBlock
            kind="grabs"
            error={grabs.error?.message}
            tasks={grabs.tasksOf(board)}
            onToggle={grabs.toggle}
            {...(onOpen ? { onOpen } : {})}
            {...(actions ? { actions } : {})}
          />
        )}
      </QueryState>
      {grabs.dialogs}
    </>
  );
}

/**
The jobs nobody owns full screen: every row, under the sheet's own title, with
no tile around them to say "Up for grabs" again.
*/
export function GrabsSheetBody() {
  const grabs = useGrabs();
  return (
    <>
      <QueryState query={grabs.query} errorTitle="Could not load the jobs up for grabs">
        {(board) => {
          const tasks = grabs.tasksOf(board);
          return (
            <Stack gap="xs">
              {grabs.error ? (
                <Callout kind="error" title="Could not tick it">
                  {grabs.error.message}
                </Callout>
              ) : null}
              {tasks.length === 0 ? <Text tone="quiet">Nothing up for grabs</Text> : null}
              {tasks.map((task) => (
                <TickRow
                  key={task.id}
                  label={task.title}
                  says={taskSays(task)}
                  isDone={task.isDone}
                  {...(task.isLocked && { isLocked: true })}
                  onChange={(isDone) => {
                    grabs.toggle(task.id, isDone);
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
      {grabs.dialogs}
    </>
  );
}
