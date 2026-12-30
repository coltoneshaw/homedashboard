import { Group, Modal, Stack } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { useRef, useState } from 'react';
import type { ModalProps as ModalProperties } from '@mantine/core';
import type { ReactNode } from 'react';
import { popOutWide } from '../theme/tokens';
import { CLOSE_LABEL } from '../theme/touchClasses';
import { Button } from './Button';
import { FailCallout } from './FailCallout';
import { useIsAboveDialogOpen, useAnnounceAbove } from './aboveDialogs';
import { InDialogProvider } from './inDialog';
import { Text } from './Text';

/**
The layer a dialog that the platform opens by itself sits on: a PIN pad over
whatever asked for it. Above every other dialog and sheet, below notifications.
*/
const ABOVE_DIALOGS = 350;

type DialogProperties = Pick<
  ModalProperties,
  'opened' | 'onClose' | 'title' | 'size' | 'centered' | 'children'
> & {
  /**
  Stacks above every other dialog and sheet. Only for what the platform opens
  on its own over another dialog, such as a parent's PIN pad; the dialog
  beneath keeps its place and comes back when this closes.
  */
  isAbove?: boolean;
  /**
  A list over the page that is only as big as the list: on the wall about a
  third of the width, on a phone it rises from the bottom only as high as it
  needs. The title is at heading size and the cross at touch size. Set by
  `PopOut`, the part a list over the page uses.
  */
  isPopOut?: boolean;
  /**
  A person's color as the head of a pop-out: their own list.
  */
  headColor?: string | undefined;
};

const PHONE = '(max-width: 48em)';

// A pop-out slides up from the bottom of a phone and sits in the middle of a
// wall, at a third of its width.
function popOutSize(isPhone: boolean) {
  return isPhone
    ? { size: '100%', centered: false, transitionProps: { transition: 'slide-up' as const } }
    : { size: popOutWide, centered: true };
}

/**
A question or a small form over the page. It has a title that says what it
is asking, and closes on Escape, on the cross and on a press outside. For a
whole screen over the wall use a sheet (`defineSheet`); for a yes or no use
`ConfirmDialog`.
*/
export function Dialog({
  isAbove = false,
  isPopOut = false,
  headColor,
  ...properties
}: DialogProperties) {
  useAnnounceAbove(isAbove && properties.opened);
  const isCovered = useIsAboveDialogOpen() && !isAbove;
  const isPhone = useMediaQuery(PHONE, false, { getInitialValueInEffect: false });
  const popOut = isPopOut ? popOutSize(isPhone) : {};
  return (
    <Modal
      {...properties}
      {...popOut}
      {...(isAbove && { zIndex: ABOVE_DIALOGS })}
      {...(isPopOut && { closeButtonProps: { size: 'xl', 'aria-label': CLOSE_LABEL } })}
      closeOnEscape={!isCovered}
      styles={{
        ...(isPopOut &&
          isPhone && {
            inner: { alignItems: 'flex-end', padding: 0 },
          }),
        header: {
          // The body scrolls, never the head: a long title keeps its padding.
          flexShrink: 0,
          ...(isPopOut && { alignItems: 'center', paddingBlock: 'var(--mantine-spacing-md)' }),
          ...(headColor && {
            background: headColor,
            color: 'var(--wall-on-fill)',
            marginBottom: 'var(--mantine-spacing-md)',
          }),
        },
        ...(isPopOut && {
          title: {
            flex: 1,
            fontFamily: 'var(--mantine-font-family-headings)',
            fontSize: 'var(--mantine-h3-font-size)',
            fontWeight: 'var(--mantine-heading-font-weight)',
            lineHeight: 1.15,
          },
        }),
        ...(headColor && { close: { color: 'var(--wall-on-fill)' } }),
        content: {
          display: 'flex',
          flexDirection: 'column',
          maxHeight: isPopOut && isPhone ? '85dvh' : 'calc(100dvh - var(--mantine-spacing-xl))',
          ...(isPopOut && isPhone && { borderBottomLeftRadius: 0, borderBottomRightRadius: 0 }),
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
  const inFlight = useRef(false);
  // A question put away while its request is out is not shown that request's refusal later.
  const asked = useRef(0);
  const close = () => {
    asked.current += 1;
    setRefusal(undefined);
    onClose();
  };
  const confirm = async () => {
    if (inFlight.current) return;
    const sent: unknown = onConfirm();
    if (!(sent instanceof Promise)) {
      close();
      return;
    }
    setRefusal(undefined);
    inFlight.current = true;
    const turn = asked.current;
    try {
      await sent;
      if (turn === asked.current) close();
    } catch (error: unknown) {
      if (turn === asked.current) {
        setRefusal(error instanceof Error ? error.message : 'That did not work.');
      }
    } finally {
      inFlight.current = false;
    }
  };
  return (
    <Modal opened={opened} onClose={close} title={title}>
      <Stack gap="md">
        <Text>{children}</Text>
        <FailCallout error={refusal} />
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
