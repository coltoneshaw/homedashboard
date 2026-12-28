import { useState } from 'react';
import type { ReactNode } from 'react';
import { WhoDialog } from '@/shared/ds';
import { useFamily } from './useFamily';
import { useHere, useSay } from './useHere';
import type { Arrived } from './useHere';
import { useScreenLock } from './useScreenLock';

/**
Runs something that is somebody's act, for whoever is here. When the person
here may do it (they are in `personIds`, or no list was given, and a parent
is here if one is needed) it runs at once with `forId`. Otherwise it asks
"Who is it?" with the faces of the people who may, then the parents; a face
tapped there is the same act as in the dock, PIN pad and all, and `run` is
called once that person is here. Dismissing the question or the pad runs
nothing.

`purpose` is what it is for, said when only a parent will do: "Who is it?
A parent, to skip this week". `dialog` is the question; a tile that asks
draws it in `OffBoard`.
*/
export function useAskWho(
  purpose: string,
  options: { personIds?: readonly number[]; isParentNeeded?: boolean } = {},
): { ask: (run: (personId: number, arrived: Arrived) => void) => void; dialog: ReactNode } {
  const { personIds, isParentNeeded = false } = options;
  const here = useHere();
  const say = useSay();
  const family = useFamily();
  const { isHeld } = useScreenLock();
  const [waiting, setWaiting] = useState<{ run: (personId: number, arrived: Arrived) => void }>();

  const canRun = (arrived: Arrived | undefined): arrived is Arrived =>
    arrived !== undefined &&
    (personIds === undefined || personIds.includes(arrived.forId)) &&
    (!isParentNeeded || arrived.isParent);

  const parents = family.people.filter((person) => !person.isKid);
  const listed = isParentNeeded
    ? parents
    : [
        ...family.people.filter(
          (person) => personIds === undefined || personIds.includes(person.id),
        ),
        ...parents.filter((person) => personIds !== undefined && !personIds.includes(person.id)),
      ];

  return {
    ask: (run) => {
      const now =
        here.forId === undefined
          ? undefined
          : { forId: here.forId, isParent: here.person?.isKid === false };
      if (canRun(now)) run(now.forId, now);
      else setWaiting({ run });
    },
    dialog: (
      <WhoDialog
        opened={waiting !== undefined}
        title={isParentNeeded ? `Who is it? A parent, to ${purpose}` : 'Who is it?'}
        people={listed}
        onPick={(personId) => {
          const run = waiting?.run;
          // On a locked screen a kid is not signed in or asked for their own PIN,
          // which could only be refused: the change runs for them, naming them,
          // and the server's 423 brings a parent's PIN. The credit stays theirs.
          const picked = family.people.find((person) => person.id === personId);
          if (isHeld && picked?.isKid === true) {
            const arrived: Arrived = { forId: personId, isParent: false, isPicked: true };
            setWaiting(undefined);
            if (run && canRun(arrived)) run(personId, arrived);
            return;
          }
          say(personId, (arrived) => {
            if (run && canRun(arrived)) run(arrived.forId, arrived);
          });
        }}
        onClose={() => {
          setWaiting(undefined);
        }}
      />
    ),
  };
}
