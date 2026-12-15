import { ActionIcon, Box, Group, Popover, Text, Title, UnstyledButton } from '@mantine/core';
import {
  IconAdjustmentsHorizontal,
  IconArrowLeft,
  IconArrowRight,
  IconArrowsDiagonal,
} from '@tabler/icons-react';
import { useRef } from 'react';
import type { ComponentProps, PointerEvent, ReactNode } from 'react';
import { pick } from '../internal/pick';
import { Tile } from '../layout/Tile';
import { PersonAvatar } from '../people/PersonAvatar';
import classes from './GoalCard.module.css';
import type { GoalSize } from './GoalSettings';
import { GoalStatus } from './GoalStatus';
import type { GoalStatusName } from './GoalStatus';

/**
What a goal's tile needs while the page is being arranged.
*/
interface Arranging {
  /**
  Move it one place earlier or later. Left out at either end.
  */
  onBack?: () => void;
  onForward?: () => void;
  /**
  Called as the corner is dragged across a cell boundary.
  */
  onResize: (size: GoalSize) => void;
  /**
  Drag handlers for dropping one tile onto another.
  */
  drag: NonNullable<ComponentProps<typeof Tile>['drag']>;
}

interface GoalCardProperties {
  title: string;
  /**
  The small label over the title: the part of life or the group it belongs to.
  */
  pillar: string;
  /**
  Whose goal it is. Leave empty for a whole-family goal.
  */
  owners: readonly { name: string; color: string }[];
  status: GoalStatusName;
  /**
  One line of where it stands: "12 of 20 books". Never an amount of money. Leave out when the drawing says it all.
  */
  standing?: string;
  /**
  The tile's shape in a TileGrid. A chart wants `large` or `wide`; a bar or a few boxes fit a square.
  */
  size?: GoalSize;
  /**
  Opens the goal. With it, the whole card is tappable.
  */
  onOpen?: () => void;
  /**
  What the settings button opens: a GoalSettings. With it, the card has the button.
  */
  settings?: ReactNode;
  /**
  Given while the page is being arranged: the card shows move and
  resize controls, can be dragged, and no longer opens on a tap.
  */
  arranging?: Arranging;
  /**
  The goal's drawing: a GoalDrawing.
  */
  children: ReactNode;
}

function shapeFor(isWide: boolean, isTall: boolean): GoalSize {
  if (isWide && isTall) return 'large';
  if (isWide) return 'wide';
  return isTall ? 'tall' : 'square';
}

/**
The corner of a tile being arranged: drag it out or in and the tile takes
one more or one fewer cell each way.
*/
function ResizeCorner({
  title,
  size,
  onResize,
}: {
  title: string;
  size: GoalSize;
  onResize: (size: GoalSize) => void;
}) {
  const cell = useRef<{ left: number; top: number; width: number; height: number }>(undefined);
  const start = (event: PointerEvent<HTMLDivElement>) => {
    const tile = event.currentTarget.offsetParent;
    if (!tile) return;
    const box = tile.getBoundingClientRect();
    cell.current = {
      left: box.left,
      top: box.top,
      width: box.width / (size === 'wide' || size === 'large' ? 2 : 1),
      height: box.height / (size === 'tall' || size === 'large' ? 2 : 1),
    };
    event.currentTarget.setPointerCapture(event.pointerId);
  };
  const move = (event: PointerEvent<HTMLDivElement>) => {
    const from = cell.current;
    if (!from) return;
    const next = shapeFor(
      event.clientX - from.left > from.width * 1.5,
      event.clientY - from.top > from.height * 1.5,
    );
    if (next !== size) onResize(next);
  };
  return (
    <Box
      className={pick(classes, 'corner')}
      role="img"
      aria-label={`Drag to resize ${title}`}
      draggable
      onDragStart={(event) => {
        // The corner resizes; it must not start dragging the whole tile.
        event.preventDefault();
        event.stopPropagation();
      }}
      onPointerDown={start}
      onPointerMove={move}
      onPointerUp={() => {
        cell.current = undefined;
      }}
      onPointerCancel={() => {
        cell.current = undefined;
      }}
    >
      <IconArrowsDiagonal aria-hidden />
    </Box>
  );
}

/**
One goal as a tile: what it is, whose it is, how it is going, and its
drawing. A family goal sits on yellow. Its size and its drawing are the
family's choice, set from the settings button or by arranging the page.
*/
export function GoalCard({
  title,
  pillar,
  owners,
  status,
  standing,
  size,
  onOpen,
  settings,
  arranging,
  children,
}: GoalCardProperties) {
  const heading = (
    <Title order={4} lineClamp={2}>
      {title}
    </Title>
  );
  const settingsButton = settings ? (
    <Popover position="bottom-end" withArrow>
      <Popover.Target>
        <ActionIcon
          variant="subtle"
          color="gray"
          className={pick(classes, 'settings')}
          my="calc(var(--mantine-spacing-sm) * -1)"
          aria-label={`Settings for ${title}`}
        >
          <IconAdjustmentsHorizontal aria-hidden />
        </ActionIcon>
      </Popover.Target>
      <Popover.Dropdown>{settings}</Popover.Dropdown>
    </Popover>
  ) : null;
  const moving = arranging ? (
    <Group gap={0} wrap="nowrap" my="calc(var(--mantine-spacing-sm) * -1)">
      <ActionIcon
        variant="subtle"
        color="gray"
        aria-label={`Move ${title} earlier`}
        disabled={!arranging.onBack}
        onClick={arranging.onBack}
      >
        <IconArrowLeft aria-hidden />
      </ActionIcon>
      <ActionIcon
        variant="subtle"
        color="gray"
        aria-label={`Move ${title} later`}
        disabled={!arranging.onForward}
        onClick={arranging.onForward}
      >
        <IconArrowRight aria-hidden />
      </ActionIcon>
    </Group>
  ) : null;
  return (
    <Tile
      label={pillar}
      tone={owners.length === 0 ? 'sun' : 'plain'}
      {...(size ? { size } : {})}
      {...(arranging ? { drag: arranging.drag } : {})}
      actions={
        <>
          {moving ?? <GoalStatus status={status} />}
          {settingsButton}
        </>
      }
    >
      <Group gap="sm" wrap="nowrap" align="flex-start">
        {owners.map((owner) => (
          <PersonAvatar key={owner.name} name={owner.name} color={owner.color} size="sm" />
        ))}
        {onOpen && !arranging ? (
          <UnstyledButton
            className={pick(classes, 'open')}
            aria-label={`Open ${title}`}
            onClick={onOpen}
          >
            {heading}
          </UnstyledButton>
        ) : (
          heading
        )}
      </Group>
      {standing ? (
        <Text size="sm" c="dimmed">
          {standing}
        </Text>
      ) : null}
      {children}
      {arranging ? (
        <ResizeCorner title={title} size={size ?? 'square'} onResize={arranging.onResize} />
      ) : null}
    </Tile>
  );
}
