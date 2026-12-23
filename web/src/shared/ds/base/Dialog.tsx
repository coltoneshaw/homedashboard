import { Group, Modal, Stack } from '@mantine/core';
import type { ModalProps as ModalProperties } from '@mantine/core';
import type { ReactNode } from 'react';
import { Button } from './Button';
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
  onConfirm: () => void;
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
  return (
    <Modal opened={opened} onClose={onClose} title={title}>
      <Stack gap="md">
        <Text>{children}</Text>
        <Group justify="flex-end">
          <Button kind="quiet" onClick={onClose}>
            {cancelLabel}
          </Button>
          <Button
            kind={kind}
            onClick={() => {
              onConfirm();
              onClose();
            }}
          >
            {confirmLabel}
          </Button>
        </Group>
      </Stack>
    </Modal>
  );
}
