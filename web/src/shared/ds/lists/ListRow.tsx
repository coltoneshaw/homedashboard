import { Box, Group, UnstyledButton } from '@mantine/core';
import { use } from 'react';
import type { ReactNode } from 'react';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import press from '../internal/press.module.css';
import { InListItem } from './inListItem';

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
  /**
  Opens the thing the row names. With it the name is a button.
  */
  onOpen?: () => void;
}

/**
One line in a list tile: a name, a detail, a value at the right-hand end.
Put it inside a RowList or a FitList.
*/
export function ListRow({ name, detail, value, children, onOpen }: ListRowProperties) {
  const isMarked = use(InListItem);
  return (
    <Box {...(isMarked ? {} : { role: 'listitem' })} miw={0}>
      <Group justify="space-between" wrap="nowrap" gap="sm">
        {onOpen ? (
          <UnstyledButton
            onClick={onOpen}
            aria-label={`Open ${name}`}
            className={pick(press, 'press')}
            miw={0}
            flex="1 1 0"
            ta="left"
          >
            <Text kind="strong" phone="itemName" truncate="end">
              {name}
            </Text>
          </UnstyledButton>
        ) : (
          <Text kind="strong" phone="itemName" truncate="end" miw={0} flex="1 1 0">
            {name}
          </Text>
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
