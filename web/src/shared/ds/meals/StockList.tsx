import { Group, Stack } from '@mantine/core';
import { IconMinus, IconPlus } from '@tabler/icons-react';
import { Badge } from '../base/Badge';
import { IconButton } from '../base/IconButton';
import { Panel } from '../base/Panel';
import { Text } from '../base/Text';
import { Notice } from '../layout/Notice';
import { pick } from '../internal/pick';
import { MoreLine } from '../layout/MoreLine';
import { useFitting } from '../layout/useFitting';
import { Tile } from '../layout/Tile';
import classes from '../layout/fit.module.css';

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
  Opens adding a meal we have. With it, the tile's head has a "+".
  */
  onAdd?: () => void;
  /**
  Opens the full inventory.
  */
  onOpen?: () => void;
  /**
  The list scrolls inside its tile and shows every row, for the screen that is the list's own.
  */
  isScrolling?: boolean;
  /**
  The tile grows with its rows and shows every one, for a screen that scrolls as a whole (a phone).
  */
  isGrowing?: boolean;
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
  isScrolling = false,
  isGrowing = false,
}: StockListProperties) {
  const { ref, shown } = useFitting<HTMLDivElement>(
    1,
    items.map((item) => `${item.id}${item.count}`).join('|'),
  );
  const count = isScrolling || isGrowing ? items.length : (shown ?? items.length);
  return (
    <Tile
      label={label}
      isGrowing={isGrowing}
      {...(hint ? { hint } : {})}
      {...(onOpen ? { onOpen } : {})}
      {...(onAdd
        ? {
            actions: (
              <IconButton kind="soft" label="Add a meal we have" icon={IconPlus} onClick={onAdd} />
            ),
          }
        : {})}
    >
      {items.length === 0 ? (
        <Notice kind="empty" title="Nothing here" />
      ) : (
        <Stack
          gap="xs"
          ref={ref}
          {...(isGrowing ? {} : { className: pick(classes, isScrolling ? 'scroll' : 'room') })}
        >
          {items.slice(0, count).map((item) => (
            <Panel key={item.id} kind="lane" radius="sm" px="sm" py="xs">
              <Group gap="sm" wrap="nowrap">
                <Text kind="strong" flex={1} miw={0}>
                  {item.name}
                </Text>
                <Badge tone="plain">{`${item.count} left`}</Badge>
                {onUse ? (
                  <IconButton
                    kind="quiet"
                    label={`Use one ${item.name}`}
                    onClick={() => {
                      onUse(item.id);
                    }}
                    icon={IconMinus}
                  />
                ) : null}
                {onMore ? (
                  <IconButton
                    kind="quiet"
                    label={`One more ${item.name}`}
                    onClick={() => {
                      onMore(item.id);
                    }}
                    icon={IconPlus}
                  />
                ) : null}
              </Group>
            </Panel>
          ))}
          {count < items.length ? (
            <MoreLine count={items.length - count} {...(onOpen ? { onOpen } : {})} />
          ) : null}
        </Stack>
      )}
    </Tile>
  );
}
