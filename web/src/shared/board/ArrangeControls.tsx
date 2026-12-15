import { ActionIcon, Box, Group, Popover } from '@mantine/core';
import {
  IconAdjustmentsHorizontal,
  IconArrowLeft,
  IconArrowRight,
  IconArrowsDiagonal,
  IconGripVertical,
  IconX,
} from '@tabler/icons-react';
import { useRef } from 'react';
import type { PointerEvent } from 'react';
import { Panel, pick, tileSpan } from '@/shared/ds';
import classes from './ArrangeControls.module.css';
import type { Frame } from './frame';

/**
The handle a tile wears while its board is being arranged: a grip to drag
it by, one place earlier, one place later, and off the board. It floats
in the middle of the tile, over what is in it, so nothing moves to make room.
*/
export function MoveControls({ frame, name }: { frame: Frame; name: string }) {
  return (
    <Panel className={pick(classes, 'handle')} radius="xl" shadow="sm" data-own-drag>
      <Group gap={0} wrap="nowrap">
        <Box
          className={pick(classes, 'grip')}
          role="img"
          aria-label={`Drag to move ${name}`}
          data-own-drag
          onPointerDown={frame.onGrab}
        >
          <IconGripVertical aria-hidden />
        </Box>
        <ActionIcon
          variant="subtle"
          color="gray"
          c="var(--mantine-color-text)"
          aria-label={`Move ${name} earlier`}
          disabled={!frame.onBack}
          onClick={frame.onBack}
        >
          <IconArrowLeft aria-hidden />
        </ActionIcon>
        <ActionIcon
          variant="subtle"
          color="gray"
          c="var(--mantine-color-text)"
          aria-label={`Move ${name} later`}
          disabled={!frame.onForward}
          onClick={frame.onForward}
        >
          <IconArrowRight aria-hidden />
        </ActionIcon>
        {frame.settingsPanel === undefined ? null : (
          <Popover position="bottom" withArrow>
            <Popover.Target>
              <ActionIcon
                variant="subtle"
                color="gray"
                c="var(--mantine-color-text)"
                aria-label={`Settings for ${name}`}
              >
                <IconAdjustmentsHorizontal aria-hidden />
              </ActionIcon>
            </Popover.Target>
            <Popover.Dropdown>{frame.settingsPanel}</Popover.Dropdown>
          </Popover>
        )}
        {frame.onRemove ? (
          <ActionIcon
            variant="subtle"
            color="gray"
            c="var(--mantine-color-text)"
            aria-label={`Take ${name} off this page`}
            onClick={frame.onRemove}
          >
            <IconX aria-hidden />
          </ActionIcon>
        ) : null}
      </Group>
    </Panel>
  );
}

/**
The corner of a tile being arranged: drag it out or in and the tile takes
more or fewer cells, among the shapes its widget allows.
*/
export function ResizeCorner({ frame, name }: { frame: Frame; name: string }) {
  const { size } = frame.placement;
  const cell = useRef<{ left: number; top: number; width: number; height: number }>(undefined);
  if (frame.sizes.length < 2) return null;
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
    const next = frame.sizes.find((each) => each === `${cols}x${rows}`);
    if (next && next !== size) frame.onResize(next);
  };
  return (
    <Box
      className={pick(classes, 'corner')}
      role="img"
      aria-label={`Drag to resize ${name}`}
      data-own-drag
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
