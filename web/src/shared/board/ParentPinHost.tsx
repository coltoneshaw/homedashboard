import { Stack } from '@mantine/core';
import { useEffect, useRef, useState } from 'react';
import { holdParentAsk } from '@/lib/parentPin';
import { Button, Dialog, PinPad, Text } from '@/shared/ds';
import type { TryPin } from '@/lib/parentPin';

/**
A write only a parent may make, at work. When the server says a parent's
PIN would let one through, any module's write stops here: the pad asks for
a parent's PIN and `lib/api.ts` sends that one write again with it. Nobody
is signed in, and the PIN goes no further than the try it was typed for.
Nothing is drawn until a write is waiting.
*/
export function ParentPinHost() {
  type Pad =
    | { step: 'closed' }
    | { step: 'asking'; tryPin: TryPin; sentence?: string; isBusy: boolean }
    | { step: 'stopped'; sentence: string };
  const [pad, setPad] = useState<Pad>({ step: 'closed' });
  const closing = useRef<() => void>(undefined);
  useEffect(() => {
    holdParentAsk(
      (tryPin) =>
        new Promise((resolve) => {
          closing.current = resolve;
          setPad({ step: 'asking', tryPin, isBusy: false });
        }),
    );
    return () => {
      holdParentAsk();
      closing.current?.();
      closing.current = undefined;
    };
  }, []);
  const close = () => {
    closing.current?.();
    closing.current = undefined;
    setPad({ step: 'closed' });
  };
  const send = async (tryPin: TryPin, pin: string) => {
    setPad({ step: 'asking', tryPin, isBusy: true });
    const tried = await tryPin(pin);
    if (tried.outcome === 'done') close();
    else if (tried.outcome === 'again') {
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
      title="Parent's PIN"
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
