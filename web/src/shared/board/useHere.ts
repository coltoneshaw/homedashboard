import { useSyncExternalStore } from 'react';
import { useFamily } from './useFamily';
import type { FamilyPerson } from './useFamily';
import { useLeave } from './useScreenLock';
import { useSession, useStartFace } from './useSession';

/**
Who a face tap left here, for whoever asked: the person a write should name,
and whether a parent is here.
*/
export interface Arrived {
  forId: number;
  isParent: boolean;
  /**
  Picked on a locked screen, not signed in: the change must name them, and
  the screen asks for a parent's PIN when the server says it is locked.
  */
  isPicked?: true;
}

/**
Called once a tapped face is here, or with nothing when it did not come to
that (the pad was dismissed, the server said no).
*/
export type AfterFace = (arrived: Arrived | undefined) => void;

/**
What the shell holds beyond the session. Who is signed in is never kept
here: the session says it.
*/
interface HereState {
  /**
  The kid a parent who is here is acting for.
  */
  actingForId?: number | undefined;
  /**
  Whose session the shell itself opened, by a face tap or a person's pad.
  Kept as a person, not a yes or no, so a session someone else opened since
  (the key at the top, kid lock's parent) is never taken for the shell's.
  */
  openedForId?: number | undefined;
  /**
  Whose pad is open, and who is waiting on it.
  */
  asking?: { id: number; after?: AfterFace } | undefined;
  /**
  The kid here by a face tap, to put back after kid lock borrows the screen.
  */
  faceKidId?: number | undefined;
  /**
  The server's sentence when it refused a face sign-in, until it is closed.
  */
  refusal?: string | undefined;
}

const nobody: HereState = {};
const store: { state: HereState } = { state: nobody };
const listeners = new Set<() => void>();

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

/**
What the shell holds now, outside React: for the host's rules, which read
it when the session changes.
*/
export function readHere(): HereState {
  return store.state;
}

/**
Changes what the shell holds and tells everyone who reads it, when anything
did change. A change that changes nothing draws nothing: kid lock's question
is answered between two draws, and an early one would take it away.
*/
export function changeHere(patch: Partial<HereState>) {
  const before = store.state;
  const next = { ...before, ...patch };
  const keys = new Set([...Object.keys(before), ...Object.keys(next)]) as Set<keyof HereState>;
  if ([...keys].every((key) => Object.is(before[key], next[key]))) return;
  store.state = next;
  for (const listener of listeners) listener();
}

/**
Forgets everything the shell held about who is here. For tests, which share
one module between them.
*/
export function resetHere() {
  store.state = nobody;
  for (const listener of listeners) listener();
}

/**
What the shell holds, as state a component redraws on.
*/
export function useHereState(): HereState {
  return useSyncExternalStore(subscribe, readHere, readHere);
}

/**
Who is signed in on this screen, as one of the family: the session's person.
Nobody with no server, or until the server has named the family.
*/
function usePerson() {
  const session = useSession().data;
  const family = useFamily();
  const personId = session?.personId;
  const person =
    personId === undefined ? undefined : family.people.find((each) => each.id === personId);
  return { session, family, person };
}

/**
What a tapped face does. It never navigates: a face says "this is me".

| Who is here | Face tapped                | On a wall              | Elsewhere   |
| Nobody      | A kid with no PIN          | signed in by the face  | their pad   |
| Nobody      | Anyone with a PIN          | their pad              | the same    |
| A kid       | Their own                  | nothing                | nothing     |
| A kid       | Another kid with no PIN    | signed in by the face  | their pad   |
| A kid       | Anyone with a PIN          | their pad              | the same    |
| A parent    | A kid                      | acts for that kid      | the same    |
| A parent    | Their own                  | acting ends            | the same    |
| A parent    | The other parent           | that parent's pad      | the same    |

`after` hears who is here afterwards; the shell's own callers use it.
*/
export function useSay(): (id: number, after?: AfterFace) => void {
  const { session, family, person } = usePerson();
  const start = useStartFace();
  return (id, after) => {
    const tapped = family.people.find((each) => each.id === id);
    if (!session || !tapped) return;
    if (person && !person.isKid) {
      if (tapped.id === person.id) {
        changeHere({ actingForId: undefined });
        after?.({ forId: person.id, isParent: true });
      } else if (tapped.isKid) {
        changeHere({ actingForId: tapped.id });
        after?.({ forId: tapped.id, isParent: true });
      } else {
        changeHere({ asking: { id: tapped.id, ...(after && { after }) } });
      }
      return;
    }
    if (person?.id === tapped.id) {
      after?.({ forId: tapped.id, isParent: false });
      return;
    }
    if (tapped.isKid && !tapped.hasPin && session.deviceKind === 'wall') {
      start.mutate(
        { personId: tapped.id },
        {
          onSuccess: () => {
            changeHere({ openedForId: tapped.id, faceKidId: tapped.id, actingForId: undefined });
            after?.({ forId: tapped.id, isParent: false });
          },
          onError: (error) => {
            changeHere({ refusal: error.message });
            after?.(undefined);
          },
        },
      );
      return;
    }
    changeHere({ asking: { id: tapped.id, ...(after && { after }) } });
  };
}

