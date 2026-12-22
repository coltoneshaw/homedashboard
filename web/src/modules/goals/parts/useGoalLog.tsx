import { useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { Group } from '@mantine/core';
import { OffBoard, useAskWho, useHere } from '@/shared/board';
import { Button, Callout, Dialog, Form } from '@/shared/ds';
import type { Goal, GoalTrack } from '@/lib/wire';
import { useLogEntry } from '../api/useLogEntry';
import { useVoidEntry } from '../api/useVoidEntry';

interface Logged {
  /**
  What logging is called, for a button or a tile's action.
  */
  action: { label: string; onRun: () => void; isBusy: boolean } | undefined;
  /**
  What goes with it, drawn wherever the goal is: Undo right after, the server's refusal, the question of how much or who.
  */
  aside: ReactNode;
}

/**
Whether logging by hand makes sense for a goal: a total adds up and a level
takes a reading. Steps are ticked and a date is set, each their own way.
*/
function isLoggedByHand(shape: Goal['shape']): boolean {
  return shape === 'total' || shape === 'level';
}

/**
One tap for a count, a question for any other amount.
*/
function isOneTap(unit: Goal['unit']): boolean {
  return unit.kind === 'count' || unit.kind === 'none';
}

/**
Logging on a goal's number: one tap for a count, a small form for an amount, and
"Who is it?" when several may log a shared number. Right after, Undo takes the
entry back. The server decides who may log, and a refusal is said in its words.
`action` is undefined when the reader may not log this number.
*/
export function useGoalLog(
  goal: Pick<Goal, 'id' | 'title' | 'unit' | 'can' | 'shape'>,
  track: GoalTrack,
): Logged {
  const log = useLogEntry();
  const undo = useVoidEntry();
  const [isAsking, setIsAsking] = useState(false);
  const [draft, setDraft] = useState({ amount: 1 });
  const [lastId, setLastId] = useState<number>();
  const [error, setError] = useState<string>();
  const [isUndoing, setIsUndoing] = useState(false);
  const here = useHere();
  const [forId, setForId] = useState<number>();
  const isShared = track.personId === undefined && track.can.logPersonIds.length > 1;
  const inFlight = useRef(false);
  const who = useAskWho('log', { personIds: track.can.logPersonIds });

  const send = (valueMilli: number, personId?: number) => {
    if (inFlight.current) return;
    inFlight.current = true;
    setError(undefined);
    setIsUndoing(false);
    log.mutate(
      {
        id: goal.id,
        entry: {
          trackId: track.trackId,
          valueMilli,
          ...(personId !== undefined && { personId }),
        },
      },
      {
        onSuccess: (entry) => {
          inFlight.current = false;
          setLastId(entry.id);
          setIsAsking(false);
        },
        onError: (failed) => {
          inFlight.current = false;
          setError(failed.message);
        },
      },
    );
  };
  const start = (personId?: number) => {
    setForId(personId);
    if (isOneTap(goal.unit)) send(goal.unit.stepMilli > 0 ? goal.unit.stepMilli : 1000, personId);
    else setIsAsking(true);
  };
  const isNobodyHere = here.forId === undefined;
  const isAllowed =
    (track.can.canLog || isNobodyHere) && goal.can.canLogByHand && isLoggedByHand(goal.shape);
  const unit = goal.unit.label === '' ? 'Amount' : `Amount, ${goal.unit.label}`;

  return {
    action: isAllowed
      ? {
          label: 'Log',
          onRun: () => {
            if (inFlight.current) return;
            setLastId(undefined);
            // The server said this reader may log: only a shared number asks who.
            // At the bare wall nobody is here, so any number asks first.
            if (!isShared && track.can.canLog) {
              start();
            } else {
              who.ask((personId) => {
                start(personId);
              });
            }
          },
          isBusy: log.isPending,
        }
      : undefined,
    aside: (
      <>
        {lastId === undefined ? null : (
          <Group gap="xs" wrap="nowrap">
            <Button
              kind="quiet"
              size="compact-sm"
              loading={undo.isPending}
              onClick={() => {
                setError(undefined);
                setIsUndoing(true);
                undo.mutate(lastId, {
                  onSuccess: () => {
                    setLastId(undefined);
                  },
                  onError: (failed) => {
                    setError(failed.message);
                  },
                });
              }}
            >
              Undo
            </Button>
          </Group>
        )}
        {error === undefined ? null : (
          <Callout kind="error" title={isUndoing ? 'Not undone' : 'Not logged'}>
            {error}
          </Callout>
        )}
        <OffBoard>
          {who.dialog}
          <Dialog
            opened={isAsking}
            onClose={() => {
              setIsAsking(false);
            }}
            title={`Log ${goal.title}`}
            centered
          >
            <Form
              fields={[{ kind: 'number', key: 'amount', label: unit, min: 1, max: 100_000 }]}
              value={draft}
              onChange={setDraft}
              submitLabel="Log"
              onCancel={() => {
                setIsAsking(false);
              }}
              isBusy={log.isPending}
              error={error}
              onSubmit={(done) => {
                send(done.amount * 1000, forId);
              }}
            />
          </Dialog>
        </OffBoard>
      </>
    ),
  };
}
