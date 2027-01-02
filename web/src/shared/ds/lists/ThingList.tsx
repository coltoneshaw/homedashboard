import { Box, Group, Stack } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { Fragment } from 'react';
import type { ReactNode } from 'react';
import { IconPlus, IconTrash } from '@tabler/icons-react';
import { Badge } from '../base/Badge';
import { IconButton } from '../base/IconButton';
import { Button } from '../base/Button';
import { Text } from '../base/Text';
import { Tile } from '../layout/Tile';
import { pick } from '../internal/pick';
import { Notice } from '../layout/Notice';
import { TickRow } from '../tasks/TickRow';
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
  Whose it is: a person's name.
  */
  whose?: string;
  /**
  When it is due: "Today", "Thu, Dec 31".
  */
  when?: string;
  isDone: boolean;
  /**
  The reader may take it off the list: the server says so.
  */
  canRemove?: boolean;
  /**
  The reader may not tick it: the server says so. Left out, it can be ticked.
  */
  canTick?: boolean;
  /**
  What it costs, as the server wrote it ("$24.00"), at the far end of the row.
  */
  price?: string;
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
  The hint when none are: "All got". Empty says nothing.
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
  What the prices add up to, as the server wrote it: a strong last line under
  the rows.
  */
  total?: string;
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
  /**
  No count dot on the tile, for a list that is not a chore (gift ideas).
  */
  isCountless?: boolean;
}

const pillOf = (item: ThingItem): ReactNode =>
  item.tag ? (
    <Badge size="sm" tone="plain">
      {item.tag}
    </Badge>
  ) : undefined;

/**
The columns beside the name, lined up down the list: whose when some row has a
person, when when some row has a day, and the price when some row has one.
*/
interface Columns {
  hasWhose: boolean;
  hasWhen: boolean;
  hasPrice: boolean;
}

const priceOf = (item: ThingItem): ReactNode => (
  <Text size="xl" kind="strong" ta="end" className={pick(own, 'price')}>
    {item.price ?? ''}
  </Text>
);

/**
Whose, when and the price beside the name, as columns that line up down the
list; each column only when some row fills it.
*/
const columnsOf = (item: ThingItem, columns: Columns): ReactNode => {
  const pill = pillOf(item);
  if (!item.whose && !item.when && !columns.hasPrice) return pill;
  return (
    <Group gap="xs" wrap="nowrap">
      {pill}
      {columns.hasWhose && (
        <Text size="sm" w="4.5em" truncate="end">
          {item.whose ?? ''}
        </Text>
      )}
      {columns.hasWhen && (
        <Text size="sm" w="6.5em" ta="end" truncate="end">
          {item.when ?? ''}
        </Text>
      )}
      {columns.hasPrice && priceOf(item)}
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
  total,
  onAdd,
  onRemove,
  onClear,
  onSendToPhone,
  onOpen,
  isScrolling = false,
  isGrowing = false,
  isWhole = false,
  isBare = false,
  isCountless = false,
}: ThingListProperties) {
  const left = items.filter((item) => !item.isDone).length;
  const isNarrow = useMediaQuery('(max-width: 48em)', false, { getInitialValueInEffect: false });
  // A tile's rows are one line each (a name of two lines at most on a phone); a page or a pop-out shows the whole name and the detail.
  const isOneLine = !isBare && !isScrolling && !isGrowing;
  const hasWhose = items.some((item) => item.whose);
  const columns = {
    hasWhose,
    hasWhen: items.some((item) => item.when),
    hasPrice: items.some((item) => item.price),
  };
  const hasColumns = columns.hasWhose || columns.hasWhen || columns.hasPrice;
  const row = (item: ThingItem) => {
    // On a phone whose and when lead the line under the name, the same on every row.
    const detail = isNarrow
      ? [item.whose, item.when, item.detail].filter(Boolean).join(' · ')
      : item.detail;
    // On a phone the price stays at the end of the row, where it can be added up.
    const narrowAside = columns.hasPrice ? priceOf(item) : pillOf(item);
    const aside = isNarrow ? narrowAside : columnsOf(item, columns);
    return (
      <TickRow
        label={item.name}
        {...(detail ? { detail } : {})}
        isDone={item.isDone}
        size="lg"
        isOneLine={isOneLine}
        isLocked={item.canTick === false}
        isTwoLines={!isOneLine && !isBare && !isWhole}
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
        // Rows with whose and when are one column of whole rows, those columns lined up; others go two across.
        isCards={!hasColumns}
        cardWidth="pair"
        signature={items.map((item) => (item.isDone ? '1' : '0')).join('')}
        {...(onOpen ? { onMore: onOpen } : {})}
        footer={totalLine}
      >
        {row}
      </FitList>
    );
  };
  // The total sits right under the last row shown, and its "+N more".
  const totalLine = total ? (
    <Group justify="space-between" wrap="nowrap" className={pick(own, 'total')}>
      <Text size="md" kind="strong" className={pick(own, 'totalFigure')}>
        Total
      </Text>
      <Text size="md" kind="strong" ta="end" className={pick(own, 'totalFigure')}>
        {total}
      </Text>
    </Group>
  ) : null;
  // A fitted list draws the total itself, under its rows.
  const isFitted = items.length > 0 && !isScrolling && !isGrowing && !isBare;
  const body = () =>
    !isFitted && totalLine ? (
      <Stack gap={0} flex={1} mih={0}>
        {list()}
        {totalLine}
      </Stack>
    ) : (
      list()
    );
  if (isBare) return body();
  const hint = left === 0 ? words.none : words.left(left);
  return (
    <Tile
      label={words.label}
      {...(hint ? { hint } : {})}
      {...(isCountless ? {} : { count: left })}
      countLabel={words.countLabel}
      isGrowing={isGrowing}
      {...(onAdd || onClear || onSendToPhone ? { actions } : {})}
    >
      {body()}
    </Tile>
  );
}
