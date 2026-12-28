import { useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { useChange } from '@/lib/useChange';
import type { Todo } from '@/lib/wire';
import { OffBoard, useAskWho, useFamily } from '@/shared/board';
import { Button, Dialog, Text } from '@/shared/ds';
import { todoKey } from './todoRows';

interface Tick {
  todo: Todo;
  /**
  Who the tick is for. Left out, it is the person who is here.
  */
  personId?: number;
}

/**
Ticks and unticks to-dos on one person's list for whoever is here, and says the server's refusal in
its words. A parent here who ticks someone's to-do names that person, so the
stars or the goal entry are theirs and the parent is kept as who tapped; a kid
names no one (the server makes them themselves) unless picked on a locked
wall, not signed in, and an untick names no one.
At the bare wall nobody is here, so it asks "Who is it?" first, and the answer
follows the same rule. `dialogs` go beside the tile, in `OffBoard`.
*/
export function useTodoToggle(
  todos: readonly Todo[],
  personId: number,
): {
  toggle: (key: string, isDone: boolean) => void;
  dialogs: ReactNode;
} {
  const tick = useChange('PUT /todos/{source}/{id}/done', (given: Tick) => ({
    path: { source: given.todo.source, id: given.todo.id },
    body: given.personId === undefined ? {} : { personId: given.personId },
  }));
  const untick = useChange('DELETE /todos/{source}/{id}/done', (given: { todo: Todo }) => ({
    path: { source: given.todo.source, id: given.todo.id },
  }));
  // The list is one person's: they may tick it, and so may a parent. Anyone else is asked who it is.
  const parents = useFamily()
    .people.filter((person) => !person.isKid)
    .map((person) => person.id);
  const who = useAskWho('tick a to-do', { personIds: [personId, ...parents] });
  const [error, setError] = useState<string>();
  // A second tap before the first is answered is not sent: pending state reaches the screen a beat late.
  const sending = useRef(false);

  const send = (todo: Todo, isDone: boolean, named: number | undefined) => {
    if (sending.current) return;
    sending.current = true;
    setError(undefined);
    const settle = {
      onError: (failed: Error) => {
        setError(failed.message);
      },
      onSettled: () => {
        sending.current = false;
      },
    };
    if (isDone) tick.mutate({ todo, ...(named !== undefined && { personId: named }) }, settle);
    else untick.mutate({ todo }, settle);
  };

  return {
    toggle: (key, isDone) => {
      const todo = todos.find((each) => todoKey(each) === key);
      if (!todo) return;
      who.ask((_here, arrived) => {
        const isNamed = arrived.isParent || arrived.isPicked === true;
        send(todo, isDone, isDone && isNamed ? todo.personId : undefined);
      });
    },
    dialogs: (
      <OffBoard>
        {who.dialog}
        <Dialog
          opened={error !== undefined}
          onClose={() => {
            setError(undefined);
          }}
          title="Not changed"
          centered
        >
          <Text>{error ?? ''}</Text>
          <Button
            kind="quiet"
            onClick={() => {
              setError(undefined);
            }}
          >
            Close
          </Button>
        </Dialog>
      </OffBoard>
    ),
  };
}
