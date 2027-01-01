import { useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { Group } from '@mantine/core';
import { OffBoard, useAskWho, useFamily, useHere } from '@/shared/board';
import { Button, Dialog, Form, Text, WhoDialog } from '@/shared/ds';
import type { Goal, GoalTrack } from '@/lib/wire';
import { useLogEntry } from '../api/useLogEntry';
import { useVoidEntry } from '../api/useVoidEntry';
import { setLastLogged, useLastLogged } from '../lastLogged';
import { logWords } from '../logWords';

interface Logged {
  /**
  What logging is called, for a button or a tile's action.
  */
  action: { label: string; onRun: () => void; isBusy: boolean } | undefined;
  /**
  What goes with it, drawn wherever the goal is: Undo right after, and the dialogs for how much, who and the server's refusal.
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
  goal: Pick<Goal, 'id' | 'title' | 'unit' | 'can' | 'shape' | 'audience' | 'logLabel'>,
  track: GoalTrack,
): Logged {
  const log = useLogEntry();
  const undo = useVoidEntry();
  const [isAsking, setIsAsking] = useState(false);
  const [draft, setDraft] = useState({ amount: 1 });
  const lastId = useLastLogged(goal.id, track.trackId);
  const setLastId = (entryId: number | undefined) => {
    setLastLogged(goal.id, track.trackId, entryId);
  };
  const [error, setError] = useState<string>();
  const [isUndoing, setIsUndoing] = useState(false);
  const here = useHere();
  const [forId, setForId] = useState<number>();
  const [isChoosing, setIsChoosing] = useState(false);
  const family = useFamily();
  const { logPersonIds } = track.can;
  // A number with no owner of its own: a household's (credits nobody) or a
  // shared one that several may log (credits the person named).
  const isShared =
    track.personId === undefined && goal.audience === 'people' && logPersonIds.length > 0;
  const inFlight = useRef(false);
  // A parent may log for anyone, so a parent signing in at the bare wall can run it too.
  const parentIds = family.people.filter((person) => !person.isKid).map((person) => person.id);
  const who = useAskWho('log', { personIds: [...logPersonIds, ...parentIds] });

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
  // How much, when it was asked before anyone signed in.
  const early = useRef<number>(undefined);
  // Who signs in next, once the amount is in.
  const waiting = useRef<(signedId: number) => void>(undefined);
  const start = (personId?: number) => {
    setForId(personId);
    const amount = early.current;
    early.current = undefined;
    if (amount !== undefined) send(amount, personId);
    else if (isOneTap(goal.unit))
      send(goal.unit.stepMilli > 0 ? goal.unit.stepMilli : 1000, personId);
    else setIsAsking(true);
  };
  const isNobodyHere = here.forId === undefined;
  const isAllowed =
    (track.can.canLog || isNobodyHere) && goal.can.canLogByHand && isLoggedByHand(goal.shape);
  const unit = goal.unit.label === '' ? 'Amount' : `Amount, ${goal.unit.label}`;

  return {
    action: isAllowed
      ? {
          label: logWords(goal),
          onRun: () => {
            if (inFlight.current) return;
            setLastId(undefined);
            // A log backed out partway leaves nothing behind for this one.
            early.current = undefined;
            waiting.current = undefined;
            // The server already lets a parent log for any owner and credits the
            // owner: a number with one owner or a household sends nobody. Only a
            // shared number says who: a kid is themselves, one logger is that
            // logger, and a parent with several to choose from is asked.
            const go = (signedId: number) => {
              if (!isShared) {
                start();
                return;
              }
              const [only] = logPersonIds;
              const isKid = family.people.find((person) => person.id === signedId)?.isKid === true;
              if (isKid) start(signedId);
              else if (only !== undefined && logPersonIds.length === 1) start(only);
              else setIsChoosing(true);
            };
            // At the bare wall nobody is here: someone signs in first. Signing
            // in closes the sheet this may be on, so an amount is asked before.
            if (track.can.canLog) go(here.forId ?? 0);
            else if (isOneTap(goal.unit)) who.ask(go);
            else {
              waiting.current = go;
              setIsAsking(true);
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
        <OffBoard>
          {who.dialog}
          <WhoDialog
            opened={isChoosing}
            title="Who is it?"
            people={family.people.filter((person) => logPersonIds.includes(person.id))}
            onPick={(personId) => {
              start(personId);
            }}
            onClose={() => {
              setIsChoosing(false);
            }}
          />
          <Dialog
            opened={error !== undefined && !isAsking}
            onClose={() => {
              setError(undefined);
            }}
            title={isUndoing ? 'Not undone' : 'Not logged'}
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
          <Dialog
            opened={isAsking}
            onClose={() => {
              waiting.current = undefined;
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
                waiting.current = undefined;
                setIsAsking(false);
              }}
              isBusy={log.isPending}
              error={error}
              onSubmit={(done) => {
                const then = waiting.current;
                waiting.current = undefined;
                if (then === undefined) {
                  send(done.amount * 1000, forId);
                  return;
                }
                early.current = done.amount * 1000;
                setIsAsking(false);
                who.ask(then);
              }}
            />
          </Dialog>
        </OffBoard>
      </>
    ),
  };
}
