// eslint-disable-next-line no-restricted-imports -- Sheet is the full-screen shell itself, built on the same part Dialog is; Dialog is the small one
import { Group, Modal } from '@mantine/core';
import { useWindowEvent } from '@mantine/hooks';
import { useId } from 'react';
import type { ReactNode } from 'react';
import { Dialog } from '../base/Dialog';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { pick } from '../internal/pick';
import { TileFrameContext } from './tileFrame';
import classes from './Sheet.module.css';

interface SheetProperties {
  isOpen: boolean;
  onClose: () => void;
  title: string;
  /**
  Something before the title, such as the face of whoever owns it.
  */
  lead?: ReactNode;
  /**
  A quiet word after the title: "Tonight", "December".
  */
  aside?: string | undefined;
  /**
  Buttons in the header, after the title and before the close button:
  Arrange, for a sheet that holds a board.
  */
  actions?: ReactNode;
  /**
  Opens as a pop-out over the page, the size of a person's to-dos, instead of
  taking the whole screen: for a list the family ticks and closes.
  */
  isPopOut?: boolean;
  /**
  A pop-out's head in place of the title: a person's face, name and day.
  */
  head?: ReactNode;
  /**
  The person's color behind a pop-out's head.
  */
  headColor?: string | undefined;
  children: ReactNode;
}

/**
What Escape is meant for: the nearest dialog or open dropdown around where
it was pressed, or none when it was pressed outside every one.
*/
function layerOf(event: KeyboardEvent): Element | undefined {
  return event
    .composedPath()
    .find(
      (target): target is Element =>
        target instanceof Element &&
        target.matches('[data-mantine-escape-popover], [aria-modal="true"]'),
    );
}

/**
The full-screen version of a tile: tap a tile's expand button and its
subject takes the whole screen, with the wall's background, a big title
and a close button. What goes inside fills the height, as a column: a part
that takes `flex: 1` (a fitted board) has the sheet's height to share out.

A dialog opened from inside the sheet (a board's gallery, a tile's editor)
sits over it, and Escape closes only that dialog: the sheet closes on
Escape only when it is the one in front.
*/
export function Sheet({
  isOpen,
  onClose,
  title,
  lead,
  aside,
  actions,
  isPopOut = false,
  head,
  headColor,
  children,
}: SheetProperties) {
  if (isPopOut)
    return (
      <Dialog
        opened={isOpen}
        onClose={onClose}
        isPopOut
        headColor={headColor}
        title={
          head ?? (
            <Group gap="sm" align="center" wrap="nowrap">
              {lead}
              <span>{title}</span>
              {actions}
            </Group>
          )
        }
      >
        <TileFrameContext value={undefined}>{children}</TileFrameContext>
      </Dialog>
    );
  return <FullSheet {...{ isOpen, onClose, title, lead, aside, actions, children }} />;
}

/**
The sheet that takes the whole screen.
*/
function FullSheet({ isOpen, onClose, title, lead, aside, actions, children }: SheetProperties) {
  const id = useId();
  useWindowEvent(
    'keydown',
    (event) => {
      if (!isOpen || event.key !== 'Escape' || event.isComposing) return;
      const layer = layerOf(event);
      const isMine = layer?.getAttribute('aria-labelledby') === `${id}-title`;
      const isAlone = document.querySelectorAll('[aria-modal="true"]').length <= 1;
      if (isMine || (layer === undefined && isAlone)) onClose();
    },
    { capture: true },
  );
  return (
    <Modal.Root
      id={id}
      opened={isOpen}
      onClose={onClose}
      // Escape is the handler's above: Mantine's would close the sheet with the dialog over it.
      closeOnEscape={false}
      fullScreen
      classNames={{
        content: pick(classes, 'content'),
        header: pick(classes, 'header'),
        body: pick(classes, 'body'),
      }}
      radius={0}
      padding="xl"
    >
      <Modal.Overlay />
      <Modal.Content>
        <Modal.Header>
          {/* The dialog is named by its header; the one heading in it is the Title inside, not the h2 Modal.Title would draw around it. */}
          <Modal.Title component="div">
            <Group gap="md" align="center">
              {lead}
              <Title order={1} phone="pageTitle" lineClamp={2}>
                {title}
              </Title>
              {aside ? (
                <Text size="xl" tone="quiet">
                  {aside}
                </Text>
              ) : null}
            </Group>
          </Modal.Title>
          <Group gap="sm" wrap="nowrap" ml="auto">
            {actions}
            <Modal.CloseButton aria-label="Close" size="xl" />
          </Group>
        </Modal.Header>
        <Modal.Body>
          {/* A sheet opened from a tile is not in that tile's place on the board. */}
          <TileFrameContext value={undefined}>{children}</TileFrameContext>
        </Modal.Body>
      </Modal.Content>
    </Modal.Root>
  );
}
