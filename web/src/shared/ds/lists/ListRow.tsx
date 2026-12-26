import { Box, Group, Stack } from '@mantine/core';
import { use } from 'react';
import type { ReactNode } from 'react';
import { PressRow } from '../base/PressRow';
import { Text } from '../base/Text';
import { InListItem } from './inListItem';

interface ListRowProperties {
  /**
  The thing's name: "Groceries".
  */
  name: string;
  /**
  Drawn before the name: a face, a mark, a time.
  */
  lead?: ReactNode;
  /**
  Quiet words under the name: "by Friday".
  */
  secondLine?: string;
  /**
  Quiet words beside the value; hidden on the narrowest screens.
  */
  detail?: string;
  /**
  What sits at the far end of the row: a number, a pill.
  */
  value?: ReactNode;
  /**
  Something drawn under the row, across its width: a bar.
  */
  children?: ReactNode;
  /**
  Opens the thing the row names. With it the name is a button.
  */
  onOpen?: () => void;
  /**
  How big the name is on a phone. `item` (the default) is the larger item-name
  size; `regular` keeps body text, for a tile that fits many rows.
  */
  nameSize?: 'item' | 'regular';
}

/**
One line in a list tile: a name, a detail, a value at the right-hand end.
Put it inside a RowList or a FitList.
*/
export function ListRow({
  name,
  lead,
  secondLine,
  detail,
  value,
  children,
  onOpen,
  nameSize = 'item',
}: ListRowProperties) {
  const isMarked = use(InListItem);
  return (
    <Box {...(isMarked ? {} : { role: 'listitem' })} miw={0}>
      <Group justify="space-between" wrap="nowrap" gap="sm">
        {lead}
        {onOpen ? (
          <PressRow onClick={onOpen} aria-label={`Open ${name}`} miw={0} flex="1 1 0" ta="left">
            <Named name={name} secondLine={secondLine} nameSize={nameSize} />
          </PressRow>
        ) : (
          <Box miw={0} flex="1 1 0">
            <Named name={name} secondLine={secondLine} nameSize={nameSize} />
          </Box>
        )}
        <Group gap="sm" wrap="nowrap" flex="0 0 auto" maw="60%">
          {detail ? (
            <Text size="sm" tone="quiet" visibleFrom="xs" truncate="end">
              {detail}
            </Text>
          ) : null}
          {value}
        </Group>
      </Group>
      {children}
    </Box>
  );
}

function Named({
  name,
  secondLine,
  nameSize,
}: {
  name: string;
  secondLine?: string | undefined;
  nameSize: 'item' | 'regular';
}) {
  return (
    <Stack gap={0} miw={0}>
      <Text
        kind="strong"
        {...(nameSize === 'item' && { phone: 'itemName' as const })}
        truncate="end"
        title={name}
      >
        {name}
      </Text>
      {secondLine ? (
        <Text size="sm" tone="quiet" truncate="end" title={secondLine}>
          {secondLine}
        </Text>
      ) : null}
    </Stack>
  );
}
