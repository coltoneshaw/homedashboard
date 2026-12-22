import { Box, Group } from '@mantine/core';
import type { ReactNode } from 'react';
import { Text } from '../base/Text';

interface ListRowProperties {
  /**
  The thing's name: "Groceries".
  */
  name: string;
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
}

/**
One line in a list tile: a name, a detail, a value at the right-hand end.
Put it inside a RowList.
*/
export function ListRow({ name, detail, value, children }: ListRowProperties) {
  return (
    <Box role="listitem">
      <Group justify="space-between" wrap="nowrap" gap="sm">
        <Text kind="strong" phone="itemName">
          {name}
        </Text>
        <Group gap="sm" wrap="nowrap">
          {detail ? (
            <Text size="sm" tone="quiet" visibleFrom="xs">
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
