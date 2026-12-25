import { Box } from '@mantine/core';
import { hashKey, useQueryClient } from '@tanstack/react-query';
import { useEffect, useRef } from 'react';
import { qk } from '@/lib/queryKeys';
import type { Session } from '@/lib/wire';
import { Button, Dialog, Text } from '@/shared/ds';
import { PersonGate } from './PersonGate';
import { useFamily } from './useFamily';
import { changeHere, readHere, useHereState } from './useHere';
import { whenCovered } from './idle/idleState';
import { useIdle, useIdleSeconds } from './useIdle';
import { endLeaving } from './leaving';
import { useLeaveForSure } from './useScreenLock';
import { useIsSettling } from './settling';
import { useSession, useSessionEnds, useStartFace } from './useSession';
import { useWallMark } from './useWallMark';

const sessionKey = hashKey(qk.session.all());

interface Seen {
  personId?: number | undefined;
  isParent: boolean;
}

/**
Who is here, kept true. Mounted by each shell: `Screen`, beside `LockHost`,
and `ParentPlace` in Admin. It
draws the pad a face opens, and holds three rules about the session changing
under the screen:

- When the person signed in changes, to nobody or to someone else, what was
  sent to them is dropped (`useSessionEnds`).
- When nobody is signed in any more, acting for a kid ends and the shell
  forgets that it opened the session.
- Kid lock wins, and then gives the screen back. On a locked wall a change
  borrows a parent's PIN and signs the parent out again (`LockHost`); that
  PIN ended the session of a kid who was here by their face. When the
  session goes from that parent to nobody on a locked screen, the kid is
  signed in by their face again. Never when the kid's own session ended, and
  never on a screen that is not locked, where a parent who typed their PIN
  took the screen on purpose.

And it forgets who is here when nobody touches the screen. After the
screen's idle seconds (`useIdleSeconds`: `pinIdleSeconds` on a page that
asked to stay long and in Admin, longer while a form has unsaved text)
acting for a kid ends, and a session the shell opened is signed out. On a
wall every PIN session is signed out, however it began. Elsewhere a parent
who came in another way (the key at the top, a parent's PIN in front of
Admin or a tile's action) keeps theirs until the server's own PIN idle time
ends it, as the key promises.

The rules read every answer the session is given, not only the ones the
screen is drawn with: kid lock's parent can come and go between two draws.
*/
export function HereHost() {
  const client = useQueryClient();
  // Whoever signed in here leaves: what was sent to them goes.
  useSessionEnds();
  useWallMark();
  const family = useFamily();
  const here = useHereState();
  const { mutate: startFace } = useStartFace();
  const session = useSession().data;
  const leaveForSure = useLeaveForSure();

  const seconds = useIdleSeconds();
  const idleSeconds = session?.personId === undefined ? 0 : seconds;
  // What leaving does is told by the session as it is when the photos cover the screen.
  const forgetWhoIsHere = () => {
    const held = readHere();
    changeHere({ actingForId: undefined });
    if (session?.kind !== 'pin') return;
    const isOpenedHere = held.openedForId !== undefined && held.openedForId === session.personId;
    // A wall signs out whoever is on it, however they came in: nobody is
    // left signed in on the wall in the hall.
    if (!isOpenedHere && session.deviceKind !== 'wall') return;
    changeHere({ openedForId: undefined, faceKidId: undefined });
    void leaveForSure();
  };
  // The latest of it, for the moment the photos have come.
  const latestForget = useRef(forgetWhoIsHere);
  useEffect(() => {
    latestForget.current = forgetWhoIsHere;
  });
  // Due, and never cancelled: it runs when this goes away at the latest.
  const flushLeave = useRef<() => void>(undefined);
  useEffect(
    () => () => {
      flushLeave.current?.();
    },
    [],
  );
  useIdle(idleSeconds, () => {
    // The photos come over the page first; who was here leaves underneath them.
    // A sign-out already due is the same one.
    flushLeave.current = whenCovered(() => {
      latestForget.current();
    });
  });

  useEffect(() => {
    const current = client.getQueryData<Session>(qk.session.all());
    let seen: Seen = { personId: current?.personId, isParent: current?.role === 'parent' };
    return client.getQueryCache().subscribe((event) => {
      if (
        event.query.queryHash !== sessionKey ||
        event.type !== 'updated' ||
        event.action.type !== 'success'
      ) {
        return;
      }
      const session = event.action.data as Session | undefined;
      // The server's own answer, before the screen reads it as nobody: with
      // no PIN session in it, a sign-out on its way is over.
      if (session && session.kind !== 'pin') endLeaving(client);
      const was = seen;
      seen = { personId: session?.personId, isParent: session?.role === 'parent' };
      if (was.personId === seen.personId) return;
      const held = readHere();
      changeHere({ actingForId: undefined });
      if (seen.personId === undefined) {
        changeHere({ openedForId: undefined, faceKidId: undefined });
        const kid = held.faceKidId;
        if (kid !== undefined && was.isParent && session?.isLocked === true) {
          startFace(
            { personId: kid },
            {
              onSuccess: () => {
                changeHere({ openedForId: kid, faceKidId: kid });
              },
            },
          );
        }
      } else if (!seen.isParent && seen.personId !== held.faceKidId) {
        // A different kid, by their own PIN: nobody to put back.
        changeHere({ faceKidId: undefined });
      }
    });
  }, [client, startFace]);

  const isSettling = useIsSettling();
  const asking = here.asking;
  const person = asking ? family.people.find((each) => each.id === asking.id) : undefined;
  const veil = isSettling ? (
    // The new reader's answers are on their way: the board is not drawn as
    // empty boxes meanwhile. Under every dialog, so a pad stays on top.
    <Box
      aria-hidden
      pos="fixed"
      inset={0}
      bg="var(--mantine-color-body)"
      style={{ zIndex: 'calc(var(--mantine-z-index-app) + 1)' }}
    />
  ) : null;
  const refusal = (
    <Dialog
      opened={here.refusal !== undefined}
      onClose={() => {
        changeHere({ refusal: undefined });
      }}
      isAbove
      title="Can't sign in"
      centered
    >
      <Text>{here.refusal ?? ''}</Text>
      <Button
        onClick={() => {
          changeHere({ refusal: undefined });
        }}
      >
        Close
      </Button>
    </Dialog>
  );
  if (!asking || !person) {
    return (
      <>
        {veil}
        {refusal}
      </>
    );
  }
  return (
    <>
      {veil}
      {refusal}
      <PersonGate
        person={person}
        isOpen
        onClose={() => {
          changeHere({ asking: undefined });
          asking.after?.(undefined);
        }}
        onSignedIn={(signedIn) => {
          // Whoever typed their PIN took the screen on purpose: no kid to put back.
          changeHere({
            asking: undefined,
            openedForId: signedIn.personId,
            actingForId: undefined,
            faceKidId: undefined,
          });
          asking.after?.(
            signedIn.personId === undefined
              ? undefined
              : { forId: signedIn.personId, isParent: signedIn.role === 'parent' },
          );
        }}
      />
    </>
  );
}
