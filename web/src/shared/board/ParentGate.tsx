import { Button, Modal, Stack, Text } from '@mantine/core';
import { useState } from 'react';
import { FacePicker, PinPad } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useParentsWithPin, useStartPin } from './useSession';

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
Asks which parent is there, then for their PIN. For the things on the wall
only a grown-up changes. The server is what refuses anyone else; this is how
a parent gets past it without leaving the wall.
*/
export function ParentGate({ purpose, isOpen, onClose, onUnlocked }: ParentGateProperties) {
  const [personId, setPersonId] = useState<number>();
  const parents = useParentsWithPin(isOpen);
  const start = useStartPin();
  const forget = () => {
    setPersonId(undefined);
    start.reset();
  };
  const close = () => {
    forget();
    onClose();
  };
  return (
    <Modal
      opened={isOpen}
      onClose={close}
      title={`A parent's PIN, to ${purpose}`}
      centered
      size="lg"
    >
      <QueryState query={parents} errorTitle="Could not ask who is here">
        {(people) => {
          const person = people.find((each) => each.id === personId);
          if (people.length === 0) {
            return (
              <Text>No parent has a PIN yet. Set one in Admin, under People, from a laptop.</Text>
            );
          }
          if (!person) {
            return (
              <Stack gap="lg" align="center">
                <Text fw={700}>Who is there?</Text>
                <FacePicker people={people} onPick={setPersonId} />
              </Stack>
            );
          }
          return (
            <Stack gap="lg" align="center">
              <Text fw={700}>{`${person.name}, tap your PIN`}</Text>
              <PinPad
                {...(start.error ? { error: start.error.message } : {})}
                onComplete={(pin) => {
                  start.mutate(
                    { personId: person.id, pin },
                    {
                      onSuccess: () => {
                        forget();
                        onUnlocked();
                      },
                    },
                  );
                }}
              />
              {people.length > 1 ? (
                <Button
                  variant="subtle"
                  onClick={() => {
                    setPersonId(undefined);
                    start.reset();
                  }}
                >
                  Someone else
                </Button>
              ) : null}
            </Stack>
          );
        }}
      </QueryState>
    </Modal>
  );
}
