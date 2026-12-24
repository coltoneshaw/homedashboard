import { Stack } from '@mantine/core';
import { useEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { ApiError } from '@/lib/api';
import { Dialog, everyday, Text, ThemedMantine } from '@/shared/ds';
import { PinAsk } from './PinAsk';
import { useFamily } from './useFamily';
import { forgetWhatTheyWereSent, useSession, useStartPin } from './useSession';
import { useLeave } from './useScreenLock';

interface KidGateProperties {
  /**
  The kid whose PIN opens what is inside.
  */
  personId: number;
  /**
  Called when the ask is dismissed without the right PIN: the page goes back.
  */
  onClose: () => void;
  /**
  Drawn behind the ask while it is open: the page's frame with none of the
  kid's data in it, so the ask sits over a dimmed page, not a blank one.
  */
  backdrop?: ReactNode;
  /**
  What is held back until the kid's own PIN is right. It is not drawn, so it
  asks the server for nothing, until then.
  */
  children: ReactNode;
  /**
  What the PIN opens, as it follows "to open": "your money".
  */
  purpose?: string;
}

const NO_PIN_SET = 409;

/**
Holds a kid's own page shut at a wall nobody is signed in to, until that kid
taps their own PIN. Nothing inside is drawn or fetched before it is right.
Anyone signed in as a person (a parent by PIN or the household sign-in, a kid
on their phone or after their PIN) is not asked: the server decides what each
of them is sent, a parent any kid's and a kid only their own, and what it
refuses is drawn in its words. When the kid's PIN ends, or the page is left, what was
fetched for them is dropped and the PIN session is ended, so the next person
at the wall is not shown it.
*/
export function KidGate({
  personId,
  onClose,
  backdrop,
  children,
  purpose = 'this page',
}: KidGateProperties) {
  const client = useQueryClient();
  const session = useSession();
  const { people } = useFamily();
  const start = useStartPin();
  const [refusal, setRefusal] = useState<Error>();
  const leave = useLeave();
  const kid = people.find((person) => person.id === personId);

  const who = session.data;
  const isTheKid = who?.role === 'kid' && who.personId === personId;
  const isParentOnPhone = who?.kind === 'sso' && who.canAdmin;
  // Who may read what is the server's; the gate asks only a wall that is nobody.
  const isOpen = who?.personId !== undefined || isParentOnPhone;

  // Only a PIN tapped here is ended here: a kid on their own phone stays in.
  const tappedHere = useRef(false);
  const openBefore = useRef(false);
  const isSignedInHere = who?.kind === 'pin' && isTheKid;
  useEffect(() => {
    if (!isOpen && openBefore.current) forgetWhatTheyWereSent(client);
    openBefore.current = isOpen;
  }, [client, isOpen]);
  useEffect(
    () => () => {
      if (tappedHere.current) void leave().then(undefined, () => undefined);
    },
    // Leaving runs once, when the page goes away.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [],
  );
  useEffect(() => {
    if (isSignedInHere) tappedHere.current = true;
  }, [isSignedInHere]);

  if (isOpen) return <>{children}</>;
  if (session.isPending) return null;

  const hasNoPin = refusal instanceof ApiError && refusal.status === NO_PIN_SET;
  // The ask draws before any board does, so it brings its own Mantine provider.
  return (
    <ThemedMantine surface={everyday}>
      {backdrop}
      <Dialog
        isAbove
        opened
        onClose={() => {
          start.reset();
          setRefusal(undefined);
          onClose();
        }}
        title={kid ? `${kid.name}'s PIN` : 'Your PIN'}
        centered
        size="lg"
      >
        <Stack gap="lg" align="center">
          {hasNoPin ? (
            <Text kind="strong">{`${kid ? kid.name : 'This person'} has no PIN yet. Ask a parent to set one in Admin.`}</Text>
          ) : (
            <>
              <Text kind="strong">{`Tap your PIN to open ${purpose}`}</Text>
              <PinAsk start={start} who={{ personId }} onRefused={setRefusal} />
            </>
          )}
        </Stack>
      </Dialog>
    </ThemedMantine>
  );
}
