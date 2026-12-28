import { Box, Menu, UnstyledButton } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { IconClock, IconTrash } from '@tabler/icons-react';
import { createPortal } from 'react-dom';
import { Button, Icon, IconButton, Text, pick } from '@/shared/ds';
import { useArrangeSlot, useAwaySlot } from './arrangeSlot';
import classes from './NotShowing.module.css';

/**
A tile on the board that is not showing now, as arranging lists it: its
name, when it shows ("Every day, 7 PM to 10 PM", or why the server hid it)
and, when it comes on later today, "on at 7 PM".
*/
export interface AwayTile {
  id: string;
  name: string;
  words: string;
  next?: string;
}

/*
At most this many chips side by side on a wide bar; more are one chip and its list.
*/
const MOST_CHIPS = 3;

/*
At most this many chips still say when they come on, so each stays one line.
*/
const MOST_WITH_NEXT = 2;

function lineOf(tile: AwayTile, isNextSaid: boolean): string {
  return [tile.name, tile.words, isNextSaid ? tile.next : undefined].filter(Boolean).join(' · ');
}

/**
The line in two parts: a long name gives way first, with its ellipsis before
the times, so when it comes is always read.
*/
function LineParts({ tile, isNextSaid }: { tile: AwayTile; isNextSaid: boolean }) {
  const times = [tile.words, isNextSaid ? tile.next : undefined].filter(Boolean).join(' · ');
  return (
    <>
      <Box component="span" className={pick(classes, 'name')}>
        {tile.name}
      </Box>
      {times === '' ? null : (
        <Box component="span" className={pick(classes, 'times')}>
          {` · ${times}`}
        </Box>
      )}
    </>
  );
}

/**
The tiles not showing now, in the arrange bar, so the board itself is laid
out as it is outside arranging and nothing moves when Arrange opens. On a
wide bar each is a chip; on a phone, or with many, one chip ("2 not
showing") opens their list. Pressing one picks it. Hidden while a tile is
picked. Drawn only where a docked bar has kept a place for it.
*/
export function NotShowing({
  tiles,
  isHidden,
  onPick,
}: {
  tiles: readonly AwayTile[];
  isHidden: boolean;
  onPick: (id: string) => void;
}) {
  const slot = useAwaySlot();
  const isWide = useMediaQuery('(min-width: 48em)', false, { getInitialValueInEffect: false });
  if (!slot || isHidden || tiles.length === 0) return null;
  const isChips = isWide && tiles.length <= MOST_CHIPS;
  const isNextSaid = tiles.length <= MOST_WITH_NEXT;
  return createPortal(
    isChips ? (
      tiles.map((tile) => (
        <UnstyledButton
          key={tile.id}
          className={pick(classes, 'chip')}
          data-arrange-keep
          aria-label={lineOf(tile, isNextSaid)}
          onClick={() => {
            onPick(tile.id);
          }}
        >
          <LineParts tile={tile} isNextSaid={isNextSaid} />
        </UnstyledButton>
      ))
    ) : (
      <Menu position="top-start" offset={8}>
        <Menu.Target>
          <UnstyledButton className={pick(classes, 'chip')} data-arrange-keep>
            {`${String(tiles.length)} not showing`}
          </UnstyledButton>
        </Menu.Target>
        <Menu.Dropdown data-arrange-keep>
          {tiles.map((tile) => (
            <Menu.Item
              key={tile.id}
              className={pick(classes, 'row')}
              aria-label={lineOf(tile, true)}
              onClick={() => {
                onPick(tile.id);
              }}
            >
              <Text size="sm">{tile.name}</Text>
              <Text size="xs" tone="quiet">
                {[tile.words, tile.next].filter(Boolean).join(' · ')}
              </Text>
            </Menu.Item>
          ))}
        </Menu.Dropdown>
      </Menu>
    ),
    slot,
  );
}

/**
A picked tile that is not showing now, on the bar's left where a picked
tile's controls go: its name, when it shows, and When, which opens
"When should this show?". Take it off when the board allows.
*/
export function AwayPicked({
  tile,
  onWhen,
  onRemove,
}: {
  tile: AwayTile;
  onWhen: () => void;
  onRemove?: (() => void) | undefined;
}) {
  const slot = useArrangeSlot();
  if (!slot) return null;
  return createPortal(
    <>
      <Text size="sm" className={pick(classes, 'line')}>
        <LineParts tile={tile} isNextSaid />
      </Text>
      <Button
        kind="bare"
        data-arrange-keep
        leftSection={<Icon of={IconClock} size="sm" />}
        onClick={onWhen}
      >
        When
      </Button>
      {onRemove ? (
        <IconButton
          kind="float"
          label={`Take ${tile.name} off this page`}
          icon={IconTrash}
          onClick={onRemove}
        />
      ) : null}
    </>,
    slot,
  );
}
