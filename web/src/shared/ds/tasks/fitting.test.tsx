import { act } from 'react';
import { screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { PersonCard } from '../people/PersonCard';
import { TaskListBlock } from './TaskListBlock';

/*
jsdom has no layout. Every box is `box` tall and the nth child of a box is 40
tall, sitting under the ones before it, and the "+N more" line is 24 tall.
*/
const row = 40;
const line = 24;

function layout(box: number) {
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(box);
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: HTMLElement,
  ) {
    const place = this.parentElement ? [...this.parentElement.children].indexOf(this) : -1;
    const height = this.dataset['more'] === undefined ? row : line;
    return { top: 0, bottom: place < 0 ? box : place * row + height, height } as DOMRect;
  });
}

afterEach(() => {
  vi.restoreAllMocks();
});

const names = ['Bins', 'Dishes', 'Laundry', 'Dogs'];
const todos = names.map((name) => ({ id: name, title: name, isDone: false }));

const sizes = [
  { box: 0, shown: names, more: null },
  { box: 400, shown: names, more: null },
  { box: 320, shown: names, more: null },
  { box: 247, shown: names, more: null },
  { box: 200, shown: names, more: null },
  { box: 160, shown: names, more: null },
  { box: 144, shown: ['Bins', 'Dishes', 'Laundry'], more: '+1 more' },
  { box: 130, shown: ['Bins', 'Dishes'], more: '+2 more' },
  { box: 120, shown: ['Bins', 'Dishes'], more: '+2 more' },
  { box: 64, shown: ['Bins'], more: '+3 more' },
  { box: 40, shown: ['Bins'], more: '+3 more' },
];

// Up for grabs goes through FitList, which never cuts a row: with room for
// the line and no row, the line shows alone.
const listSizes = sizes.map((size) =>
  size.box === 40 ? { box: 40, shown: [], more: '+4 more' } : size,
);

function expectRows(shown: string[], more: string | null) {
  for (const name of names) {
    const label = screen.queryByText(name);
    if (shown.includes(name)) expect(label).toBeVisible();
    else expect(label).toBeNull();
  }
  if (more) expect(screen.getByText(more)).toBeVisible();
  else expect(screen.queryByText(/more$/)).toBeNull();
}

describe('lists on Today that fit their tile', () => {
  it.each(listSizes)('Up for grabs in $box shows $shown and $more', ({ box, shown, more }) => {
    layout(box);
    renderUi(
      <TaskListBlock
        kind="grabs"
        tasks={todos.map((todo) => ({ ...todo, stars: 1 }))}
        onToggle={vi.fn()}
      />,
    );
    expectRows(shown, more);
  });

  it.each(sizes)('a person card in $box shows $shown and $more', ({ box, shown, more }) => {
    layout(box);
    renderUi(<PersonCard name="Fi" color="green" todos={todos} onToggle={vi.fn()} />);
    expectRows(shown, more);
  });
});

describe('a person card with a goal', () => {
  const drawing = <p>Goal drawing</p>;
  // Where every job fits the goal stays whole. Where one does not, the drawing and the
  // goal's line go before a job is left out (jsdom cannot say how much room they gave back).
  it.each([
    { box: 400, drawing: true, goal: true, jobs: ['Bins', 'Dishes', 'Laundry', 'Dogs'] },
    { box: 120, drawing: false, goal: false, jobs: ['Bins', 'Dishes'] },
    { box: 64, drawing: false, goal: false, jobs: ['Bins'] },
  ])(
    'in $box keeps the drawing: $drawing and the line: $goal',
    ({ box, drawing: hasDrawing, goal, jobs }) => {
      layout(box);
      renderUi(
        <PersonCard
          name="Fi"
          color="green"
          todos={todos}
          onToggle={vi.fn()}
          goal="Read 20 books"
          goalDrawing={drawing}
        />,
      );
      expect(screen.queryByText('Goal drawing') !== null).toBe(hasDrawing);
      expect(screen.queryByText('Read 20 books') !== null).toBe(goal);
      for (const job of names) expect(screen.queryByText(job) !== null).toBe(jobs.includes(job));
    },
  );
});

describe('a person card whose job names wrap to two lines', () => {
  // Rows are 80 tall here. The list box is `room` tall (a tile 200, 250, 300 or 400
  // square, or a 2x1 shape, less its head and foot). A row is drawn whole or not at
  // all, and "+N more" counts what is left, under the last row shown.
  it.each([
    { tile: '2x1', room: 110, shown: ['Bins'], more: '+3 more' },
    { tile: '200 square', room: 100, shown: ['Bins'], more: '+3 more' },
    { tile: '250 square', room: 170, shown: ['Bins'], more: '+3 more' },
    { tile: '300 square', room: 260, shown: ['Bins', 'Dishes'], more: '+2 more' },
    { tile: '400 square', room: 340, shown: names, more: null },
  ])('in a $tile tile ($room left) shows $shown and $more', ({ room, shown, more }) => {
    vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(room);
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
      this: HTMLElement,
    ) {
      const place = this.parentElement ? [...this.parentElement.children].indexOf(this) : -1;
      const isLine = this.dataset['more'] !== undefined;
      const height = isLine ? line : 80;
      return { top: 0, bottom: place < 0 ? room : place * 80 + height, height } as DOMRect;
    });
    renderUi(<PersonCard name="Fi" color="green" todos={todos} onToggle={vi.fn()} />);
    expectRows(shown, more);
  });
});

describe('a person card whose rows grow after it settled', () => {
  it('measures again and leaves out the row that no longer fits', () => {
    // The box keeps its size; a font arrives and every row is twice as tall.
    let rowHeight = 40;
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
    vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(170);
    vi.spyOn(HTMLElement.prototype, 'offsetHeight', 'get').mockImplementation(() => rowHeight);
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
      this: HTMLElement,
    ) {
      const place = this.parentElement ? [...this.parentElement.children].indexOf(this) : -1;
      const height = this.dataset['more'] === undefined ? rowHeight : line;
      return { top: 0, bottom: place < 0 ? 170 : place * rowHeight + height, height } as DOMRect;
    });
    renderUi(<PersonCard name="Fi" color="green" todos={todos} onToggle={vi.fn()} />);
    // The box reports its size once on being watched; that is not a change.
    act(() => {
      for (const callback of callbacks) callback();
    });
    expectRows(names, null);
    rowHeight = 80;
    act(() => {
      for (const callback of callbacks) callback();
    });
    expectRows(['Bins'], '+3 more');
  });
});
