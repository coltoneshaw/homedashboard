import { Group } from '@mantine/core';
import type { ReactNode } from 'react';
import { Dialog } from '../base/Dialog';
import { PersonHead } from '../people/PersonHead';
import { TileFrameContext } from './tileFrame';

/**
Whose list a pop-out is: their face and color head it, with what is left today.
*/
interface PopOutPerson {
  name: string;
  color: string;
  /**
  How many of today's are left, and of how many.
  */
  left: number;
  total: number;
  /**
  Their stars this week, when the list earns stars.
  */
  stars?: number | undefined;
}

interface PopOutProperties {
  isOpen: boolean;
  onClose: () => void;
  /**
  What the list is: "Up for grabs", "Fi's day".
  */
  title: string;
  /**
  A small face or icon before a plain title.
  */
  lead?: ReactNode;
  /**
  Buttons after a plain title: the + to add one.
  */
  actions?: ReactNode;
  /**
  A person's own list: their head in the person's color in place of the plain title.
  */
  person?: PopOutPerson | undefined;
  children: ReactNode;
}

/**
A list over the page, only as big as its rows: about a third of the wall, and
on a phone it rises from the bottom only as high as it needs. A person's list
has their head (color, face, name, what is left today and the day's bar);
anything else has a plain title. The cross is at touch size.
*/
export function PopOut({
  isOpen,
  onClose,
  title,
  lead,
  actions,
  person,
  children,
}: PopOutProperties) {
  return (
    <Dialog
      opened={isOpen}
      onClose={onClose}
      isPopOut
      headColor={person?.color}
      title={
        person ? (
          <PersonHead {...person} title={title} />
        ) : (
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
}
