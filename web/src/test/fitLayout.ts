import { vi } from 'vitest';

/*
jsdom has no layout, so this draws one. A list is `room` tall. Its rows box
takes all of it, less the "+N more" line and a gap when the line is drawn
after it. A row is 40 tall, one under another, or two across when the rows
are cards (a line of cards is as tall as its tallest, 40 here). The line is
24 tall and sits under the rows box.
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
Draws FitList's layout in jsdom: call it before rendering. Restore with
vi.restoreAllMocks().
*/
export function fitLayout(room: number, across = 1) {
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
      const place = Math.floor([...parent.children].indexOf(this) / across);
      return { top: place * row, bottom: place * row + row, height: row } as DOMRect;
    }
    const height = isRows(this) ? rowsRoom(this) : room;
    return { top: 0, bottom: height, height } as DOMRect;
  });
}
