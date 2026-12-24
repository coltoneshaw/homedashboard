import { Box, Group } from '@mantine/core';
import {
  IconAdjustmentsHorizontal,
  IconArrowLeft,
  IconArrowRight,
  IconArrowsDiagonal,
  IconClock,
  IconGripVertical,
  IconX,
} from '@tabler/icons-react';
import { useRef } from 'react';
import type { PointerEvent } from 'react';
import { IconButton, Panel, pick, tileSpan, Icon } from '@/shared/ds';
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
          <Icon of={IconGripVertical} />
        </Box>
        <IconButton
          kind="ghost"
          isTouchSized
          label={`Move ${name} earlier`}
          disabled={!frame.onBack}
          onClick={frame.onBack}
          icon={IconArrowLeft}
        />
        <IconButton
          kind="ghost"
          isTouchSized
          label={`Move ${name} later`}
          disabled={!frame.onForward}
          onClick={frame.onForward}
          icon={IconArrowRight}
        />
        {frame.onEdit ? (
          <IconButton
            kind="ghost"
            isTouchSized
            isTouchSized
            label={`Settings for ${name}`}
            onClick={(event) => {
              // The handle is inside the tile it belongs to: its place on the grid.
              const box = event.currentTarget.closest('[data-sized]')?.getBoundingClientRect();
              frame.onEdit?.(
                box && box.width > 0 ? { width: box.width, height: box.height } : undefined,
              );
            }}
            icon={IconAdjustmentsHorizontal}
          />
        ) : null}
        {frame.onSchedule ? (
          <IconButton
            kind="ghost"
            isTouchSized
            isTouchSized
            label={`When ${name} shows`}
            onClick={(event) => {
              const box = event.currentTarget.closest('[data-sized]')?.getBoundingClientRect();
              frame.onSchedule?.(
                box && box.width > 0 ? { width: box.width, height: box.height } : undefined,
              );
            }}
            icon={IconClock}
          />
        ) : null}
        {frame.onRemove ? (
          <IconButton
            kind="ghost"
            isTouchSized
            isTouchSized
            label={`Take ${name} off this page`}
            onClick={frame.onRemove}
            icon={IconX}
          />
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
      <Icon of={IconArrowsDiagonal} />
    </Box>
  );
}
