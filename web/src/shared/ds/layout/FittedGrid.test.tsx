import { act, waitFor } from '@testing-library/react';
import { use, useEffect, useState } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import type { TileSize } from './tileSize';
import { FittedSizeContext } from './fittedSize';
import { Tile } from './Tile';
import { TileGrid } from './TileGrid';

// jsdom lays nothing out. The room a 1280x800 window gives a board is set here:
// 640px between the header and the dock, four columns, a 12px gap, a unit row
// of 188px, a cell 300px wide and a floor of 200px under a row.
const room = { space: 640, columns: 4, gap: 12, unit: 188, cell: 300, least: 200 };

beforeEach(() => {
  room.space = 640;
  vi.stubGlobal('matchMedia', (query: string) => ({
    matches: true,
    media: query,
    addEventListener: vi.fn(),
    removeEventListener: vi.fn(),
    addListener: vi.fn(),
    removeListener: vi.fn(),
  }));
  const real = getComputedStyle.bind(globalThis);
  vi.spyOn(globalThis, 'getComputedStyle').mockImplementation((element) => {
    const style = real(element);
    if (!(element instanceof HTMLElement) || element.dataset['fill'] === undefined) return style;
    return new Proxy(style, {
      get(target, key) {
        if (key === 'getPropertyValue') {
          // The grid's own column count (data-cols) wins over the width's, as in the CSS.
          return (name: string) =>
            name === '--sg-cols'
              ? (element.dataset['cols'] ?? String(room.columns))
              : target.getPropertyValue(name);
        }
        if (key === 'rowGap') return `${String(room.gap)}px`;
        const value: unknown = Reflect.get(target, key);
        return typeof value === 'function' ? (value as () => unknown).bind(target) : value;
      },
    });
  });
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    return this.dataset['board'] === undefined ? 0 : room.space;
  });
  vi.spyOn(HTMLElement.prototype, 'offsetHeight', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    if (this.className.includes('unit')) return room.unit;
    return this.className.includes('least') ? room.least : 0;
  });
  vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    return this.className.includes('unit') ? room.cell : 0;
  });
});

afterEach(() => {
  vi.restoreAllMocks();
});

function Board({
  sizes,
  isArranging = false,
}: {
  sizes: readonly TileSize[];
  isArranging?: boolean;
}) {
  return (
    <TileGrid
      fits
      isArranging={isArranging}
      rows="fit"
      most={6}
      sizes={sizes}
      spare={<div>Add a widget</div>}
      pager={(_room, count) => <div>{`${String(count)} pages`}</div>}
    >
      {sizes.map((size, at) => (
        <div key={at} data-size={size}>
          {`Tile ${String(at + 1)}`}
        </div>
      ))}
    </TileGrid>
  );
}

