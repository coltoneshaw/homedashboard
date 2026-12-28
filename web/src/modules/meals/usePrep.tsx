import { useState } from 'react';
import type { ReactNode } from 'react';
import { useChange } from '@/lib/useChange';
import { OffBoard, useAskWho } from '@/shared/board';
import { Button, Dialog, Text } from '@/shared/ds';

/**
A get-ahead step as the screens hold it: its to-do's id, who it is for (left
out, it is the day's cook) and whether it is done.
*/
export interface PrepReference {
  id: number;
  personId?: number;
  isDone: boolean;
}

/**
Ticks and unticks a get-ahead step, which is a to-do of kind `mealPrep` on
someone's list, and gives it to a person. A tick asks "Who is it?" the way a
chore tick does, naming the person the step is for; the server judges who may
tick it and its sentence shows. A second tap while one is on its way sends
nothing. The server's refusal shows in "Not changed". `dialogs` go beside the
tile, in `OffBoard`.
*/
export function usePrep(): {
  toggle: (step: PrepReference) => void;
  give: (id: number, personId: number | undefined) => void;
  dialogs: ReactNode;
} {
  const tick = useChange(
    'PUT /todos/{source}/{id}/done',
    (given: { id: number; personId?: number }) => ({
      path: { source: 'mealPrep' as const, id: String(given.id) },
      body: given.personId === undefined ? {} : { personId: given.personId },
    }),
  );
  const untick = useChange('DELETE /todos/{source}/{id}/done', (id: number) => ({
    path: { source: 'mealPrep' as const, id: String(id) },
  }));
  const hand = useChange(
    'PUT /meals/prep/{id}/person',
    (given: { id: number; personId?: number }) => ({
      path: { id: given.id },
      body: given.personId === undefined ? {} : { personId: given.personId },
    }),
  );
  const who = useAskWho('tick a get-ahead step');
  const [error, setError] = useState<string>();
  const isBusy = tick.isPending || untick.isPending || hand.isPending;
  const settle = {
    onError: (failed: Error) => {
      setError(failed.message);
    },
  };
  return {
    toggle: (step) => {
      if (isBusy) return;
      setError(undefined);
      who.ask((_here, arrived) => {
        if (step.isDone) {
          untick.mutate(step.id, settle);
        } else {
          // Who it is for is the step's person, else a kid picked on a locked
          // wall (not signed in); the server says who may tick it.
          const personId = step.personId ?? (arrived.isPicked === true ? arrived.forId : undefined);
          tick.mutate({ id: step.id, ...(personId !== undefined && { personId }) }, settle);
        }
      });
    },
    give: (id, personId) => {
      if (isBusy) return;
      setError(undefined);
      hand.mutate({ id, ...(personId !== undefined && { personId }) }, settle);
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
