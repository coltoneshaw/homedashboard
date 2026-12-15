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
How close to the top or bottom edge, in pixels, a dragged tile starts the
board scrolling, and the most it scrolls in one frame.
*/
const EDGE = 96;
const PULL = 18;

/**
Everything that can scroll the board a tile is on, nearest first and the
page last. A board can sit inside more than one thing that scrolls.
*/
function scrollersOf(id: string): Element[] {
  const page = document.scrollingElement ?? document.documentElement;
  const found: Element[] = [];
  const tile = document.querySelector(`[data-placement="${CSS.escape(id)}"]`);
  for (let element = tile?.parentElement; element; element = element.parentElement) {
    if (element === page || element === document.body) break;
    const { overflowY } = getComputedStyle(element);
    const canScroll = overflowY === 'auto' || overflowY === 'scroll';
    if (canScroll && element.scrollHeight > element.clientHeight) found.push(element);
  }
  return [...found, page];
}

/**
The top and bottom of what can be seen of a scroller, in the window.
*/
function edgesOf(scroller: Element): { top: number; bottom: number } {
  if (scroller === (document.scrollingElement ?? document.documentElement)) {
    return { top: 0, bottom: window.innerHeight };
  }
  const box = scroller.getBoundingClientRect();
  return { top: Math.max(box.top, 0), bottom: Math.min(box.bottom, window.innerHeight) };
}

/**
How far to scroll this frame for a pointer at y: nothing away from the
edges, up to PULL at one, negative towards the top.
*/
function pullOf(y: number, top: number, bottom: number): number {
  if (y < top + EDGE) return -Math.ceil((PULL * Math.min(top + EDGE - y, EDGE)) / EDGE);
  if (y > bottom - EDGE) return Math.ceil((PULL * Math.min(y - (bottom - EDGE), EDGE)) / EDGE);
  return 0;
}

/**
Dragging tiles into a new order, by mouse or by finger. The tile being
dragged takes the place of whichever tile it is dragged onto, at once, so
the board always shows what letting go would leave. A mouse drags a tile by
any part of it that does nothing of its own; a finger drags it by its grip,
so the board still scrolls under a finger anywhere else. A tile held near
the top or bottom edge scrolls the board, so it can be carried past the fold.
*/
export function useTileDrag(layout: BoardLayout) {
  const [draggedId, setDraggedId] = useState<string>();
  const pressed = useRef<{ id: string; x: number; y: number }>(undefined);
  // The tile last displaced. It is not displaced again until the pointer has
  // been somewhere else, or two tiles of different shapes would swap back and forth.
  const lastOver = useRef<string>(undefined);
  // Where the pointer last was. It outlives each reorder, so the tile under a
  // finger that is held still is found again after the board scrolls beneath it.
  const point = useRef<{ x: number; y: number }>(undefined);
  const { items, moveBefore } = layout;

  useEffect(() => {
    if (draggedId === undefined) return;
    let frame = 0;
    const displace = (x: number, y: number) => {
      const overId = tileAt(x, y);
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
    // Held near the top or bottom edge, the board scrolls under the tile,
    // faster the nearer the edge, so a tile can be carried past what fits
    // on the screen.
    const scroll = () => {
      frame = requestAnimationFrame(scroll);
      const at = point.current;
      if (!at) return;
      // The nearest thing that still has somewhere to go takes the scroll.
      for (const scroller of scrollersOf(draggedId)) {
        const { top, bottom } = edgesOf(scroller);
        const speed = pullOf(at.y, top, bottom);
        if (speed === 0) continue;
        const before = scroller.scrollTop;
        scroller.scrollTop = before + speed;
        if (scroller.scrollTop !== before) {
          displace(at.x, at.y);
          return;
        }
      }
    };
    const move = (event: PointerEvent) => {
      point.current = { x: event.clientX, y: event.clientY };
      displace(event.clientX, event.clientY);
    };
    const end = () => {
      pressed.current = undefined;
      lastOver.current = undefined;
      point.current = undefined;
      setDraggedId(undefined);
    };
    frame = requestAnimationFrame(scroll);
    document.addEventListener('pointermove', move);
    document.addEventListener('pointerup', end);
    document.addEventListener('pointercancel', end);
    return () => {
      cancelAnimationFrame(frame);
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
      point.current = { x: event.clientX, y: event.clientY };
      setDraggedId(id);
    },
  };
}
