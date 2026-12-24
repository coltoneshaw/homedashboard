import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import type { TileSize } from './tileSize';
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
          return (name: string) =>
            name === '--sg-cols' ? String(room.columns) : target.getPropertyValue(name);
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
