import { useEffect, useRef, useState } from 'react';
import type { PointerEvent as ReactPointerEvent } from 'react';
import type { TileFrame } from '@/shared/ds';
import type { BoardLayout } from './boardStore';

/**
How far a mouse moves with the button down before a tile counts as being
dragged, so a click on something inside it is still a click.
*/
const SLOP = 8;

/**
What must not start a drag when pressed: anything that does something of its own.
*/
const OWN = 'button, a, input, textarea, select, label, [data-own-drag]';

/**
The id of the tile under a point, if there is one.
*/
function tileAt(x: number, y: number): string | undefined {
  return document.elementFromPoint(x, y)?.closest<HTMLElement>('[data-placement]')?.dataset[
    'placement'
  ];
}

/**
Dragging tiles into a new order, by mouse or by finger. The tile being
dragged takes the place of whichever tile it is dragged onto, at once, so
the board always shows what letting go would leave. A mouse drags a tile by
any part of it that does nothing of its own; a finger drags it by its grip,
so the board still scrolls under a finger anywhere else.
*/
export function useTileDrag(layout: BoardLayout) {
  const [draggedId, setDraggedId] = useState<string>();
  const pressed = useRef<{ id: string; x: number; y: number }>(undefined);
  // The tile last displaced. It is not displaced again until the pointer has
  // been somewhere else, or two tiles of different shapes would swap back and forth.
  const lastOver = useRef<string>(undefined);
  const { items, moveBefore } = layout;

  useEffect(() => {
    if (draggedId === undefined) return;
    const move = (event: PointerEvent) => {
      const overId = tileAt(event.clientX, event.clientY);
      if (overId === draggedId) return;
      if (overId === undefined) {
        lastOver.current = undefined;
        return;
      }
      if (overId === lastOver.current) return;
      lastOver.current = overId;
      const from = items.findIndex((placement) => placement.id === draggedId);
      const to = items.findIndex((placement) => placement.id === overId);
      if (from === -1 || to === -1) return;
      // Dragged forward it lands after the tile it is over; dragged back, before it.
      moveBefore(draggedId, from < to ? items[to + 1]?.id : overId);
    };
    const end = () => {
      pressed.current = undefined;
      lastOver.current = undefined;
      setDraggedId(undefined);
    };
    document.addEventListener('pointermove', move);
    document.addEventListener('pointerup', end);
    document.addEventListener('pointercancel', end);
    return () => {
      document.removeEventListener('pointermove', move);
      document.removeEventListener('pointerup', end);
      document.removeEventListener('pointercancel', end);
    };
  }, [draggedId, items, moveBefore]);

  return {
    /**
    What a tile's root takes while the board is being arranged.
    */
    dragOf: (id: string): NonNullable<TileFrame['arranging']>['drag'] => ({
      'data-placement': id,
      'data-arranging': true,
      ...(draggedId === id && { 'data-dragging': true }),
      onPointerDown: (event) => {
        const { target, pointerType, button } = event;
        const isOwn = target instanceof Element && target.closest(OWN) !== null;
        if (pointerType !== 'mouse' || button !== 0 || isOwn) return;
        pressed.current = { id, x: event.clientX, y: event.clientY };
      },
      onPointerMove: (event) => {
        const from = pressed.current;
        const isWaiting = draggedId === undefined && from?.id === id;
        if (isWaiting && Math.hypot(event.clientX - from.x, event.clientY - from.y) >= SLOP) {
          setDraggedId(id);
        }
      },
      onPointerUp: () => {
        pressed.current = undefined;
      },
    }),
    /**
    Starts dragging a tile at once: what its grip does when pressed.
    */
    grabOf: (id: string) => (event: ReactPointerEvent) => {
      event.preventDefault();
      setDraggedId(id);
    },
  };
}
