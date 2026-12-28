import { act, fireEvent, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import {
  fitLayout as layout,
  fitRow as row,
  fitLine as line,
  fitGap as gap,
  posterLayout,
} from '@/test/fitLayout';
import { stubResizeObservers } from '@/test/resizeObservers';
import { renderUi } from '@/test/renderUi';
import { Text } from '../base/Text';
import { Tile } from '../layout/Tile';
import { TileFrameContext } from '../layout/tileFrame';
import { TaskListBlock } from '../tasks/TaskListBlock';
import { TickRow } from '../tasks/TickRow';
import { FitCard, FitList, FitPoster } from './FitList';
import { ListRow } from './ListRow';
import { RowList } from './RowList';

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

  // Spread over its room, it keeps the same whole rows and the same line: the
  // spread only places the rows that were kept.
  it.each(cases)(
    'spread, $list in $room shows $shown.length rows and "$line"',
    ({ list, items, room, shown, line: words }) => {
      layout(room);
      renderUi(
        <FitList label="The list" noun={list} items={items} keyOf={(item) => item} isSpread>
          {(item) => <Text>{item}</Text>}
        </FitList>,
      );
      expectList(shown, words);
      expect(screen.getByRole('list', { name: 'The list' })).toHaveAttribute('data-spread', 'true');
    },
  );

  // Rows the caller holds that are not in the list are counted in the one line.
  // Today while arranging at 1440x900: the list was 85.8 px, clientHeight said 86,
  // and with a pixel of slack a row ending at 87 was kept, 1.2 px cut at the edge.
  // The room is the box's height to the fraction, as its edge clips.
  it.each([
    { name: 'a row 1.2 px past a fractional edge', short: 1.2, count: 1, words: '+3 more' },
    { name: 'a row 0.5 px past it', short: 0.5, count: 2, words: '+2 more' },
  ])('$name: $count rows', ({ short, count, words }) => {
    layout(2 * row + gap + line - short);
    // clientHeight rounds the drawn height, as a browser does.
    vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockImplementation(function (
      this: HTMLElement,
    ) {
      return Math.round(this.getBoundingClientRect().height);
    });
    renderUi(
      <FitList label="The list" noun="rewards" items={lists.rewards} keyOf={(item) => item}>
        {(item) => <Text>{item}</Text>}
      </FitList>,
    );
    expectList(lists.rewards.slice(0, count), words);
  });

  it.each([
    { name: 'rows left out and more unlisted', room: twoRows, unlisted: 3, words: '+5 more' },
    { name: 'all shown and more unlisted', room: 400, unlisted: 3, words: '+3 more' },
    { name: 'all shown and none unlisted', room: 400, unlisted: 0, words: null },
  ])('with $name the line says "$words"', ({ room, unlisted, words }) => {
    layout(room);
    renderUi(
      <FitList
        label="The list"
        noun="rewards"
        items={lists.rewards}
        keyOf={(item) => item}
        unlisted={unlisted}
      >
        {(item) => <Text>{item}</Text>}
      </FitList>,
    );
    if (words) expect(screen.getByText(words)).toBeVisible();
    else expect(screen.queryByText(/more$/)).toBeNull();
  });

  it.each([
    { name: 'rows left out', room: twoRows, unlisted: 0, told: 2 },
    { name: 'rows left out and more unlisted', room: twoRows, unlisted: 3, told: 5 },
    { name: 'every row shown', room: 400, unlisted: 0, told: 0 },
  ])('with $name onHidden is told $told and no line is drawn', ({ room, unlisted, told }) => {
    layout(room);
    const onHidden = vi.fn<(count: number) => void>();
    renderUi(
      <FitList
        label="The list"
        noun="rewards"
        items={lists.rewards}
        keyOf={(item) => item}
        unlisted={unlisted}
        onHidden={onHidden}
      >
        {(item) => <Text>{item}</Text>}
      </FitList>,
    );
    expect(onHidden).toHaveBeenLastCalledWith(told);
    expect(new Set(onHidden.mock.calls.map(([count]) => count)).size).toBe(
      onHidden.mock.calls.length,
    );
    expect(screen.queryByText(/more$|rewards$/)).toBeNull();
  });

  // What it lacks to show every row, measured with every row drawn and no
  // line, so a tile on a fitted board can take the rows that cover it.
  it.each([
    { room: twoRows, need: '48' },
    { room: 0, need: '160' },
    { room: 400, need: undefined },
  ])('in $room says it lacks $need px', ({ room, need }) => {
    layout(room);
    renderUi(
      <FitList label="The list" noun="rewards" items={lists.rewards} keyOf={(item) => item}>
        {(item) => <Text>{item}</Text>}
      </FitList>,
    );
    expect(screen.getByRole('list', { name: 'The list' }).dataset['need']).toBe(need);
  });

  // What it lacks to show even its first row and the line under it, only when
  // it shows none: a fitted board then draws the tile at a taller size it
  // offers (planBoard's floors). A first row that fits only without the line
  // still asks.
  it.each([
    { room: 0, first: String(row + gap + line) },
    { room: line, first: String(row + gap) },
    { room: row + gap, first: String(line) },
    { room: twoRows, first: undefined },
  ])('in $room says it lacks $first px for its first row', ({ room, first }) => {
    layout(room);
    renderUi(
      <FitList label="The list" noun="rewards" items={lists.rewards} keyOf={(item) => item}>
        {(item) => <Text>{item}</Text>}
      </FitList>,
    );
    expect(screen.getByRole('list', { name: 'The list' }).dataset['first']).toBe(first);
  });

  // With room for no row whole, the first row is shown shortened (its label on
  // two lines, whole on hover, no detail) when that fits, then "+N more"; else
  // the count alone.
  it.each([
    {
      name: 'fits shortened',
      short: row,
      shown: ['Plan the birthday surprises'],
      words: '+2 more',
    },
    { name: 'does not fit even shortened', short: 3 * row, shown: [], words: '3 to-dos' },
    // Its row fits, but the line under it would be cut at the list's foot.
    { name: 'leaves no room for its line', short: row, cut: true, shown: [], words: '3 to-dos' },
  ])('a first row that $name', ({ short, shown, words, cut = false }) => {
    layout(row + gap + line);
    if (cut) {
      vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(function (
        this: HTMLElement,
      ) {
        return this.querySelector(':scope > [role=list]') ? row + gap + line + 8 : 0;
      });
    }
    const spy = vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect');
    const base = spy.getMockImplementation();
    spy.mockImplementation(function (this: HTMLElement) {
      if (this.getAttribute('role') === 'listitem') {
        const height = this.querySelector('[data-short]') ? short : 3 * row;
        return { top: 0, bottom: height, height } as DOMRect;
      }
      return base ? base.call(this) : ({ top: 0, bottom: 0, height: 0 } as DOMRect);
    });
    const todos = ['Plan the birthday surprises', 'Feed the dogs', 'Bins'];
    renderUi(
      <FitList label="The list" noun="to-dos" items={todos} keyOf={(todo) => todo}>
        {(todo) => (
          <TickRow label={todo} detail="This week" isDone={false} onChange={() => undefined} />
        )}
      </FitList>,
    );
    const list = screen.getByRole('list', { name: 'The list' });
    expect(
      within(list)
        .queryAllByRole('listitem')
        .map((item) => item.textContent),
    ).toEqual(shown);
    expect(screen.getByText(words)).toBeVisible();
    if (shown.length > 0) expect(screen.getByTitle(todos[0] ?? '')).toBeVisible();
    // Shortened, it keeps its label and leaves its detail out.
    expect(screen.queryByText('This week')).toBeNull();
  });

  // A list with a denser way to draw its rows uses it before a row is left
  // out: a roomy row is two rows tall here, a compact one one row.
  it.each([
    { name: 'all roomy', levels: 2, room: 400, compact: false, count: 4, words: null },
    { name: 'all compact', levels: 2, room: 4 * row, compact: true, count: 4, words: null },
    { name: 'some compact', levels: 2, room: twoRows, compact: true, count: 2, words: '+2 more' },
    {
      name: 'fewer with one level',
      levels: 1,
      room: twoRows,
      compact: false,
      count: 1,
      words: '+3 more',
    },
  ])('$name: $count rows with $levels levels', ({ levels, room, compact, count, words }) => {
    layout(room);
    const roomy = ', every week';
    const spy = vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect');
    const base = spy.getMockImplementation();
    spy.mockImplementation(function (this: HTMLElement) {
      const parent = this.parentElement;
      if (parent && this.getAttribute('role') === 'listitem') {
        const height = this.textContent.includes(roomy) ? 2 * row : row;
        const top = [...parent.children].indexOf(this) * height;
        return { top, bottom: top + height, height } as DOMRect;
      }
      return base ? base.call(this) : ({ top: 0, bottom: 0, height: 0 } as DOMRect);
    });
    renderUi(
      <FitList
        label="The list"
        noun="rewards"
        items={lists.rewards}
        keyOf={(item) => item}
        levels={levels}
      >
        {(item, level) => <Text>{level === 0 ? `${item}${roomy}` : item}</Text>}
      </FitList>,
    );
    expectList(
      lists.rewards.slice(0, count).map((item) => (compact ? item : `${item}${roomy}`)),
      words,
    );
  });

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
    { cardWidth: 'poster' as const, isCards: false, isNarrow: false },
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

  // A short Up for grabs tile draws its jobs on one line before it leaves one
  // out: a row with its due line on screen is two rows tall here. The line it
  // leaves off is still read by a screen reader; a late (coral) one stays.
  // Get ahead keeps its due lines and leaves a job out instead.
  const hidden = '.mantine-VisuallyHidden-root';
  it.each([
    { name: 'roomy', kind: 'grabs', room: 400, count: 3, isLate: false, shown: 3, words: null },
    { name: 'one line each', kind: 'grabs', room: 3 * row, count: 3, isLate: false, shown: 0 },
    {
      name: 'one line and more',
      kind: 'grabs',
      room: twoRows,
      count: 2,
      isLate: false,
      shown: 0,
      words: '+1 more',
    },
    {
      name: 'late',
      kind: 'grabs',
      room: 3 * row,
      count: 1,
      isLate: true,
      shown: 1,
      words: '+2 more',
    },
    {
      name: 'Get ahead',
      kind: 'get-ahead',
      room: 3 * row,
      count: 1,
      isLate: false,
      shown: 1,
      words: '+2 more',
    },
  ] as const)(
    '$kind, $name: $count jobs, $shown due lines on screen',
    ({ kind, room, count, isLate, shown, words = null }) => {
      layout(room);
      const due = 'Due Friday';
      const spy = vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect');
      const base = spy.getMockImplementation();
      spy.mockImplementation(function (this: HTMLElement) {
        const parent = this.parentElement;
        if (parent && this.getAttribute('role') === 'listitem') {
          const isTall = this.textContent.includes(due) && !this.querySelector(hidden);
          const height = isTall ? 2 * row : row;
          const top = [...parent.children].indexOf(this) * height;
          return { top, bottom: top + height, height } as DOMRect;
        }
        return base ? base.call(this) : ({ top: 0, bottom: 0, height: 0 } as DOMRect);
      });
      renderUi(
        <TaskListBlock
          kind={kind}
          tasks={lists.grabs.map((title) => ({
            id: title,
            title,
            isDone: false,
            stars: 1,
            due,
            isOverdue: isLate,
          }))}
          onToggle={vi.fn()}
        />,
      );
      for (const title of lists.grabs.slice(0, count))
        expect(screen.getByText(title)).toBeVisible();
      const lines = screen.queryAllByText(due);
      expect(lines).toHaveLength(count);
      expect(lines.filter((line) => !line.closest(hidden))).toHaveLength(shown);
      if (words) expect(screen.getByText(words)).toBeVisible();
      else expect(screen.queryByText(/more$/)).toBeNull();
    },
  );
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

  // A picture that arrives late changes what is inside without changing the
  // size of anything watched: the tile reads again when it loads.
  it('drops the fade when a late picture makes it fit', async () => {
    let content = 900;
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(() => content);
    vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(300);
    renderUi(
      <TileFrameContext value={{ size: '2x1' }}>
        <Tile label="Dinner tonight">
          <img alt="Tacos" src="tacos.jpg" />
        </Tile>
      </TileFrameContext>,
    );
    const picture = screen.getByRole('img', { name: 'Tacos' });
    expect(picture.closest('[data-over]')).not.toBeNull();
    content = 200;
    await act(async () => {
      fireEvent.load(picture);
      await new Promise((done) => requestAnimationFrame(done));
    });
    expect(picture.closest('[data-over]')).toBeNull();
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

// A growing tile on a fitted board takes more rows for what it holds: it reads
// the floor to know how many, so a short room keeps the floor that asks.
it('a growing tile on a fitted board keeps its floor in a short room', () => {
  layout(50);
  renderUi(
    <div data-grows>
      <FitList label="The list" noun="jobs" items={lists.jobs} keyOf={(item) => item}>
        {(item) => <Text>{item}</Text>}
      </FitList>
    </div>,
  );
  const box = screen.getByRole('list', { name: 'The list' });
  expect(box.style.minHeight).toBe(`${String(row)}px`);
  expect(box.parentElement?.style.minHeight).toBe(`${String(row + line)}px`);
});

// A growing tile on a fitted board leaves the board's other rows their place:
// where the page holds its three rows only with the rest of the board pushed
// past the fold, it keeps one row and the line, so nothing is left below.
it.each([
  { name: 'nothing else on the board', top: 0, other: 0, mark: null, floor: 3 * row },
  { name: 'another row under it', top: 0, other: 100, mark: null, floor: row },
  // Even one row and its line leave no room for what is under it: the tile
  // keeps its one row alone on the page, the rest paging after it.
  {
    name: 'a row under it that fills the page',
    top: 0,
    other: 3 * row + line + 40,
    mark: null,
    floor: row,
  },
  // Rows of a later page are not on this page and take nothing from it.
  { name: 'a row on a later page only', top: 2000, other: 2100, mark: 1500, floor: 3 * row },
  // A tile at the top of a later page: the rows of the page before it do not count.
  { name: 'rows on the page before it', top: -500, other: -100, mark: 0, floor: 3 * row },
])('a growing tile with $name keeps $floor px', ({ top, other, mark, floor }) => {
  layout(0, { canGrow: true });
  const base = vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect');
  const draw = base.getMockImplementation();
  base.mockImplementation(function (this: HTMLElement) {
    if (this.dataset['other'] !== undefined)
      return { top, bottom: other, height: other - top } as DOMRect;
    if (this.dataset['rest'] !== undefined)
      return { top: mark ?? 0, bottom: mark ?? 0, height: 0 } as DOMRect;
    return draw ? draw.call(this) : ({ top: 0, bottom: 0, height: 0 } as DOMRect);
  });
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    return this.dataset['board'] === undefined ? 0 : 3 * row + line + 40;
  });
  renderUi(
    <div data-board>
      <div>
        <div data-tile>
          <div data-grows>
            <FitList label="The list" noun="jobs" items={lists.jobs} keyOf={(item) => item}>
              {(item) => <Text>{item}</Text>}
            </FitList>
          </div>
        </div>
        <div data-other />
        {mark === null ? null : <div data-rest />}
      </div>
    </div>,
  );
  const box = screen.getByRole('list', { name: 'The list' });
  expect(box.style.minHeight).toBe(`${String(floor)}px`);
});

// No tile is taller than a page: where the page cannot hold the floor, a
// growing tile cannot grow to it, so no floor is kept and nothing is cut.
it('a growing tile held short by the page keeps no floor', () => {
  layout(50);
  renderUi(
    <div data-board>
      <div data-tile>
        <div data-grows>
          <FitList label="The list" noun="jobs" items={lists.jobs} keyOf={(item) => item}>
            {(item) => <Text>{item}</Text>}
          </FitList>
        </div>
      </div>
    </div>,
  );
  const box = screen.getByRole('list', { name: 'The list' });
  expect(box.style.minHeight).toBe('');
  expect(box.parentElement?.style.minHeight).toBe('');
});

// A row that marks itself (ListRow) inside a list that marks its rows
// (FitList) is one list item, not one inside another.
describe('a ListRow is one list item wherever it is drawn', () => {
  it.each([
    {
      name: 'in a FitList',
      list: (
        <FitList label="Limits" items={['Fuel', 'Fun']} keyOf={(item) => item} noun="limits">
          {(item) => <ListRow name={item} />}
        </FitList>
      ),
    },
    {
      name: 'in a RowList',
      list: (
        <RowList label="Limits">
          <ListRow name="Fuel" />
          <ListRow name="Fun" />
        </RowList>
      ),
    },
  ])('$name', ({ list }) => {
    renderUi(list);
    const items = within(screen.getByRole('list', { name: 'Limits' })).getAllByRole('listitem');
    expect(items.map((item) => item.textContent)).toEqual(['Fuel', 'Fun']);
    for (const item of items) expect(within(item).queryByRole('listitem')).toBeNull();
  });
});

// The rows of a fitted board settle after the first fit: a tile that grows
// then has room for more, though the list (as tall as its rows) did not grow.
// A settled row that gets shorter (a font arriving) makes room the same way.
describe('a list fits again when its room changes', () => {
  const short = Math.floor(twoRows / lists.jobs.length);
  it.each([
    {
      name: 'its tile grows',
      grow: () => {
        layout(400);
      },
      fired: (target: Element) =>
        target instanceof HTMLElement && target.dataset['tile'] !== undefined,
    },
    {
      name: 'a settled row gets shorter',
      grow: () => {
        layout(twoRows, { heights: lists.jobs.map(() => short) });
        vi.spyOn(HTMLElement.prototype, 'offsetHeight', 'get').mockReturnValue(short);
      },
      fired: (target: Element) => target.getAttribute('role') === 'listitem',
    },
  ])('shows the rows there is room for when $name', ({ grow, fired }) => {
    const observers = stubResizeObservers();
    layout(twoRows);
    renderUi(
      <Tile label="Jobs">
        <FitList label="The list" noun="jobs" items={lists.jobs} keyOf={(item) => item}>
          {(item) => <Text>{item}</Text>}
        </FitList>
      </Tile>,
    );
    expectList(lists.jobs.slice(0, 2), '+3 more');
    vi.restoreAllMocks();
    grow();
    act(() => {
      observers.sized(fired);
      // Drawn before the browser paints again: a page measured at once never
      // sees the new room with the fit of the old one.
      expectList(lists.jobs, null);
    });
    vi.unstubAllGlobals();
  });
});

describe('a list of posters fills its room', () => {
  const films = ['Moon Kite', 'Paper Fox', 'Rain Garden', 'Tin Lantern', 'Owl Harbor', 'Salt Road'];

  it.each([
    {
      name: 'a one-row room: every poster in the strip, stepped down to fit',
      height: 300,
      shown: 6,
      more: null,
    },
    { name: 'a two-row room: every poster', height: 500, shown: 6, more: null },
    { name: 'a room too short for a poster: the count', height: 24, shown: 0, more: '6 films' },
  ])('$name', ({ height, shown, more }) => {
    posterLayout(600, height);
    renderUi(
      <FitList
        label="The list"
        noun="films"
        items={films}
        keyOf={(film) => film}
        isCards
        cardWidth="poster"
      >
        {(film) => <Text>{film}</Text>}
      </FitList>,
    );
    const items = within(screen.getByRole('list', { name: 'The list' })).getAllByRole('listitem');
    expect(
      items
        .filter((item) => item.dataset['posterCard'] !== undefined)
        .map((item) => item.textContent),
    ).toEqual(films.slice(0, shown));
    if (more) expect(items.at(-1)).toHaveTextContent(more);
    else expect(screen.queryByText(/more$/)).toBeNull();
  });
});

describe('a card beside its words', () => {
  const films = [
    'Moon Kite',
    'Paper Fox',
    'Rain Garden',
    'Tin Lantern',
    'Owl Harbor',
    'Salt Road',
    'Fern Hill',
    'Glass Bay',
  ];

  it.each([
    {
      name: 'a wide row of few posters lays the words beside',
      width: 1800,
      height: 200,
      beside: true,
    },
    { name: 'a room of whole rows keeps the words under', width: 600, height: 500, beside: false },
  ])('$name', ({ width, height, beside }) => {
    posterLayout(width, height);
    renderUi(
      <FitList
        label="The list"
        noun="films"
        items={films}
        keyOf={(film) => film}
        isCards
        cardWidth="poster"
      >
        {(film) => (
          <FitCard picture={<FitPoster>{film}</FitPoster>}>
            <Text>{`${film} words`}</Text>
          </FitCard>
        )}
      </FitList>,
    );
    const list = screen.getByRole('list', { name: 'The list' });
    expect(list.dataset['beside'] !== undefined).toBe(beside);
    expect(within(list).getByText('Moon Kite')).toBeInTheDocument();
    expect(within(list).getByText('Moon Kite words')).toBeInTheDocument();
  });
});

describe('FitList isScrolled', () => {
  it.each([
    { where: 'where boards fit the window', isFitted: true, hasRegion: true },
    { where: 'elsewhere', isFitted: false, hasRegion: false },
  ])('$where, scrolls in the tile: $hasRegion', ({ isFitted, hasRegion }) => {
    vi.stubGlobal(
      'matchMedia',
      vi.fn((query: string) => ({
        matches: isFitted,
        media: query,
        onchange: null,
        addListener: vi.fn(),
        removeListener: vi.fn(),
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
        dispatchEvent: vi.fn(),
      })),
    );
    renderUi(
      <FitList
        label="Rewards"
        items={lists.rewards}
        keyOf={(item) => item}
        noun="rewards"
        isScrolled
      >
        {(item) => <Text>{item}</Text>}
      </FitList>,
    );
    expect(screen.queryByRole('region', { name: 'Rewards' }) !== null).toBe(hasRegion);
    if (!hasRegion) return;
    for (const item of lists.rewards) expect(screen.getByText(item)).toBeInTheDocument();
    expect(screen.queryByText(/more/)).not.toBeInTheDocument();
  });
});
