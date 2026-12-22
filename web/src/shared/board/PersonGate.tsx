import { Stack } from '@mantine/core';
import type { Session } from '@/lib/wire';
import { Dialog, PinPad, Text } from '@/shared/ds';
import { useStartPin } from './useSession';

interface PersonGateProperties {
  /**
  Whose face opened the pad. It names the pad and nothing else: the PIN says
  who is signed in.
  */
  person: { id: number; name: string; hasPin: boolean };
  isOpen: boolean;
  /**
  Called when it is dismissed without a PIN being accepted.
  */
  onClose: () => void;
  /**
  Called with the server's answer once a PIN is accepted, in place of
  onClose. Who is here is the answer's person, whoever's face it was.
  */
  onSignedIn: (session: Session) => void;
}

/**
The PIN pad for one person, opened by tapping their face. It sends only the
PIN, so a pad opened from Alex's face and given Jo's PIN signs Jo in. A
refusal is the server's sentence under the dots. A person with no PIN gets
no pad, and is told what would let them in.
*/
export function PersonGate({ person, isOpen, onClose, onSignedIn }: PersonGateProperties) {
  const start = useStartPin();
  return (
    <Dialog
      opened={isOpen}
      onClose={() => {
        start.reset();
        onClose();
      }}
      title={`${person.name}'s PIN`}
      centered
      size="lg"
    >
      {person.hasPin ? (
        <Stack gap="lg" align="center">
          <Text kind="strong">Tap your PIN</Text>
          <PinPad
            {...(start.error ? { error: start.error.message } : {})}
            onComplete={(pin) => {
              start.mutate(
                { pin },
                {
                  onSuccess: (session) => {
                    start.reset();
                    onSignedIn(session);
                  },
                },
              );
            }}
          />
        </Stack>
      ) : (
        <Text>{`${person.name} has no PIN. On this screen you need one. A parent can set it in Admin.`}</Text>
      )}
    </Dialog>
  );
}
