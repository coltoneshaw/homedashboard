import { Stack } from '@mantine/core';
import { Dialog, PinPad, Text } from '@/shared/ds';
import { useStartPin } from './useSession';

interface ParentGateProperties {
  /**
  What the parent is being let in to do: "arrange this page".
  */
  purpose: string;
  isOpen: boolean;
  /**
  Called when it is dismissed without a PIN being accepted.
  */
  onClose: () => void;
  /**
  Called once a parent's PIN has been accepted, in place of onClose.
  */
  onUnlocked: () => void;
}

/**
Asks for a parent's PIN, for the things on the wall only a grown-up
changes. Nobody says who they are first: a PIN belongs to one person, so
the PIN says it. A child's PIN is told it is not a parent's. The server is
what refuses anyone else; this is how a parent gets past it without leaving
the wall.
*/
export function ParentGate({ purpose, isOpen, onClose, onUnlocked }: ParentGateProperties) {
  const start = useStartPin();
  return (
    <Dialog
      opened={isOpen}
      onClose={() => {
        start.reset();
        onClose();
      }}
      title={`A parent's PIN, to ${purpose}`}
      centered
      size="lg"
    >
      <Stack gap="lg" align="center">
        <Text kind="strong">Tap your PIN</Text>
        <PinPad
          {...(start.error ? { error: start.error.message } : {})}
          onComplete={(pin) => {
            start.mutate(
              { pin, parentOnly: true },
              {
                onSuccess: () => {
                  start.reset();
                  onUnlocked();
                },
              },
            );
          }}
        />
      </Stack>
    </Dialog>
  );
}
