import { useEffect, useRef, useState } from 'react';
import type { TileFrame } from '@/shared/ds';
import classes from './ArrangeControls.module.css';
import type { BoardLayout } from './boardStore';

/**
How far a mouse moves with the button down before a tile counts as being
dragged, so a click on something inside it is still a click.
*/
const SLOP = 8;

/**
What must not start a drag when pressed: anything that does something of its
own, except the press that picks the tile, which is the whole tile.
*/
const OWN = 'button, a, input, textarea, select, label, [data-own-drag]';

function isOwn(target: EventTarget): boolean {
  if (!(target instanceof Element)) return false;
  const own = target.closest(OWN);
  return own instanceof HTMLElement ? own.dataset['pick'] === undefined : own !== null;
}

/**
A lifted copy of the tile being carried, beside it in the grid so it keeps
the wall's colors, that follows the pointer. Returns a way to move it and a
way to take it away.
*/
function liftCopy(id: string, x: number, y: number) {
  const tile = document.querySelector<HTMLElement>(`[data-placement="${CSS.escape(id)}"]`);
  if (!tile?.parentElement) return undefined;
  const box = tile.getBoundingClientRect();
  const copy = tile.cloneNode(true);
  if (!(copy instanceof HTMLElement)) return undefined;
  for (const name of ['data-placement', 'data-picked', 'data-resting', 'data-dragging']) {
    copy.removeAttribute(name);
  }
  copy.setAttribute('aria-hidden', 'true');
  copy.inert = true;
  copy.classList.add(classes['lifted'] ?? '');
  Object.assign(copy.style, {
    left: `${box.left}px`,
    top: `${box.top}px`,
    width: `${box.width}px`,
    height: `${box.height}px`,
  });
  const place = (atX: number, atY: number) => {
    copy.style.transform = `translate(${atX - x}px, ${atY - y}px) rotate(-1.2deg) scale(1.03)`;
  };
  place(x, y);
  tile.parentElement.append(copy);
  return {
    place,
    drop: () => {
      copy.remove();
    },
  };
}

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
the board always shows what letting go would leave: that place is a light
tinted slot, and a lifted copy of the tile follows the pointer. A mouse
drags any tile by any part of it that does nothing of its own; a finger
drags only the picked tile, by the whole of it, so the board still scrolls
under a finger anywhere else. A tile held near the top or bottom edge
scrolls the board, so it can be carried past the fold. A tile let go is
handed to `onDrop`, and the press that ends a drag is not also a tap.
*/
export function useTileDrag(
  layout: BoardLayout,
  { pickedId, onDrop }: { pickedId: string | undefined; onDrop: (id: string) => void },
) {
  const [draggedId, setDraggedId] = useState<string>();
  const pressed = useRef<{ id: string; x: number; y: number }>(undefined);
  // True from the end of a drag until the next press, so the tap the browser
  // sends after letting go does not pick or put down the tile.
  const dropped = useRef(false);
  const lifted = useRef<ReturnType<typeof liftCopy>>(undefined);
  const dropTo = useRef(onDrop);
  useEffect(() => {
    dropTo.current = onDrop;
  });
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
      lifted.current?.place(event.clientX, event.clientY);
      displace(event.clientX, event.clientY);
    };
    const end = () => {
      pressed.current = undefined;
      lastOver.current = undefined;
      point.current = undefined;
      dropped.current = true;
      setDraggedId(undefined);
      dropTo.current(draggedId);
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

  // The lifted copy lives as long as the drag, through every reorder under it.
  useEffect(() => {
    if (draggedId === undefined) return;
    const from = pressed.current ?? point.current;
    lifted.current = from ? liftCopy(draggedId, from.x, from.y) : undefined;
    return () => {
      lifted.current?.drop();
      lifted.current = undefined;
    };
  }, [draggedId]);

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
        dropped.current = false;
        const canCarry = pointerType === 'mouse' ? button === 0 : pickedId === id;
        if (!canCarry || isOwn(target)) return;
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
    True when the tap that has just come is the end of a drag, and so is not a tap.
    */
    wasDragged: () => {
      const wasDrag = dropped.current;
      dropped.current = false;
      return wasDrag;
    },
  };
}