describe('a board that fits its window', () => {
  it.each([
    {
      name: 'one tile: its row takes the room, as tall as a row may grow',
      sizes: ['1x1'],
      height: '282px',
      scrolls: false,
      spare: true,
      pages: null,
      end: '1',
    },
    {
      name: 'a full row: no free cell, so no Add square',
      sizes: ['1x1', '1x1', '1x1', '1x1'],
      height: '282px',
      scrolls: false,
      spare: false,
      pages: null,
      end: '1',
    },
    {
      name: 'twelve wide tiles: six rows, so three whole rows show and it scrolls',
      sizes: Array.from({ length: 12 }, (): TileSize => '2x1'),
      height: '205px',
      scrolls: true,
      spare: false,
      pages: '2 pages',
      end: '6',
    },
    {
      name: 'eighteen wide tiles: nine rows, three pages of three',
      sizes: Array.from({ length: 18 }, (): TileSize => '2x1'),
      height: '205px',
      scrolls: true,
      spare: false,
      pages: '3 pages',
      end: '9',
    },
    {
      name: 'seven wide tiles: the last page is one row at the top, as tall as the others',
      sizes: Array.from({ length: 7 }, (): TileSize => '2x1'),
      height: '205px',
      scrolls: true,
      spare: true,
      pages: '2 pages',
      end: '6',
    },
    {
      name: 'tiles taller than the room: one whole tile row shows and it scrolls',
      sizes: ['2x2', '2x2', '4x2'],
      height: '314px',
      scrolls: true,
      spare: false,
      pages: '2 pages',
      end: '4',
    },
  ] satisfies {
    name: string;
    sizes: TileSize[];
    height: string;
    scrolls: boolean;
    spare: boolean;
    pages: string | null;
    end: string;
  }[])('$name', ({ sizes, height, scrolls, spare, pages, end }) => {
    const { container, queryByText } = renderUi(<Board sizes={sizes} />);
    const board = container.querySelector<HTMLElement>('[data-board]');
    const grid = container.querySelector<HTMLElement>('[data-fitted]');
    expect(grid?.style.getPropertyValue('--row-fit')).toBe(height);
    expect(board?.hasAttribute('data-scrolls')).toBe(scrolls);
    expect(queryByText('Add a widget') !== null).toBe(spare);
    // A board that does not fit is pages, with its pager; one that fits has none.
    expect(queryByText(/pages$/)?.textContent ?? null).toBe(pages);
    if (scrolls) expect(grid?.style.getPropertyValue('--rows-end')).toBe(end);
  });

  // A room 300px tall shows one row (mostRows): two-row tiles take one row
  // each and the board fits, rather than tiles no page could show whole.
  it('caps a tile at the rows the room shows (--page-rows)', () => {
    room.space = 300;
    const { container, queryByText } = renderUi(<Board sizes={['2x2', '2x2']} />);
    const grid = container.querySelector<HTMLElement>('[data-fitted]');
    expect(grid?.style.getPropertyValue('--page-rows')).toBe('1');
    expect(container.querySelector('[data-board]')?.hasAttribute('data-scrolls')).toBe(false);
    expect(queryByText(/pages$/)).toBeNull();
  });

  it('takes more, narrower columns when a wide tile would leave a hole beside a tall one', () => {
    const { container } = renderUi(<Board sizes={['1x2', '4x1', '1x1']} />);
    expect(container.querySelector<HTMLElement>('[data-fitted]')?.dataset['cols']).toBe('5');
  });

  // While arranging the board scrolls freely (no snap), so a held tile can be
  // carried to the edge and the board follows it; the dots stay and go to a page.
  it('keeps its pages and dots while arranging', () => {
    const { container, getByText } = renderUi(
      <Board sizes={Array.from({ length: 12 }, (): TileSize => '2x1')} isArranging />,
    );
    expect(container.querySelector('[data-board]')?.hasAttribute('data-arranging')).toBe(true);
    expect(getByText('2 pages')).toBeInTheDocument();
  });
});

/**
A board whose tiles are sized, the second holding a list that says how many
px it lacks (data-need), as useFitting writes it.
*/
function ListBoard({ sizes, need }: { sizes: readonly TileSize[]; need?: string | undefined }) {
  return (
    <TileGrid fits rows="fit" most={6} sizes={sizes}>
      {sizes.map((_size, at) => (
        <div key={at} data-sized="" data-testid={`tile ${String(at + 1)}`}>
          {at === 1 ? <div data-testid="list" {...(need && { 'data-need': need })} /> : null}
        </div>
      ))}
    </TileGrid>
  );
}

/**
ListBoard with props the test changes in place, as a board's tiles change.
*/
const board: { set?: (shown: { sizes: readonly TileSize[]; need?: string }) => void } = {};
function Changing({ start }: { start: { sizes: readonly TileSize[]; need?: string } }) {
  const [shown, setShown] = useState(start);
  useEffect(() => {
    board.set = setShown;
  }, []);
  return <ListBoard sizes={shown.sizes} need={shown.need} />;
}

const claimOf = (tile: HTMLElement) => tile.style.getPropertyValue('--claim-rows') || undefined;

describe('a tile whose list lacks room takes the free cell under it', () => {
  // Four columns: a 1x3, then three 1x1s beside it, so each 1x1 has two free
  // cells under it. Three rows share 640px: 205px a row, 217 with its gap.
  const sizes: TileSize[] = ['1x3', '1x1', '1x1', '1x1'];

  it('takes the rows that cover the lack, once, and keeps them while the room stays', async () => {
    const { getByTestId } = renderUi(<Changing start={{ sizes, need: '150' }} />);
    const tile = getByTestId('tile 2');
    await waitFor(() => {
      expect(claimOf(tile)).toBe('2');
    });
    // The list measures again at its new size: it lacks nothing now, and
    // writes no need. The tile keeps its row; it is not raised again.
    const list = getByTestId('list');
    act(() => {
      delete list.dataset['need'];
    });
    await act(async () => {
      await new Promise((done) => requestAnimationFrame(done));
    });
    expect(claimOf(tile)).toBe('2');
    // Fewer items: still kept while the room and the tiles stay the same.
    act(() => {
      board.set?.({ sizes });
    });
    expect(claimOf(getByTestId('tile 2'))).toBe('2');
    // The tiles change: asked afresh, and nothing lacks.
    act(() => {
      board.set?.({ sizes: ['1x3', '1x1', '1x1'] });
    });
    await waitFor(() => {
      expect(claimOf(getByTestId('tile 2'))).toBeUndefined();
    });
  });

  it('never reads a need on top of the rows it was given', async () => {
    const { getByTestId } = renderUi(<ListBoard sizes={sizes} need="150" />);
    const tile = getByTestId('tile 2');
    await waitFor(() => {
      expect(claimOf(tile)).toBe('2');
    });
    // Another list writes its need: this tile's own need is read with the
    // rows it holds, and asks for no more.
    act(() => {
      getByTestId('tile 3').dataset['need'] = '0';
    });
    await act(async () => {
      await new Promise((done) => requestAnimationFrame(done));
    });
    expect(claimOf(tile)).toBe('2');
  });
});

