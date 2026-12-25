import { Flex } from '@mantine/core';
import { IconPlus } from '@tabler/icons-react';
import { useState } from 'react';
import { OffBoard, useFamily, useShouldShowParentButtons } from '@/shared/board';
import { Button, Icon } from '@/shared/ds';
import { AddWorkoutDialog } from './AddWorkoutDialog';

/**
Add lift and Add run for a parent's tile, where parent buttons show: for a
parent, and at a bare wall, where the save asks for a parent's PIN. Stacked,
one above the other, when they sit beside a list and must stay narrow.
*/
export function AddButtons({
  personId,
  isStacked = false,
}: {
  personId: number;
  isStacked?: boolean;
}) {
  const isShown = useShouldShowParentButtons();
  const who = useFamily().people.find((person) => person.id === personId);
  const [kind, setKind] = useState<'lift' | 'run' | undefined>();
  if (!isShown || !who) return null;
  return (
    <Flex gap="sm" mt="auto" direction={isStacked ? 'column' : 'row'} wrap="wrap">
      <Button
        kind="soft"
        leftSection={<Icon of={IconPlus} size="sm" />}
        onClick={() => {
          setKind('lift');
        }}
      >
        Add lift
      </Button>
      <Button
        kind="soft"
        leftSection={<Icon of={IconPlus} size="sm" />}
        onClick={() => {
          setKind('run');
        }}
      >
        Add run
      </Button>
      <OffBoard>
        <AddWorkoutDialog
          key={kind ?? 'closed'}
          personId={personId}
          name={who.name}
          kind={kind ?? 'lift'}
          isOpen={kind !== undefined}
          onClose={() => {
            setKind(undefined);
          }}
        />
      </OffBoard>
    </Flex>
  );
}
