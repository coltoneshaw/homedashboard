import { Box, UnstyledButton } from '@mantine/core';
import { IconAdjustmentsHorizontal, IconMinus, IconPlus, IconTrash } from '@tabler/icons-react';
import { useRef } from 'react';
import type { KeyboardEvent, PointerEvent } from 'react';
import { IconButton, Text, pick, tileSpan } from '@/shared/ds';
import classes from './ArrangeControls.module.css';
import type { Frame } from './frame';
import { sizeWords, stepSize } from './sizeSteps';

/**
What the board gives a tile's controls while it is being arranged: whether
it is the picked one, and what pressing it and its keys do.
*/
export interface Picking {
  isPicked: boolean;
  /**
  Picks the tile, or puts it down when it is the picked one.
  */
  onPick: (name: string) => void;
  /**
  A key pressed on the tile: on the picked one arrows move it, plus and minus size it.
  */
  onKey: (event: KeyboardEvent<HTMLButtonElement>, name: string) => void;
  /**
  The id of the words that say what the keys do.
  */
  hintId: string;
}

/**
Where the box for a tile's editor comes from: the place on the grid the
control sits in.
*/
function boxOf(element: Element) {
  const box = element.closest('[data-sized]')?.getBoundingClientRect();
  return box && box.width > 0 ? { width: box.width, height: box.height } : undefined;
}

/**
What arranging lays over a tile. Every tile is one press that picks it. The
picked tile gets small quiet controls inside its corners: its settings and
remove at the top right, the size steps at the bottom left, and a grip to
drag its size at the bottom right. Each is drawn small and pressed across a
larger area that grows with the screen; neighbors' areas never overlap.
Other tiles show nothing extra.
*/
export function TileControls({
  frame,
  name,
  picking,
}: {
  frame: Frame;
  name: string;
  picking: Picking;
}) {
  const { size } = frame.placement;
  const smaller = stepSize(frame.sizes, size, -1);
  const bigger = stepSize(frame.sizes, size, 1);
  return (
    <>
      <UnstyledButton
        className={pick(classes, 'pick')}
        aria-label={name}
        aria-pressed={picking.isPicked}
        aria-describedby={picking.hintId}
        data-pick
        onClick={() => {
          picking.onPick(name);
        }}
        onKeyDown={(event) => {
          picking.onKey(event, name);
        }}
      />
      {picking.isPicked ? (
        <>
          <Box className={pick(classes, 'topRight')}>
            {frame.onEdit ? (
              <IconButton
                kind="float"
                label={`Settings for ${name}`}
                onClick={(event) => {
                  frame.onEdit?.(boxOf(event.currentTarget));
                }}
                icon={IconAdjustmentsHorizontal}
              />
            ) : null}
            {frame.onSchedule ? (
              <IconButton
                kind="float"
                label={`When ${name} shows`}
                onClick={(event) => {
                  frame.onSchedule?.(boxOf(event.currentTarget));
                }}
                icon={IconAdjustmentsHorizontal}
              />
            ) : null}
            {frame.onRemove ? (
              <IconButton
                kind="float-danger"
                label={`Take ${name} off this page`}
                onClick={() => {
                  frame.onRemove?.(name);
                }}
                icon={IconTrash}
              />
            ) : null}
          </Box>
          {frame.sizes.length > 1 ? (
            <Box className={pick(classes, 'steps')}>
              <IconButton
                kind="float"
                label={`Make ${name} smaller`}
                disabled={!smaller}
                onClick={() => {
                  if (smaller) frame.onResize(smaller);
                }}
                icon={IconMinus}
              />
              <Text size="sm" className={pick(classes, 'size')}>
                {sizeWords(size)}
              </Text>
              <IconButton
                kind="float"
                label={`Make ${name} bigger`}
                disabled={!bigger}
                onClick={() => {
                  if (bigger) frame.onResize(bigger);
                }}
                icon={IconPlus}
              />
            </Box>
          ) : null}
          <ResizeGrip frame={frame} name={name} />
        </>
      ) : null}
    </>
  );
}

/**
The picked tile's bottom right corner: three short lines drawn small, inside
a large corner that takes the drag. Drag it out or in and the tile takes
more or fewer cells, among the shapes its widget allows. The size steps and
the plus and minus keys do the same without a pointer.
*/
function ResizeGrip({ frame, name }: { frame: Frame; name: string }) {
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
      className={pick(classes, 'grip')}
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
      <svg viewBox="0 0 12 12" aria-hidden className={pick(classes, 'gripLines')}>
        <path d="M11 3 3 11M11 6.5 6.5 11M11 10 10 11" />
      </svg>
    </Box>
  );
}
