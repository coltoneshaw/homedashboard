import { Stack } from '@mantine/core';
import { useQueryClient } from '@tanstack/react-query';
import { useEffect, useRef, useState } from 'react';
import { api } from '@/lib/api';
import { holdParentAsk } from '@/lib/parentPin';
import { qk } from '@/lib/queryKeys';
import type { Session } from '@/lib/wire';
import { Button, Dialog, PinPad, Text } from '@/shared/ds';
import type { TryPin } from '@/lib/parentPin';
import { seenAs } from './useSession';

/**
A write only a parent may make, at work. When the server says a parent's
PIN would let one through, any module's write stops here: the pad asks for
a parent's PIN and `lib/api.ts` sends that one write again with it. Nobody
is signed in, and the PIN goes no further than the try it was typed for,
except at a bare screen, where the server signs that parent in on the write's
answer. Then who is here is asked again at once (the same read the server's
`session.signed_in` event makes), and when the reader changed, what was
fetched as nobody is fetched again, as a sign-in does. Nothing is drawn until
a write is waiting.
*/
export function ParentPinHost() {
  type Pad =
    | { step: 'closed' }
    | { step: 'asking'; tryPin: TryPin; sentence?: string; isBusy: boolean }
    | { step: 'stopped'; sentence: string };
  const [pad, setPad] = useState<Pad>({ step: 'closed' });
  const closing = useRef<() => void>(undefined);
  const client = useQueryClient();
  // Who was here when the pad came up.
  const readerBefore = useRef<number | undefined>(undefined);
  useEffect(() => {
    holdParentAsk(
      (tryPin) =>
        new Promise((resolve) => {
          readerBefore.current = client.getQueryData<Session>(qk.session.all())?.personId;
          closing.current = resolve;
          setPad({ step: 'asking', tryPin, isBusy: false });
        }),
    );
    return () => {
      holdParentAsk();
      closing.current?.();
      closing.current = undefined;
    };
  }, [client]);
  // Who is here now: a parent's PIN at a bare screen signs them in, and the
  // screen is theirs (`seenAs`); a PIN for one change leaves it as it was.
  const afterDone = async () => {
    const now = await api('GET /session');
    if (now.personId === readerBefore.current) client.setQueryData(qk.session.all(), now);
    else seenAs(client, now);
  };
  const close = () => {
    closing.current?.();
    closing.current = undefined;
    setPad({ step: 'closed' });
  };
  const send = async (tryPin: TryPin, pin: string) => {
    setPad({ step: 'asking', tryPin, isBusy: true });
    const tried = await tryPin(pin);
    if (tried.outcome === 'done') {
      close();
      void afterDone();
    } else if (tried.outcome === 'again') {
      setPad({ step: 'asking', tryPin, sentence: tried.sentence, isBusy: false });
    } else setPad({ step: 'stopped', sentence: tried.sentence });
  };
  return (
    <Dialog
      opened={pad.step !== 'closed'}
      onClose={() => {
        // A try that is out is answered first: it may let the write through.
        if (pad.step === 'asking' && pad.isBusy) return;
        close();
      }}
      isAbove
      title="A parent's PIN"
      centered
      size="lg"
    >
      {pad.step === 'asking' ? (
        <Stack pt="md">
          <PinPad
            isBusy={pad.isBusy}
            {...(pad.sentence !== undefined && { error: pad.sentence })}
            onComplete={(pin) => {
              if (pad.isBusy) return;
              void send(pad.tryPin, pin);
            }}
          />
        </Stack>
      ) : null}
      {pad.step === 'stopped' ? (
        <Stack gap="lg" align="center" pt="md">
          <Text tone="attention" kind="strong" role="alert">
            {pad.sentence}
          </Text>
          <Button kind="quiet" onClick={close}>
            Close
          </Button>
        </Stack>
      ) : null}
    </Dialog>
  );
}
