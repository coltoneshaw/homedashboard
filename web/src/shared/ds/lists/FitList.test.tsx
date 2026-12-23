import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Text } from '../base/Text';
import { Tile } from '../layout/Tile';
import { TileFrameContext } from '../layout/tileFrame';
import { TaskListBlock } from '../tasks/TaskListBlock';
import { FitList } from './FitList';

/*
jsdom has no layout, so this draws one. A list is `room` tall. Its rows box
takes all of it, less the "+N more" line and a gap when the line is drawn
after it. A row is 40 tall, one under another, or two across when the rows
are cards (a line of cards is as tall as its tallest, 40 here). The line is
24 tall and sits under the rows box. `heights` gives each row its own
height instead (one under another). With `canGrow` the box holding the list
grows to whatever height the list asks for, as a tile on a phone does.
*/
const row = 40;
const line = 24;
const gap = 8;

function isRows(element: Element) {
  return element.getAttribute('role') === 'list';
}

function hasLine(rows: Element) {
  return rows.nextElementSibling?.hasAttribute('data-more') === true;
}

interface Layout {
  readonly across?: number;
  readonly heights?: readonly number[] | undefined;
  readonly canGrow?: boolean;
}

function layout(room: number, { across = 1, heights, canGrow = false }: Layout = {}) {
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

afterEach(() => {
  vi.restoreAllMocks();
});

const lists = {
  rewards: ['Pick the movie', 'Stay up late', 'A day out', 'Spin the wheel'],
  grabs: ['Wash the car', 'Clear the gutters', 'Sweep the path'],
  jobs: ['Feed the dogs', 'Set the table', 'Sort the shoes', 'Tidy the toy bins', 'Bins'],
} as const;

// A tile made short on purpose: room for two rows and the line, for the line
// alone, for less than the line, for nothing, and for every row.
const twoRows = 2 * row + gap + line;
const cases = Object.entries(lists).flatMap(([list, items]) => [
  {
    list,
    items,
    room: twoRows,
    shown: items.slice(0, 2),
    line: `+${String(items.length - 2)} more`,
  },
  { list, items, room: line, shown: [], line: `${String(items.length)} ${list}` },
  { list, items, room: line / 2, shown: [], line: `${String(items.length)} ${list}` },
  { list, items, room: 0, shown: [], line: `${String(items.length)} ${list}` },
  { list, items, room: 400, shown: items, line: null },
]);

function expectList(shown: readonly string[], words: string | null) {
  const list = screen.getByRole('list', { name: 'The list' });
  expect(
    within(list)
      .queryAllByRole('listitem')
      .map((item) => item.textContent),
  ).toEqual(shown);
  if (words) expect(screen.getByText(words)).toBeVisible();
  else expect(screen.queryByText(/more$/)).toBeNull();
}

describe('a list in a tile shows whole rows and says what it left out', () => {
  it.each(cases)(
    '$list in $room shows $shown.length rows and "$line"',
    ({ list, items, room, shown, line: words }) => {
      layout(room);
      renderUi(
        <FitList label="The list" noun={list} items={items} keyOf={(item) => item}>
          {(item) => <Text>{item}</Text>}
        </FitList>,
      );
      expectList(shown, words);
    },
  );

  // Cards two across: a whole line of cards is kept, a line is given up for "+N more".
  it.each([
    { room: 2 * row + gap + line, shown: lists.jobs.slice(0, 4), words: '+1 more' },
    { room: 2 * row, shown: lists.jobs.slice(0, 2), words: '+3 more' },
    { room: row + gap + line, shown: lists.jobs.slice(0, 2), words: '+3 more' },
    { room: 3 * row, shown: lists.jobs, words: null },
  ])('cards two across in $room show $shown.length and "$words"', ({ room, shown, words }) => {
    layout(room, { across: 2 });
    renderUi(
      <FitList label="The list" noun="jobs" items={lists.jobs} keyOf={(item) => item} isCards>
        {(item) => <Text>{item}</Text>}
      </FitList>,
    );
    expectList(shown, words);
  });

  // Narrow cards, three across: only whole rows show. With room for one row and
  // part of the next, the part row is given up for the line.
  it.each([
    { room: 3 * row, shown: lists.jobs, words: null },
    { room: 2 * row - 4, shown: lists.jobs.slice(0, 3), words: '+2 more' },
    { room: row + gap + line, shown: lists.jobs.slice(0, 3), words: '+2 more' },
    { room: line, shown: [], words: '5 jobs' },
  ])(
    'narrow cards three across in $room show $shown.length and "$words"',
    ({ room, shown, words }) => {
      layout(room, { across: 3 });
      renderUi(
        <FitList
          label="The list"
          noun="jobs"
          items={lists.jobs}
          keyOf={(item) => item}
          isCards
          cardWidth="narrow"
        >
          {(item) => <Text>{item}</Text>}
        </FitList>,
      );
      expectList(shown, words);
      const list = screen.getByRole('list', { name: 'The list' });
      expect(list).toHaveAttribute('data-narrow');
      // The line is drawn after the clipped box, never inside it.
      if (words) expect(within(list).queryByText(words)).toBeNull();
    },
  );

  it.each([
    { cardWidth: 'wide' as const, isCards: true, isNarrow: false },
    { cardWidth: 'narrow' as const, isCards: true, isNarrow: true },
    { cardWidth: 'narrow' as const, isCards: false, isNarrow: false },
  ])(
    'cards $cardWidth (cards: $isCards) are narrow: $isNarrow',
    ({ cardWidth, isCards, isNarrow }) => {
      layout(400);
      renderUi(
        <FitList
          label="The list"
          noun="jobs"
          items={lists.jobs}
          keyOf={(item) => item}
          isCards={isCards}
          cardWidth={cardWidth}
        >
          {(item) => <Text>{item}</Text>}
        </FitList>,
      );
      expect(screen.getByRole('list', { name: 'The list' }).dataset['narrow'] !== undefined).toBe(
        isNarrow,
      );
    },
  );

  it('opens what holds every row from the line, which says what it opens', async () => {
    layout(row + gap + line);
    const onMore = vi.fn();
    renderUi(
      <FitList
        label="The list"
        noun="jobs up for grabs"
        items={lists.grabs}
        keyOf={(item) => item}
        onMore={onMore}
      >
        {(item) => <Text>{item}</Text>}
      </FitList>,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Show all 3 jobs up for grabs' }));
    expect(onMore).toHaveBeenCalledOnce();
  });

  it('is Up for grabs: whole jobs, then a line to its sheet', async () => {
    layout(twoRows);
    const onOpen = vi.fn();
    renderUi(
      <TaskListBlock
        kind="grabs"
        tasks={lists.grabs.map((title) => ({ id: title, title, isDone: false, stars: 1 }))}
        onToggle={vi.fn()}
        onOpen={onOpen}
      />,
    );
    expect(screen.getByText('Wash the car')).toBeVisible();
    expect(screen.getByText('Clear the gutters')).toBeVisible();
    expect(screen.queryByText('Sweep the path')).toBeNull();
    await userEvent.click(screen.getByRole('button', { name: 'Show all 3 jobs up for grabs' }));
    expect(onOpen).toHaveBeenCalledOnce();
  });
});

describe('a tile on a board fades out at its foot when what is in it is taller', () => {
  it.each([
    { name: 'taller than its box', content: 900, box: 300, isOver: true },
    { name: 'fits its box', content: 200, box: 300, isOver: false },
  ])('$name: fade $isOver', ({ content, box, isOver }) => {
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockReturnValue(content);
    vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(box);
    renderUi(
      <TileFrameContext value={{ size: '2x1' }}>
        <Tile label="Rewards">
          <Text>Pick the movie</Text>
        </Tile>
      </TileFrameContext>,
    );
    const body = screen.getByText('Pick the movie').closest('[data-over]');
    if (isOver) expect(body).not.toBeNull();
    else expect(body).toBeNull();
  });
});

// The floor: a list keeps the height of its first rows, three where its tile
// grows with what is in it and one where something fixes the tile's height,
// with a finger of room for the line when the floor cannot hold every row.
// Where the room cannot hold a row and its line, there is no floor: the list
// shows no row, and the layout report counts it as empty.
describe('a list keeps a floor of whole rows', () => {
  it.each([
    {
      name: 'a tile that grows',
      room: 0,
      canGrow: true,
      grid: false,
      items: lists.jobs,
      heights: undefined,
      floor: 3 * row,
      list: 3 * row + line,
    },
    {
      name: 'rows of unequal height',
      room: 0,
      canGrow: true,
      grid: false,
      items: lists.jobs,
      heights: [40, 80, 40, 40, 40],
      floor: 160,
      list: 160 + line,
    },
    {
      name: 'a tile that grows, two rows',
      room: 0,
      canGrow: true,
      grid: false,
      items: lists.jobs.slice(0, 2),
      heights: undefined,
      floor: 2 * row,
      list: 2 * row,
    },
    {
      name: 'a fixed tile in a grid of auto rows',
      room: 100,
      canGrow: false,
      grid: true,
      items: lists.jobs,
      heights: undefined,
      floor: row,
      list: row + line,
    },
    {
      name: 'a fixed tile shorter than a row and its line',
      room: 50,
      canGrow: false,
      grid: false,
      items: lists.jobs,
      heights: undefined,
      floor: 0,
      list: 0,
    },
  ])('$name keeps $floor px', ({ room, canGrow, grid, items, heights, floor, list }) => {
    layout(room, { canGrow, heights });
    const fitList = (
      <FitList label="The list" noun="jobs" items={items} keyOf={(item) => item}>
        {(item) => <Text>{item}</Text>}
      </FitList>
    );
    renderUi(
      grid ? <div style={{ display: 'grid', gridAutoRows: 'auto' }}>{fitList}</div> : fitList,
    );
    const box = screen.getByRole('list', { name: 'The list' });
    expect(box.style.minHeight).toBe(floor > 0 ? `${String(floor)}px` : '');
    expect(box.parentElement?.style.minHeight).toBe(list > 0 ? `${String(list)}px` : '');
  });
});
