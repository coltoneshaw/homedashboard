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

On a locked screen only a parent can make a change, so only the parents
are asked, and any parent may do it, listed or not.

`purpose` is what it is for, said when only a parent will do: "Who is it?
A parent, to skip this week". `dialog` is the question; a tile that asks
draws it in `OffBoard`.
*/
export function useAskWho(
  purpose: string,
  options: { personIds?: readonly number[]; isParentNeeded?: boolean } = {},
): { ask: (run: (personId: number, arrived: Arrived) => void) => void; dialog: ReactNode } {
  const { personIds } = options;
  const { isHeld } = useScreenLock();
  const isParentNeeded = options.isParentNeeded === true || isHeld;
  const here = useHere();
  const say = useSay();
  const family = useFamily();
  const [waiting, setWaiting] = useState<{ run: (personId: number, arrived: Arrived) => void }>();

  const canRun = (arrived: Arrived | undefined): arrived is Arrived =>
    arrived !== undefined &&
    (personIds === undefined ||
      personIds.includes(arrived.forId) ||
      (isParentNeeded && arrived.isParent)) &&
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
