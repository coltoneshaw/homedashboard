import { ActionIcon, Badge, Box, Group, Paper, Stack, Text } from '@mantine/core';
import { IconMinus, IconPlus } from '@tabler/icons-react';
import { Notice } from '../layout/Notice';
import { Tile } from '../layout/Tile';
import { StockAdder } from './StockAdder';

interface StockItem {
  id: string;
  name: string;
  /**
  How many are in the house.
  */
  count: number;
}

interface StockListProperties {
  /**
  The tile's label. "Meals in stock" unless the list is one place, such as "Freezer".
  */
  label?: string;
  hint?: string;
  items: readonly StockItem[];
  /**
  Takes one out. Without it the list is only for reading.
  */
  onUse?: (id: string) => void;
  /**
  Counts one more of something already listed.
  */
  onMore?: (id: string) => void;
  /**
  Adds something by name. With it, the list offers to add one.
  */
  onAdd?: (name: string) => void;
  /**
  Opens the full inventory.
  */
  onOpen?: () => void;
}

/**
What is already in the house, such as a frozen lasagna: each thing and how
many are left. Things here can be picked for a dinner, taken out or counted
up with one tap, and added to by name.
*/
export function StockList({
  label = 'Meals in stock',
  hint,
  items,
  onUse,
  onMore,
  onAdd,
  onOpen,
}: StockListProperties) {
  return (
    <Tile label={label} {...(hint ? { hint } : {})} {...(onOpen ? { onOpen } : {})}>
      {items.length === 0 ? (
        <Notice kind="empty" title="Nothing here" />
      ) : (
        <Stack gap="xs">
          {items.map((item) => (
            <Paper key={item.id} variant="lane" radius="sm" px="sm" py="xs">
              <Group gap="sm" wrap="nowrap">
                <Text fw={700} flex={1} truncate>
                  {item.name}
                </Text>
                <Badge variant="default">{`${item.count} left`}</Badge>
                {onUse ? (
                  <ActionIcon
                    variant="default"
                    aria-label={`Use one ${item.name}`}
                    onClick={() => {
                      onUse(item.id);
                    }}
                  >
                    <IconMinus aria-hidden />
                  </ActionIcon>
                ) : null}
                {onMore ? (
                  <ActionIcon
                    variant="default"
                    aria-label={`One more ${item.name}`}
                    onClick={() => {
                      onMore(item.id);
                    }}
                  >
                    <IconPlus aria-hidden />
                  </ActionIcon>
                ) : null}
              </Group>
            </Paper>
          ))}
        </Stack>
      )}
      {onAdd ? (
        <Box mt="auto">
          <StockAdder onAdd={onAdd} />
        </Box>
      ) : null}
    </Tile>
  );
}