/**
A board of the same four tiles, the last holding a list that lacks room; the
second is drawn only once `isDrawn` (a person's card waits for the family).
*/
const late: { set?: (shown: { isDrawn: boolean; need?: string }) => void } = {};
function LateBoard({ start }: { start: { isDrawn: boolean; need?: string } }) {
  const [shown, setShown] = useState(start);
  useEffect(() => {
    late.set = setShown;
  }, []);
  const sizes: TileSize[] = ['1x3', '1x1', '1x1', '1x1'];
  return (
    <TileGrid
      fits
      rows="fit"
      most={6}
      sizes={sizes}
      pager={(_room, count) => <div>{`${String(count)} pages`}</div>}
    >
      {sizes.map((_size, at) =>
        at === 1 && !shown.isDrawn ? null : (
          // Each writes its place, as Tile does.
          <div key={at} data-sized="" data-place={at} data-testid={`tile ${String(at + 1)}`}>
            {at === 3 ? (
              <div data-testid="list" {...(shown.need && { 'data-need': shown.need })} />
            ) : null}
          </div>
        ),
      )}
    </TileGrid>
  );
}

const settled = async () => {
  await act(async () => {
    await new Promise((done) => requestAnimationFrame(done));
  });
};

// Where a board ends: each tile's claim, and whether it is pages.
const endOf = (
  getByTestId: (id: string) => HTMLElement,
  queryByText: (text: RegExp) => unknown,
) => ({
  claims: [1, 2, 3, 4].map((at) => claimOf(getByTestId(`tile ${String(at)}`))),
  paged: queryByText(/pages$/) !== null,
});

describe('the same tiles and needs pack the same way, whatever comes first', () => {
  it('a tile drawn late puts no claim on the tile after it', async () => {
    const first = renderUi(<LateBoard start={{ isDrawn: true, need: '150' }} />);
    await waitFor(() => {
      expect(claimOf(first.getByTestId('tile 4'))).toBe('2');
    });
    const atFirst = endOf(first.getByTestId, first.queryByText);
    first.unmount();

    const then = renderUi(<LateBoard start={{ isDrawn: false, need: '150' }} />);
    await settled();
    // Three tiles drawn of the four counted: no claim lands on the wrong one.
    expect(claimOf(then.getByTestId('tile 3'))).toBeUndefined();
    act(() => {
      late.set?.({ isDrawn: true, need: '150' });
    });
    await waitFor(() => {
      expect(claimOf(then.getByTestId('tile 4'))).toBe('2');
    });
    expect(endOf(then.getByTestId, then.queryByText)).toEqual(atFirst);
  });

  it('a need that arrives late ends as one that arrived first', async () => {
    const first = renderUi(<LateBoard start={{ isDrawn: true, need: '150' }} />);
    await waitFor(() => {
      expect(claimOf(first.getByTestId('tile 4'))).toBe('2');
    });
    const atFirst = endOf(first.getByTestId, first.queryByText);
    first.unmount();

    const then = renderUi(<LateBoard start={{ isDrawn: true }} />);
    await settled();
    act(() => {
      late.set?.({ isDrawn: true, need: '150' });
    });
    await waitFor(() => {
      expect(claimOf(then.getByTestId('tile 4'))).toBe('2');
    });
    expect(endOf(then.getByTestId, then.queryByText)).toEqual(atFirst);
  });
});

describe('a tile on a fitted board writes its place', () => {
  it('in the order the board draws them, so the grid finds each by its own', () => {
    const { getByText } = renderUi(
      <TileGrid fits rows="fit" most={6} sizes={['1x1', '1x1']}>
        <Tile size="1x1" name="First">
          <div>one</div>
        </Tile>
        <Tile size="1x1" name="Second">
          <div>two</div>
        </Tile>
      </TileGrid>,
    );
    const placeOf = (text: string) =>
      getByText(text).closest<HTMLElement>('[data-sized]')?.dataset['place'];
    expect([placeOf('one'), placeOf('two')]).toEqual(['0', '1']);
  });
});

