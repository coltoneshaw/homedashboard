import { Group, Modal, Stack } from '@mantine/core';
import { useRef, useState } from 'react';
import type { ModalProps as ModalProperties } from '@mantine/core';
import type { ReactNode } from 'react';
import { Button } from './Button';
import { Callout } from './Callout';
import { InDialogProvider } from './inDialog';
import { Text } from './Text';

type DialogProperties = Pick<
  ModalProperties,
  'opened' | 'onClose' | 'title' | 'size' | 'centered' | 'children'
>;

/**
A question or a small form over the page. It has a title that says what it
is asking, and closes on Escape, on the cross and on a press outside. For a
whole screen over the wall use a sheet (`defineSheet`); for a yes or no use
`ConfirmDialog`.
*/
export function Dialog(properties: DialogProperties) {
  return (
    <Modal
      {...properties}
      styles={{
        content: {
          display: 'flex',
          flexDirection: 'column',
          maxHeight: 'calc(100dvh - var(--mantine-spacing-xl))',
        },
        // The body holds still; what is in it scrolls, so a pinned foot has a place of its own.
        body: { flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column' },
      }}
    >
      <InDialogProvider value>
        <div
          style={{
            flex: 1,
            minHeight: 0,
            display: 'flex',
            flexDirection: 'column',
            overflowY: 'auto',
          }}
        >
          {properties.children}
        </div>
      </InDialogProvider>
    </Modal>
  );
}

interface ConfirmDialogProperties {
  opened: boolean;
  /**
  The question: "Remove Winnie?".
  */
  title: string;
  /**
  What saying yes means, in a sentence.
  */
  children: ReactNode;
  /**
  The word on the yes button: the verb in the title.
  */
  confirmLabel: string;
  /**
  The word on the no button.
  */
  cancelLabel?: string;
  /**
  danger when yes removes or revokes something.
  */
  kind?: 'primary' | 'danger';
  /**
  Does it. Return the request's promise and the question stays open until it
  resolves; on a refusal it stays open and says why. Returning nothing closes it.
  */
  onConfirm: () => unknown;
  onClose: () => void;
}

/**
Asks before doing something that cannot be taken back. No is first and
quiet, yes says the verb; either way it closes.
*/
export function ConfirmDialog({
  opened,
  title,
  children,
  confirmLabel,
  cancelLabel = 'Keep it',
  kind = 'danger',
  onConfirm,
  onClose,
}: ConfirmDialogProperties) {
  const [refusal, setRefusal] = useState<string>();
  // Set at once, so a second tap in the same breath sends nothing.
  const isSending = useRef(false);
  // A question put away while its request is out is not shown that request's refusal later.
  const asked = useRef(0);
  const close = () => {
    asked.current += 1;
    setRefusal(undefined);
    onClose();
  };
  const confirm = async () => {
    if (isSending.current) return;
    const sent: unknown = onConfirm();
    if (!(sent instanceof Promise)) {
      close();
      return;
    }
    setRefusal(undefined);
    isSending.current = true;
    const turn = asked.current;
    try {
      await sent;
      if (turn === asked.current) close();
    } catch (error: unknown) {
      if (turn === asked.current) {
        setRefusal(error instanceof Error ? error.message : 'That did not work.');
      }
    } finally {
      isSending.current = false;
    }
  };
  return (
    <Modal opened={opened} onClose={close} title={title}>
      <Stack gap="md">
        <Text>{children}</Text>
        {refusal ? (
          <Callout kind="error" title="That did not work">
            {refusal}
          </Callout>
        ) : null}
        <Group justify="flex-end">
          <Button kind="quiet" onClick={close}>
            {cancelLabel}
          </Button>
          <Button
            kind={kind}
            onClick={() => {
              void confirm();
            }}
          >
            {confirmLabel}
          </Button>
        </Group>
      </Stack>
    </Modal>
  );
}
