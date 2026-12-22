import { Stack } from '@mantine/core';
import type { Session } from '@/lib/wire';
import { Dialog, PinPad, Text } from '@/shared/ds';
import { useStartPin } from './useSession';

interface PersonGateProperties {
  /**
  Whose face opened the pad. Only this person's PIN opens it: anyone else's,
  a parent's included, is a wrong guess.
  */
  person: { id: number; name: string; hasPin: boolean };
  isOpen: boolean;
  /**
  Called when it is dismissed without a PIN being accepted.
  */
  onClose: () => void;
  /**
  Called with the server's answer once a PIN is accepted, in place of
  onClose.
  */
  onSignedIn: (session: Session) => void;
}

/**
The PIN pad for one person, opened by tapping their face. It sends the PIN
with the person's id, so a pad opened from Alex's face and given Jo's PIN
opens nothing and counts as a wrong guess. A refusal, including "no PIN set", is the server's sentence under the dots. A person with no PIN gets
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
                { pin, personId: person.id },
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
