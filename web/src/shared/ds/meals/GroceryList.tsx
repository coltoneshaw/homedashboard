import { Group, SimpleGrid } from '@mantine/core';
import { Fragment } from 'react';
import { IconPlus, IconX } from '@tabler/icons-react';
import { Badge } from '../base/Badge';
import { IconButton } from '../base/IconButton';
import { Button } from '../base/Button';
import { Tile } from '../layout/Tile';
import { pick } from '../internal/pick';
import { FitList } from '../lists/FitList';
import { Notice } from '../layout/Notice';
import { TickRow } from '../tasks/TickRow';
import classes from '../layout/fit.module.css';
import press from '../internal/press.module.css';
import own from './GroceryList.module.css';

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
  /**
  The reader may take it off the list: the server says so.
  */
  canRemove?: boolean;
}

interface GroceryListProperties {
  items: readonly GroceryItem[];
  onToggle: (id: string, isGot: boolean) => void;
  /**
  Opens adding an item.
  */
  onAdd?: () => void;
  /**
  Takes an item off the list, for the rows that can be.
  */
  onRemove?: (id: string) => void;
  /**
  Takes the ticked items off the list. Left out for a reader who may not.
  */
  onClear?: () => void;
  /**
  Opens "Send to my phone". Left out when there is no address a phone can reach.
  */
  onSendToPhone?: () => void;
  /**
  Where the rest of the list is, for a list that does not fit: the "+N more" line leads there.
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
The grocery list as one list. Each thing carries a pill for the store it
usually comes from, and says which meal it is for. Tapping a row ticks it off.
*/
export function GroceryList({
  items,
  onToggle,
  onAdd,
  onRemove,
  onClear,
  onSendToPhone,
  onOpen,
  isScrolling = false,
  isGrowing = false,
}: GroceryListProperties) {
  const left = items.filter((item) => !item.isGot).length;
  const row = (item: GroceryItem) => {
    const tick = (
      <TickRow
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
    );
    if (!onRemove || !item.canRemove) return tick;
    return (
      <Group gap="xs" wrap="nowrap" align="center">
        <div style={{ flex: 1, minWidth: 0 }}>{tick}</div>
        <IconButton
          kind="quiet"
          label={`Remove ${item.name}`}
          icon={IconX}
          onClick={() => {
            onRemove(item.id);
          }}
        />
      </Group>
    );
  };
  // Always in the header, so they are in view whatever the tile's height.
  const actions = (
    <Group gap="xs" wrap="nowrap">
      {onAdd ? (
        <>
          <Button
            kind="family"
            size="xs"
            visibleFrom="sm"
            className={pick(press, 'tall')}
            onClick={onAdd}
          >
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
      {onClear && items.some((item) => item.isGot) ? (
        <Button kind="quiet" size="xs" className={pick(press, 'tall')} onClick={onClear}>
          Clear ticked
        </Button>
      ) : null}
      {onSendToPhone ? (
        <Button kind="quiet" size="xs" className={pick(press, 'tall')} onClick={onSendToPhone}>
          Send to my phone
        </Button>
      ) : null}
    </Group>
  );
  const list = () => {
    if (items.length === 0) return <Notice kind="empty" title="Nothing on the list" />;
    if (isScrolling || isGrowing)
      return (
        <SimpleGrid
          cols={{ base: 1, sm: 2, lg: 3 }}
          spacing="xs"
          {...(isGrowing ? {} : { className: `${pick(classes, 'scroll')} ${pick(own, 'scroll')}` })}
        >
          {items.map((item) => (
            <Fragment key={item.id}>{row(item)}</Fragment>
          ))}
        </SimpleGrid>
      );
    return (
      <FitList
        label="Groceries"
        noun="groceries"
        items={items}
        keyOf={(item) => item.id}
        isCards
        signature={items.map((item) => (item.isGot ? '1' : '0')).join('')}
        {...(onOpen ? { onMore: onOpen } : {})}
      >
        {row}
      </FitList>
    );
  };
  return (
    <Tile
      label="Groceries"
      hint={left === 0 ? 'All got' : `${left} to get`}
      count={left}
      countLabel="groceries to get"
      isGrowing={isGrowing}
      {...(onAdd || onClear || onSendToPhone ? { actions } : {})}
    >
      {list()}
    </Tile>
  );
}
