import { vi } from 'vitest';

/*
jsdom has no layout, so this draws one. A list is `room` tall. Its rows box
takes all of it, less the "+N more" line and a gap when the line is drawn
after it. A row is 40 tall, one under another, or two across when the rows
are cards (a line of cards is as tall as its tallest, 40 here). The line is
24 tall and sits under the rows box. `heights` gives each row its own
height instead (one under another). With `canGrow` the box holding the list
grows to whatever height the list asks for, as a tile on a phone does.
*/
/**
How tall a row is.
*/
export const fitRow = 40;
/**
How tall the "+N more" line is.
*/
export const fitLine = 24;
/**
The gap between the rows box and the line.
*/
export const fitGap = 8;
const row = fitRow;
const line = fitLine;
const gap = fitGap;

function isRows(element: Element) {
  return element.getAttribute('role') === 'list';
}

function hasLine(rows: Element) {
  return rows.nextElementSibling?.hasAttribute('data-more') === true;
}

/**
How the drawn layout differs from one row under another.
*/
export interface FitLayout {
  /**
  Rows side by side, as cards.
  */
  readonly across?: number;
  /**
  Each row's own height, one under another.
  */
  readonly heights?: readonly number[] | undefined;
  /**
  The box holding the list grows to the height the list asks for.
  */
  readonly canGrow?: boolean;
}

/**
Draws FitList's layout in jsdom: call it before rendering. Restore with
vi.restoreAllMocks().
*/
export function fitLayout(room: number, { across = 1, heights, canGrow = false }: FitLayout = {}) {
  const rowsRoom = (rows: Element) => Math.max(0, room - (hasLine(rows) ? line + gap : 0));
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    return isRows(this) ? rowsRoom(this) : room;
  });
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: HTMLElement,
  ) {
    const parent = this.parentElement;
    if (parent && this.dataset['more'] !== undefined) {
      const rows = this.previousElementSibling;
      const top = rows ? rowsRoom(rows) + gap : 0;
      return { top, bottom: top + line, height: line } as DOMRect;
    }
    if (parent && this.getAttribute('role') === 'listitem') {
      const index = [...parent.children].indexOf(this);
      if (heights) {
        const top = heights.slice(0, index).reduce((sum, height) => sum + height, 0);
        const height = heights[index] ?? row;
        return { top, bottom: top + height, height } as DOMRect;
      }
      const place = Math.floor(index / across);
      return { top: place * row, bottom: place * row + row, height: row } as DOMRect;
    }
    // The line's height, a finger: drawn to be measured.
    if (this.style.height === 'var(--wall-touch)') {
      return { top: 0, bottom: line, height: line } as DOMRect;
    }
    const asked = this.querySelector<HTMLElement>('[style*="min-height"]');
    if (canGrow && asked && !isRows(this)) {
      const height = Math.max(room, Number(asked.style.minHeight.replace('px', '')));
      return { top: 0, bottom: height, height } as DOMRect;
    }
    const height = isRows(this) ? rowsRoom(this) : room;
    return { top: 0, bottom: height, height } as DOMRect;
  });
}

/**
Draws a list of posters in jsdom (FitList with cardWidth="poster"): its room is
`width` by `height`, and each card is a `caption` and the picture the plan
asks for. Call it before rendering. Restore with vi.restoreAllMocks().
*/
export function posterLayout(width: number, height: number, caption = 60) {
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    return isRows(this) ? width : 0;
  });
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    return isRows(this) ? height : 0;
  });
  vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    if (this.dataset['posterCard'] === undefined) return 0;
    const picture = this.parentElement?.style.getPropertyValue('--fit-poster-h') ?? '0px';
    return caption + Number(picture.replace('px', ''));
  });
}
