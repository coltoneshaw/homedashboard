import { ActionIcon, Box, Group, Popover } from '@mantine/core';
import {
  IconAdjustmentsHorizontal,
  IconArrowLeft,
  IconArrowRight,
  IconArrowsDiagonal,
  IconX,
} from '@tabler/icons-react';
import { useRef } from 'react';
import type { PointerEvent, ReactNode } from 'react';
import { pick, Tile, tileSpan } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { useFrame } from './frame';
import classes from './WidgetTile.module.css';

/**
How much a tile matters on its board. lead is the one loud tile; quiet is supporting detail.
*/
type Emphasis = 'lead' | 'normal' | 'quiet';

/**
Whose the tile is: the whole family, or one person by their colour.
*/
type Owner = 'family' | { color: string };

interface WidgetTileProperties {
  /**
  The small capital label at the top.
  */
  label: string;
  /**
  What the tile is called in its controls ("Move Read 20 books earlier"). Left out, the label.
  */
  title?: string;
  hint?: string;
  /**
  Who it belongs to. The theme turns this into a colour; a widget never names one.
  */
  owner?: Owner;
  emphasis?: Emphasis;
  /**
  How many things need attention that the tile does not already show.
  */
  count?: number;
  countLabel?: string;
  /**
  Opens the full-screen version.
  */
  onOpen?: () => void;
  /**
  Small controls at the end of the label row. Hidden while arranging.
  */
  actions?: ReactNode;
  /**
  What the settings button opens. With it, the tile has the button.
  */
  settings?: ReactNode;
  children: ReactNode;
}

function tone(owner: Owner | undefined, emphasis: Emphasis) {
  if (emphasis === 'lead') return { tone: 'dark', isRaised: true } as const;
  if (owner === 'family') return { tone: 'sun' } as const;
  if (owner) return { color: owner.color } as const;
  return { tone: emphasis === 'quiet' ? 'quiet' : 'plain' } as const;
}

/**
The corner of a tile being arranged: drag it out or in and the tile takes
more or fewer cells, among the shapes its widget allows.
*/
function ResizeCorner({
  title,
  size,
  sizes,
  onResize,
}: {
  title: string;
  size: TileSize;
  sizes: readonly TileSize[];
  onResize: (size: TileSize) => void;
}) {
  const cell = useRef<{ left: number; top: number; width: number; height: number }>(undefined);
  const start = (event: PointerEvent<HTMLDivElement>) => {
    const tile = event.currentTarget.offsetParent;
    if (!tile) return;
    const box = tile.getBoundingClientRect();
    const { cols, rows } = tileSpan(size);
    cell.current = {
      left: box.left,
      top: box.top,
      width: box.width / cols,
      height: box.height / rows,
    };
    event.currentTarget.setPointerCapture(event.pointerId);
  };
  const move = (event: PointerEvent<HTMLDivElement>) => {
    const from = cell.current;
    if (!from) return;
    const cols = Math.max(1, Math.round((event.clientX - from.left) / from.width));
    const rows = Math.max(1, Math.round((event.clientY - from.top) / from.height));
    const next = sizes.find((each) => each === `${cols}x${rows}`);
    if (next && next !== size) onResize(next);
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
The container of every widget: a Tile that takes its shape from the board
and, while the board is being arranged, shows the controls to move, resize
and remove it. A widget says what it is and whose; this decides how that
looks. Outside a board it is a plain tile.
*/
export function WidgetTile({
  label,
  title = label,
  hint,
  owner,
  emphasis = 'normal',
  count,
  countLabel,
  onOpen,
  actions,
  settings,
  children,
}: WidgetTileProperties) {
  const frame = useFrame();
  const arranging = frame?.isArranging ? frame : undefined;
  const settingsButton = settings ? (
    <Popover position="bottom-end" withArrow>
      <Popover.Target>
        <ActionIcon
          variant="subtle"
          color="gray"
          c="var(--mantine-color-text)"
          className={pick(classes, 'above')}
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
    <Group
      gap={0}
      wrap="nowrap"
      my="calc(var(--mantine-spacing-sm) * -1)"
      className={pick(classes, 'above')}
    >
      <ActionIcon
        variant="subtle"
        color="gray"
        c="var(--mantine-color-text)"
        aria-label={`Move ${title} earlier`}
        disabled={!arranging.onBack}
        onClick={arranging.onBack}
      >
        <IconArrowLeft aria-hidden />
      </ActionIcon>
      <ActionIcon
        variant="subtle"
        color="gray"
        c="var(--mantine-color-text)"
        aria-label={`Move ${title} later`}
        disabled={!arranging.onForward}
        onClick={arranging.onForward}
      >
        <IconArrowRight aria-hidden />
      </ActionIcon>
      {arranging.onRemove ? (
        <ActionIcon
          variant="subtle"
          color="gray"
          c="var(--mantine-color-text)"
          aria-label={`Take ${title} off this page`}
          onClick={arranging.onRemove}
        >
          <IconX aria-hidden />
        </ActionIcon>
      ) : null}
    </Group>
  ) : null;
  return (
    <Tile
      label={label}
      {...tone(owner, emphasis)}
      {...(hint && !arranging ? { hint } : {})}
      {...(frame ? { size: frame.placement.size } : {})}
      {...(arranging ? { drag: arranging.drag } : {})}
      {...(count === undefined ? {} : { count })}
      {...(countLabel === undefined ? {} : { countLabel })}
      {...(onOpen && !arranging ? { onOpen } : {})}
      actions={
        <>
          {moving ?? actions}
          {settingsButton}
        </>
      }
    >
      {children}
      {arranging && arranging.sizes.length > 1 ? (
        <ResizeCorner
          title={title}
          size={arranging.placement.size}
          sizes={arranging.sizes}
          onResize={arranging.onResize}
        />
      ) : null}
    </Tile>
  );
}
