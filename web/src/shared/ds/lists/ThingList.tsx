import { Box, Group } from '@mantine/core';
import { Fragment } from 'react';
import type { ReactNode } from 'react';
import { IconPlus, IconTrash } from '@tabler/icons-react';
import { Badge } from '../base/Badge';
import { IconButton } from '../base/IconButton';
import { Button } from '../base/Button';
import { Tile } from '../layout/Tile';
import { pick } from '../internal/pick';
import { Notice } from '../layout/Notice';
import { TickRow } from '../tasks/TickRow';
import { useBoxWidth } from '../base/useBoxWidth';
import classes from '../layout/fit.module.css';
import press from '../internal/press.module.css';
import { FitList } from './FitList';
import own from './ThingList.module.css';

/**
One row of a list: a thing to get, to do or to dream of.
*/
export interface ThingItem {
  id: string;
  name: string;
  /**
  A line under the name: "2 packs", which meal it is for, a note.
  */
  detail?: string;
  /**
  A pill beside the name: the store it comes from.
  */
  tag?: string;
  /**
  Drawn beside the pill: whose it is, or a day.
  */
  aside?: ReactNode;
  isDone: boolean;
  /**
  The reader may take it off the list: the server says so.
  */
  canRemove?: boolean;
}

/**
What a list says of itself, so one part draws every list in its own words.
*/
export interface ThingListWords {
  /**
  The tile's name: "Groceries".
  */
  label: string;
  /**
  What its rows are, for "+N more groceries".
  */
  noun: string;
  /**
  The hint when rows are left: "3 to get".
  */
  left: (count: number) => string;
  /**
  The hint when none are: "All got".
  */
  none: string;
  /**
  What the count dot says to a screen reader: "groceries to get".
  */
  countLabel: string;
}

interface ThingListProperties {
  words: ThingListWords;
  items: readonly ThingItem[];
  onToggle: (id: string, isDone: boolean) => void;
  /**
  Opens adding a row.
  */
  onAdd?: () => void;
  /**
  Takes a row off the list, for the rows that can be.
  */
  onRemove?: (id: string) => void;
  /**
  Takes the ticked rows off the list. Left out for a reader who may not.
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
  /**
  Every name shows whole, for the list's own page or a pop-out. A tile keeps a name to two lines.
  */
  isWhole?: boolean;
  /**
  Only the rows, every one, with no tile around them: for a pop-out, whose head carries the name.
  */
  isBare?: boolean;
}

/**
The width in pixels under which a list is a phone's: one row a card, no pairs.
*/
const NARROW = 480;

const asideOf = (item: ThingItem): ReactNode => {
  if (!item.tag) return item.aside;
  const pill = (
    <Badge size="sm" tone="plain">
      {item.tag}
    </Badge>
  );
  if (item.aside === undefined) return pill;
  return (
    <Group gap="xs" wrap="nowrap">
      {pill}
      {item.aside}
    </Group>
  );
};

/**
One list as a tile, its pop-out and its page: rows that tick, with a pill,
a line and whose it is, the add and clear buttons in the header, and the
rows fitted to the tile, grown with it or scrolled.
*/
export function ThingList({
  words,
  items,
  onToggle,
  onAdd,
  onRemove,
  onClear,
  onSendToPhone,
  onOpen,
  isScrolling = false,
  isGrowing = false,
  isWhole = false,
  isBare = false,
}: ThingListProperties) {
  const left = items.filter((item) => !item.isDone).length;
  // Narrower than a phone's list, every row puts its day and whose under the name, not only the long ones.
  const { ref: listBox, width } = useBoxWidth();
  const isNarrow = width > 0 && width < NARROW;
  // A tile's rows are one line each (a name of two lines at most on a phone); a page or a pop-out shows the whole name and the detail.
  const isOneLine = !isBare && !isScrolling && !isGrowing;
  const row = (item: ThingItem) => {
    const aside = asideOf(item);
    return (
      <TickRow
        label={item.name}
        {...(item.detail ? { detail: item.detail } : {})}
        isDone={item.isDone}
        size="lg"
        isOneLine={isOneLine}
        isTwoLines={!isOneLine && !isBare && !isWhole}
        isAsideUnder={isNarrow}
        onChange={(isDone) => {
          onToggle(item.id, isDone);
        }}
        {...(aside === undefined ? {} : { aside })}
        {...(onRemove &&
          item.canRemove && {
            action: (
              <IconButton
                kind="soft"
                isTouchSized
                label={`Remove ${item.name}`}
                icon={IconTrash}
                onClick={() => {
                  onRemove(item.id);
                }}
              />
            ),
          })}
      />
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
      {onClear && items.some((item) => item.isDone) ? (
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
    if (isScrolling || isGrowing || isBare)
      return (
        <Box
          className={
            isGrowing || isBare
              ? pick(own, 'all')
              : `${pick(own, 'all')} ${pick(classes, 'scroll')} ${pick(own, 'scroll')}`
          }
        >
          {items.map((item) => (
            <Fragment key={item.id}>{row(item)}</Fragment>
          ))}
        </Box>
      );
    return (
      <FitList
        label={words.label}
        noun={words.noun}
        items={items}
        keyOf={(item) => item.id}
        isCards
        cardWidth="pair"
        signature={items.map((item) => (item.isDone ? '1' : '0')).join('')}
        {...(onOpen ? { onMore: onOpen } : {})}
      >
        {row}
      </FitList>
    );
  };
  const measured = (
    <Box ref={listBox} miw={0} h="100%">
      {list()}
    </Box>
  );
  if (isBare) return measured;
  return (
    <Tile
      label={words.label}
      hint={left === 0 ? words.none : words.left(left)}
      count={left}
      countLabel={words.countLabel}
      isGrowing={isGrowing}
      {...(onAdd || onClear || onSendToPhone ? { actions } : {})}
    >
      {measured}
    </Tile>
  );
}
