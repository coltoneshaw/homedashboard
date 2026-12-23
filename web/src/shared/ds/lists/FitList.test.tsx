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
24 tall and sits under the rows box.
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

function layout(room: number, across = 1) {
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
    layout(room, 2);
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
      layout(room, 3);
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
// grows with what is in it (no board, or a board whose rows are as tall as
// their tiles) and one where the board fixes the tile's height. The line's
// room is kept when the floor cannot hold every row.
describe('a list keeps a floor of whole rows', () => {
  it.each([
    { board: 'none', rows: undefined, items: lists.jobs, floor: 3 * row, hasLine: true },
    { board: 'content', rows: 'auto', items: lists.jobs, floor: 3 * row, hasLine: true },
    {
      board: 'growing',
      rows: 'minmax(200px, min-content)',
      items: lists.jobs,
      floor: 3 * row,
      hasLine: true,
    },
    { board: 'fixed', rows: '200px', items: lists.jobs, floor: row, hasLine: true },
    {
      board: 'none, two rows',
      rows: undefined,
      items: lists.jobs.slice(0, 2),
      floor: 2 * row,
      hasLine: false,
    },
  ])('on $board keeps $floor px', ({ rows, items, floor, hasLine }) => {
    layout(0);
    const list = (
      <FitList label="The list" noun="jobs" items={items} keyOf={(item) => item}>
        {(item) => <Text>{item}</Text>}
      </FitList>
    );
    renderUi(
      rows === undefined ? list : <div style={{ display: 'grid', gridAutoRows: rows }}>{list}</div>,
    );
    const box = screen.getByRole('list', { name: 'The list' });
    expect(box.style.minHeight).toBe(`${String(floor)}px`);
    expect(box.parentElement?.style.minHeight).toBe(
      hasLine
        ? `calc(${String(floor)}px + var(--mantine-spacing-xs) + var(--wall-touch))`
        : `${String(floor)}px`,
    );
  });
});
