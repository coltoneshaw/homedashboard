import { Group, SimpleGrid } from '@mantine/core';
import { IconPlus, IconSend } from '@tabler/icons-react';
import { Badge } from '../base/Badge';
import { IconButton } from '../base/IconButton';
import { Button } from '../base/Button';
import { Tile } from '../layout/Tile';
import { pick } from '../internal/pick';
import { MoreLine } from '../layout/MoreLine';
import { useFitting } from '../layout/useFitting';
import { Notice } from '../layout/Notice';
import { TickRow } from '../tasks/TickRow';
import classes from '../layout/fit.module.css';

interface GroceryItem {
  id: string;
  name: string;
  /**
  "2 packs", or which meal it is for.
  */
  detail?: string;
  /**
  Where it usually comes from, shown as a pill: "Costco".
  */
  store?: string;
  isGot: boolean;
}

interface GroceryListProperties {
  items: readonly GroceryItem[];
  onToggle: (id: string, isGot: boolean) => void;
  /**
  Opens adding an item.
  */
  onAdd?: () => void;
  /**
  Sends the list to a phone.
  */
  onSend?: () => void;
  /**
  Where the rest of the list is, for a list that does not fit: the "+N more" line leads there.
  */
  onOpen?: () => void;
  /**
  The list scrolls inside its tile and shows every row, for the screen that is the list's own.
  */
  isScrolling?: boolean;
}

/**
The grocery list as one list. Each thing carries a pill for the store it
usually comes from, and says which meal it is for. Tapping a row ticks it off.
*/
export function GroceryList({
  items,
  onToggle,
  onAdd,
  onSend,
  onOpen,
  isScrolling = false,
}: GroceryListProperties) {
  const left = items.filter((item) => !item.isGot).length;
  const { ref, shown } = useFitting<HTMLDivElement>(1, items.map((item) => item.id).join('|'));
  const count = isScrolling ? items.length : (shown ?? items.length);
  // Always in the header, so they are in view whatever the tile's height.
  const actions = (
    <Group gap="xs" wrap="nowrap">
      {onAdd ? (
        <>
          <Button kind="family" size="xs" visibleFrom="sm" onClick={onAdd}>
            Add something
          </Button>
          <IconButton
            kind="soft"
            hiddenFrom="sm"
            label="Add something"
            icon={IconPlus}
            onClick={onAdd}
          />
        </>
      ) : null}
      {onSend ? (
        <>
          <Button kind="quiet" size="xs" visibleFrom="sm" onClick={onSend}>
            Send to my phone
          </Button>
          <IconButton
            kind="quiet"
            hiddenFrom="sm"
            label="Send to my phone"
            icon={IconSend}
            onClick={onSend}
          />
        </>
      ) : null}
    </Group>
  );
  return (
    <Tile
      label="Groceries"
      hint={left === 0 ? 'All got' : `${left} to get`}
      count={left}
      countLabel="groceries to get"
      {...(onAdd || onSend ? { actions } : {})}
    >
      {items.length === 0 ? (
        <Notice kind="empty" title="Nothing on the list" />
      ) : (
        <SimpleGrid
          cols={{ base: 1, sm: 2, lg: 3 }}
          spacing="xs"
          ref={ref}
          className={pick(classes, isScrolling ? 'scroll' : 'room')}
        >
          {items.slice(0, count).map((item) => (
            <TickRow
              key={item.id}
              label={item.name}
              {...(item.detail ? { detail: item.detail } : {})}
              isDone={item.isGot}
              onChange={(isGot) => {
                onToggle(item.id, isGot);
              }}
              {...(item.store
                ? {
                    aside: (
                      <Badge size="sm" tone="plain">
                        {item.store}
                      </Badge>
                    ),
                  }
                : {})}
            />
          ))}
          {count < items.length ? (
            <MoreLine count={items.length - count} {...(onOpen ? { onOpen } : {})} />
          ) : null}
        </SimpleGrid>
      )}
    </Tile>
  );
}
