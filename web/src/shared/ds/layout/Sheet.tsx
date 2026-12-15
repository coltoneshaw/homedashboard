// eslint-disable-next-line no-restricted-imports -- Sheet is the full-screen shell itself, built on the same part Dialog is; Dialog is the small one
import { Group, Modal } from '@mantine/core';
import type { ReactNode } from 'react';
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
  aside?: string;
  children: ReactNode;
}

/**
The full-screen version of a tile: tap a tile's expand button and its
subject takes the whole screen, with the wall's background, a big title
and a close button. What goes inside fills the height.
*/
export function Sheet({ isOpen, onClose, title, lead, aside, children }: SheetProperties) {
  return (
    <Modal
      opened={isOpen}
      onClose={onClose}
      fullScreen
      classNames={{
        content: pick(classes, 'content'),
        header: pick(classes, 'header'),
        body: pick(classes, 'body'),
      }}
      radius={0}
      padding="xl"
      closeButtonProps={{ 'aria-label': 'Close', size: 'xl' }}
      title={
        <Group gap="md" align="center">
          {lead}
          <Title order={1}>{title}</Title>
          {aside ? (
            <Text size="xl" tone="quiet">
              {aside}
            </Text>
          ) : null}
        </Group>
      }
    >
      {/* A sheet opened from a tile is not in that tile's place on the board. */}
      <TileFrameContext value={undefined}>{children}</TileFrameContext>
    </Modal>
  );
}
