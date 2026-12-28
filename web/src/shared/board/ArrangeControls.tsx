import { Box, UnstyledButton } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import {
  IconAdjustmentsHorizontal,
  IconCornerDownLeft,
  IconMinus,
  IconPlus,
  IconTrash,
} from '@tabler/icons-react';
import { useRef } from 'react';
import { createPortal } from 'react-dom';
import type { KeyboardEvent, PointerEvent } from 'react';
import { Button, FIT_QUERY, Icon, IconButton, Text, pick, tileSpan } from '@/shared/ds';
import classes from './ArrangeControls.module.css';
import { useArrangeSlot } from './arrangeSlot';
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
picked tile shows only its ring and a grip at the bottom right to drag its
size; its name, size steps, settings, New row and remove are in the arrange bar, so
nothing covers the tile's own buttons. Where there is no bar they sit inside
its corners instead: settings and remove at the top right, the size steps at
the bottom left. Each is drawn small and pressed across a larger area that
grows with the screen. Other tiles show nothing extra.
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
  const slot = useArrangeSlot();
  // The tile's own press: what the editor's box is read from, wherever the controls are drawn.
  const tile = useRef<HTMLButtonElement>(null);
  const isRowStart = frame.placement.isRowStart === true;
  // A row start counts only where the board is fitted; one column has no rows to start.
  const isFitted = useMediaQuery(FIT_QUERY, false, { getInitialValueInEffect: false });
  const canStartRow = frame.onRowStart !== undefined && isFitted;
  // The tile moves to or from a row of its own: it is brought into view there.
  const toggleRow = () => {
    frame.onRowStart?.(!isRowStart);
    const { id } = frame.placement;
    requestAnimationFrame(() => {
      requestAnimationFrame(() => {
        document
          .querySelector(`[data-tile-id="${CSS.escape(id)}"]`)
          ?.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
      });
    });
  };
  const opens = (
    <>
      {frame.onEdit ? (
        <IconButton
          kind="float"
          label={`Settings for ${name}`}
          onClick={(event) => {
            frame.onEdit?.(boxOf(tile.current ?? event.currentTarget));
          }}
          icon={IconAdjustmentsHorizontal}
        />
      ) : null}
      {frame.onSchedule ? (
        <IconButton
          kind="float"
          label={`When ${name} shows`}
          onClick={(event) => {
            frame.onSchedule?.(boxOf(tile.current ?? event.currentTarget));
          }}
          icon={IconAdjustmentsHorizontal}
        />
      ) : null}
    </>
  );
  const remove = frame.onRemove ? (
    <IconButton
      kind="float-danger"
      label={`Take ${name} off this page`}
      onClick={() => {
        frame.onRemove?.(name);
      }}
      icon={IconTrash}
    />
  ) : null;

  const steps =
    frame.sizes.length > 1 ? (
      <>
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
      </>
    ) : null;
  return (
    <>
      <UnstyledButton
        ref={tile}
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
          {slot ? (
            createPortal(
              <>
                <Text size="sm" className={pick(classes, 'name')}>
                  <span className={pick(classes, 'ring')} aria-hidden />
                  {name}
                </Text>
                {steps}
                {opens}
                {canStartRow ? (
                  <Button
                    kind={isRowStart ? 'family' : 'bare'}
                    aria-pressed={isRowStart}
                    leftSection={<Icon of={IconCornerDownLeft} size="sm" />}
                    onClick={toggleRow}
                  >
                    New row
                  </Button>
                ) : null}
                {remove}
              </>,
              slot,
            )
          ) : (
            <>
              <Box className={pick(classes, 'topRight')}>
                {canStartRow ? (
                  <IconButton
                    kind="float"
                    label="New row"
                    isActive={isRowStart}
                    onClick={toggleRow}
                    icon={IconCornerDownLeft}
                  />
                ) : null}
                {opens}
                {remove}
              </Box>
              {steps ? <Box className={pick(classes, 'steps')}>{steps}</Box> : null}
            </>
          )}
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
