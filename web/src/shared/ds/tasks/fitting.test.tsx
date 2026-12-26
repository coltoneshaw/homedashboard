import { act } from 'react';
import { screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushMeasures } from '@/shared/ds/layout/measureQueue';
import { renderUi } from '@/test/renderUi';
import { PersonCard } from '../people/PersonCard';

/*
jsdom has no layout, so this draws one, the way FitList is laid out: the list
is `room` tall, its rows box takes all of it less the "+N more" line (24) and
a gap (8) when the line is drawn after it, and each row is `height` tall, one
under another. Rows twice as tall are names that wrap to two lines.
*/
const line = 24;
const gap = 8;

function isRows(element: Element) {
  return element.getAttribute('role') === 'list';
}

function layout(room: number, height: () => number) {
  const rowsRoom = (rows: Element) =>
    Math.max(
      0,
      room - (rows.nextElementSibling?.hasAttribute('data-more') === true ? line + gap : 0),
    );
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
      const place = [...parent.children].indexOf(this);
      return {
        top: place * height(),
        bottom: (place + 1) * height(),
        height: height(),
      } as DOMRect;
    }
    const box = isRows(this) ? rowsRoom(this) : room;
    return { top: 0, bottom: box, height: box } as DOMRect;
  });
}

afterEach(() => {
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

const names = ['Bins', 'Dishes', 'Laundry', 'Dogs'];
const todos = names.map((name) => ({ id: name, title: name, isDone: false }));

function expectRows(shown: readonly string[], more: string | null) {
  for (const name of names) {
    const label = screen.queryByText(name);
    if (shown.includes(name)) expect(label).toBeVisible();
    else expect(label).toBeNull();
  }
  if (more) expect(screen.getByText(more)).toBeVisible();
  else expect(screen.queryByText(/more$/)).toBeNull();
}

describe('a person card fits its tile', () => {
  // Rows are 40 tall, or 80 when every name wraps to two lines.
  it.each([
    { room: 400, row: 40, shown: names, more: null },
    { room: 160, row: 40, shown: names, more: null },
    { room: 152, row: 40, shown: ['Bins', 'Dishes', 'Laundry'], more: '+1 more' },
    { room: 112, row: 40, shown: ['Bins', 'Dishes'], more: '+2 more' },
    { room: 72, row: 40, shown: ['Bins'], more: '+3 more' },
    { room: 24, row: 40, shown: [], more: '4 to-dos' },
    { room: 0, row: 40, shown: [], more: '4 to-dos' },
    { room: 340, row: 80, shown: names, more: null },
    { room: 260, row: 80, shown: ['Bins', 'Dishes'], more: '+2 more' },
    { room: 120, row: 80, shown: ['Bins'], more: '+3 more' },
  ])('in $room with rows $row tall shows $shown and $more', ({ room, row, shown, more }) => {
    layout(room, () => row);
    renderUi(<PersonCard name="Fi" color="green" todos={todos} onToggle={vi.fn()} />);
    expectRows(shown, more);
  });

  it('keeps its goal under the list, whatever fits', () => {
    layout(72, () => 40);
    renderUi(
      <PersonCard
        name="Fi"
        color="green"
        todos={todos}
        onToggle={vi.fn()}
        goal="Read 20 books"
        goalDrawing={<p>Goal drawing</p>}
      />,
    );
    expectRows(['Bins'], '+3 more');
    expect(screen.getByText('Read 20 books')).toBeVisible();
    expect(screen.getByText('Goal drawing')).toBeVisible();
  });
});

describe('a person card whose rows grow after it settled', () => {
  it('measures again and leaves out the rows that no longer fit', () => {
    // The list keeps its size; a font arrives and every row is twice as tall.
    let row = 40;
    const callbacks: (() => void)[] = [];
    vi.stubGlobal(
      'ResizeObserver',
      class {
        observe = vi.fn();
        unobserve = vi.fn();
        disconnect = vi.fn();
        constructor(callback: () => void) {
          callbacks.push(callback);
        }
      },
    );
    let size = 0;
    vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockImplementation(() => size);
    layout(170, () => row);
    renderUi(<PersonCard name="Fi" color="green" todos={todos} onToggle={vi.fn()} />);
    expectRows(names, null);
    row = 80;
    size = 1;
    act(() => {
      for (const callback of callbacks) callback();
    });
    act(flushMeasures);
    expectRows(['Bins'], '+3 more');
  });
});
