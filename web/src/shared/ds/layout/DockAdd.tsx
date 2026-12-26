import { Popover, Stack, UnstyledButton } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { IconPlus } from '@tabler/icons-react';
import { useState } from 'react';
import { BottomSheet } from '../base/BottomSheet';
import { Button } from '../base/Button';
import { Icon } from '../base/Icon';
import type { IconPicture } from '../base/Icon';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import classes from './Dock.module.css';

/**
One entry in the dock's Add list: what it says and what picking it does.
*/
export interface DockAdd {
  id: string;
  label: string;
  icon: IconPicture;
  onPick: () => void;
}

/**
The dock's Add: an item the size of the others that opens the list of
things to add. On a wall the list opens above it; under 600 pixels wide (37.5em) it is a
bottom sheet with bigger rows. Picking one closes the list first.
*/
export function DockAddButton({
  adds,
  isQuiet,
}: {
  adds: readonly DockAdd[];
  /**
  The other items have lost their words: Add loses its too.
  */
  isQuiet: boolean;
}) {
  const [isOpen, setIsOpen] = useState(false);
  const isPhone = useMediaQuery('(max-width: 37.49em)', false, { getInitialValueInEffect: false });
  const list = (
    <Stack gap={isPhone ? 'sm' : 'xs'}>
      {adds.map((entry) => (
        <Button
          key={entry.id}
          kind="quiet"
          size={isPhone ? 'lg' : 'md'}
          justify="start"
          fullWidth
          leftSection={<Icon of={entry.icon} />}
          onClick={() => {
            setIsOpen(false);
            entry.onPick();
          }}
        >
          {entry.label}
        </Button>
      ))}
    </Stack>
  );
  const face = (
    <UnstyledButton
      aria-label="Add new"
      aria-expanded={isOpen}
      className={pick(classes, 'item')}
      onClick={() => {
        setIsOpen((was) => !was);
      }}
    >
      <Stack gap={0} align="center">
        <Icon of={IconPlus} className={pick(classes, 'icon')} />
        {isQuiet ? null : (
          <Text size="sm" kind="strong" inherit={false} className={pick(classes, 'label')}>
            Add
          </Text>
        )}
      </Stack>
    </UnstyledButton>
  );
  const close = () => {
    setIsOpen(false);
  };
  if (isPhone) {
    return (
      <>
        {face}
        <BottomSheet opened={isOpen} onClose={close} title="Add">
          {list}
        </BottomSheet>
      </>
    );
  }
  return (
    <Popover position="top" shadow="md" withinPortal opened={isOpen} onClose={close}>
      <Popover.Target>{face}</Popover.Target>
      <Popover.Dropdown className={pick(classes, 'moreList')} aria-label="Add">
        {list}
      </Popover.Dropdown>
    </Popover>
  );
}
