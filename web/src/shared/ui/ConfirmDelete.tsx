import { Button, Group, Modal, Stack, Text } from '@mantine/core';
import { type ReactNode, useState } from 'react';

interface ConfirmDeleteProperties {
  /**
  The button's text; "Delete" when left out.
  */
  label?: string;
  /**
  The question: "Delete Pillow fort?"
  */
  title: string;
  /**
  What will happen, and whether it can be undone.
  */
  message: ReactNode;
  /**
  True while the delete is running.
  */
  busy?: boolean;
  onConfirm: () => void;
}

/**
A delete button that asks first. Nothing in Admin is removed by one click.
*/
export function ConfirmDelete({
  label = 'Delete',
  title,
  message,
  busy = false,
  onConfirm,
}: ConfirmDeleteProperties) {
  const [asking, setAsking] = useState(false);
  const close = () => {
    setAsking(false);
  };
  return (
    <>
      <Button
        color="red"
        variant="light"
        size="xs"
        loading={busy}
        onClick={() => {
          setAsking(true);
        }}
      >
        {label}
      </Button>
      <Modal opened={asking} onClose={close} title={title} centered>
        <Stack>
          <Text>{message}</Text>
          <Group justify="flex-end">
            <Button variant="default" onClick={close}>
              Keep it
            </Button>
            <Button
              color="red"
              onClick={() => {
                close();
                onConfirm();
              }}
            >
              {label}
            </Button>
          </Group>
        </Stack>
      </Modal>
    </>
  );
}
