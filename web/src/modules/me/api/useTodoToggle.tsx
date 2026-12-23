import { useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { useChange } from '@/lib/useChange';
import type { Todo } from '@/lib/wire';
import { OffBoard, useAskWho } from '@/shared/board';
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
Ticks and unticks to-dos for whoever is here, and says the server's refusal in
its words. A parent here who ticks someone's to-do names that person, so the
stars or the goal entry are theirs and the parent is kept as who tapped; a kid
names no one (the server makes them themselves), and an untick names no one.
At the bare wall nobody is here, so it asks "Who is it?" first, and the answer
follows the same rule. `dialogs` go beside the tile, in `OffBoard`.
*/
export function useTodoToggle(todos: readonly Todo[]): {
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
  const who = useAskWho('tick a to-do');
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
        send(todo, isDone, isDone && arrived.isParent ? todo.personId : undefined);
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
          title="Not done"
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
