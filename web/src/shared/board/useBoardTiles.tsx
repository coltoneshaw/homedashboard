import { Stack } from '@mantine/core';
import { useState } from 'react';
import type { BoardGrid, BoardItem } from '@/lib/wire';
import { Button, Callout } from '@/shared/ds';
import { useSaveBoard, useSavedBoard } from './useSavedBoard';

/**
Keeps a project's board in step with its lists: a new list gets a tile, and a
list put away takes its tile with it. A board that does not save says so, with
Try again, since the list itself has already changed.
*/
export function useBoardTiles(boardKey: string) {
  type Change = (items: BoardItem[], grid: BoardGrid | undefined) => BoardItem[];
  const board = useSavedBoard(boardKey).data;
  const save = useSaveBoard(boardKey);
  const [failed, setFailed] = useState<{ next: Change; onSaved: () => void } | undefined>();
  const change = (next: Change, onSaved: () => void = () => undefined) => {
    if (board === undefined) return;
    setFailed(undefined);
    save.mutate(
      {
        items: next(board.items, board.grid),
        ...(board.grid && { grid: board.grid }),
        ...(board.schedule && { schedule: board.schedule }),
      },
      {
        onSuccess: onSaved,
        onError: () => {
          setFailed({ next, onSaved });
        },
      },
    );
  };
  const problem = failed && (
    <Callout kind="error" title="The board did not save">
      <Stack gap="xs" align="flex-start">
        {save.error?.message}
        <Button
          kind="quiet"
          loading={save.isPending}
          onClick={() => {
            change(failed.next, failed.onSaved);
          }}
        >
          Try again
        </Button>
      </Stack>
    </Callout>
  );
  return { change, problem };
}