describe('a board with a row start keeps the order it was arranged in', () => {
  it('a later tile never goes ahead across the start', () => {
    // Four columns, three rows a page: without the start the 1x1s would go
    // before the 2x3 that crosses the page end (planBoard).
    const sizes: TileSize[] = ['2x2', '2x2', '2x3', '1x1', '1x1'];
    const offers = sizes.map((size) => ({ sizes: [size] }));
    const { getByText } = renderUi(
      <TileGrid
        fits
        rows="fit"
        most={6}
        sizes={sizes}
        offers={offers}
        starts={[false, false, false, true, false]}
      >
        {sizes.map((size, at) => (
          <Tile key={at} size={size} name={`Tile ${String(at + 1)}`}>
            <div>{`tile ${String(at + 1)}`}</div>
          </Tile>
        ))}
      </TileGrid>,
    );
    const placeOf = (text: string) =>
      getByText(text).closest<HTMLElement>('[data-sized]')?.dataset['place'];
    expect(['tile 3', 'tile 4', 'tile 5'].map((text) => placeOf(text))).toEqual(['2', '3', '4']);
  });
});

describe('the same room settles on one layout', () => {
  it('columns and the plan never flip each other on every read', () => {
    // 1440x900: five columns by width. Four tiles that have a hole at five,
    // the second and third offering smaller sizes.
    Object.assign(room, { space: 692, columns: 5, gap: 12, unit: 188, cell: 270, least: 200 });
    const reads: (() => void)[] = [];
    vi.stubGlobal(
      'ResizeObserver',
      class {
        observe = vi.fn();
        unobserve = vi.fn();
        disconnect = vi.fn();
        constructor(read: () => void) {
          reads.push(read);
        }
      },
    );
    const sizes: TileSize[] = ['2x2', '2x2', '1x1', '2x2'];
    const offers = [
      { sizes: ['2x2'] as TileSize[] },
      { sizes: ['2x3', '2x2', '1x3', '1x2', '2x1'] as TileSize[] },
      { sizes: ['1x1', '2x1', '2x2'] as TileSize[] },
      { sizes: ['2x2'] as TileSize[] },
    ];
    const { container } = renderUi(
      <TileGrid fits rows="fit" most={6} sizes={sizes} offers={offers}>
        {sizes.map((_size, at) => (
          <div key={at} data-sized="" />
        ))}
      </TileGrid>,
    );
    const grid = () => container.querySelector<HTMLElement>('[data-fitted][data-fill]');
    const seen = new Set<string>();
    for (let read = 0; read < 6; read++) {
      act(() => {
        for (const each of reads) each();
      });
      seen.add(grid()?.dataset['cols'] ?? 'none');
    }
    expect(seen.size).toBe(1);
  });
});

/**
A list tile that shows nothing at one row: its list says what it lacks to show
its first thing (data-first), as useFitting does, until it is drawn taller.
*/
function ShortList() {
  const size = use(FittedSizeContext);
  return (
    <div data-sized="" data-size={size}>
      <ul {...(size === '1x1' && { 'data-first': '120' })} />
    </div>
  );
}

describe('a list that shows nothing at its size', () => {
  it('is drawn at a taller size it offers, and stays there', async () => {
    const sizes: TileSize[] = ['2x2', '1x1', '1x1'];
    const offers = [
      { sizes: ['2x2'] as TileSize[] },
      { sizes: ['1x1', '1x2'] as TileSize[] },
      { sizes: ['1x1'] as TileSize[] },
    ];
    const { container } = renderUi(
      <TileGrid fits rows="fit" most={6} sizes={sizes} offers={offers}>
        <div key="a" data-sized="" />
        <ShortList key="b" />
        <div key="c" data-sized="" />
      </TileGrid>,
    );
    const drawn = () => container.querySelector<HTMLElement>('[data-size]')?.dataset['size'];
    const seen: (string | undefined)[] = [];
    for (let frame = 0; frame < 6; frame++) {
      await act(async () => {
        await new Promise((done) => requestAnimationFrame(done));
      });
      seen.push(drawn());
    }
    const first = seen.indexOf('1x2');
    expect(first).toBeGreaterThanOrEqual(0);
    expect(seen.slice(first).every((size) => size === '1x2')).toBe(true);
  });
});