/**
What a tap on a face in the dock does: the one place that decides it. A tap
that signs someone in leaves the screen where it is: they are here now, on
the page they were looking at. A tap by whoever is already here opens that
person's page; who has to say who they are first is `useSay`'s table, with
one difference: a parent here opens the other parent's page without that
parent's PIN, and never acts as them.

| Who is here | Face tapped                | What happens                            |
| Nobody      | Anyone                     | as `useSay`; the page stays             |
| A kid       | Their own                  | their page                              |
| A kid       | Anyone else                | as `useSay`; the page stays             |
| A parent    | Their own                  | acting ends, their page                 |
| A parent    | A kid                      | acts for that kid, the kid's page       |
| A parent    | The other parent           | that parent's page, no PIN, acting ends |

So signing in is one tap (and a PIN), and a second tap on their own face, in
the pill beside Done, opens their page. Nothing opens when the pad is
dismissed or the server says no.
*/
function useFaceTap(): (id: number, go?: () => void) => void {
  const { family, person } = usePerson();
  const say = useSay();
  return (id, go) => {
    const tapped = family.people.find((each) => each.id === id);
    if (tapped?.isKid === false && person?.isKid === false && tapped.id !== person.id) {
      // Acting for a kid ends: nothing on the other parent's page is the kid's.
      changeHere({ actingForId: undefined });
      go?.();
      return;
    }
    say(id, (arrived) => {
      // A parent here only changes whom they act for; anyone else tapping
      // another face signed that person in, and they stay on this page.
      const isSamePerson = person !== undefined && (!person.isKid || arrived?.forId === person.id);
      if (arrived && isSamePerson) go?.();
    });
  };
}

/**
Who is here on this screen, and what a face tap does. A module asks this,
or asks `useAskWho`; it never starts or ends a session itself.
*/
export function useHere(): {
  /**
  Who is signed in on this screen, from the session and the family.
  */
  person?: FamilyPerson;
  /**
  The kid a parent who is here is acting for.
  */
  actingFor?: FamilyPerson;
  /**
  The person a write should name: actingFor, else person.
  */
  forId?: number;
  /**
  Whether a write here would name this person.
  */
  isMe: (id: number) => boolean;
  /**
  A face in the dock was tapped: see `useFaceTap`. `go` opens that person's
  page once they may see it.
  */
  say: (id: number, go?: () => void) => void;
  /**
  Ends being here.
  */
  done: () => Promise<void>;
} {
  const { session, family, person } = usePerson();
  const here = useHereState();
  const tap = useFaceTap();
  const leave = useLeave();
  const actingFor =
    person && !person.isKid && here.actingForId !== undefined
      ? family.people.find((each) => each.id === here.actingForId && each.isKid)
      : undefined;
  const forId = actingFor?.id ?? person?.id;
  return {
    ...(person && { person }),
    ...(actingFor && { actingFor }),
    ...(forId !== undefined && { forId }),
    isMe: (id) => id === forId,
    say: (id, go) => {
      tap(id, go);
    },
    done: async () => {
      changeHere({ actingForId: undefined, faceKidId: undefined, openedForId: undefined });
      if (session?.kind === 'pin') await leave();
    },
  };
}
