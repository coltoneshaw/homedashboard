import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import type { TileSize } from './tileSize';
import { TileGrid } from './TileGrid';

// jsdom lays nothing out. The room a 1280x800 window gives a board is set here:
// 640px between the header and the dock, four columns, a 12px gap, a unit row
// of 188px, a cell 300px wide and a floor of 200px under a row.
const room = { space: 640, columns: 4, gap: 12, unit: 188, cell: 300, least: 200 };

beforeEach(() => {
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

function Board({ sizes }: { sizes: readonly TileSize[] }) {
  return (
    <TileGrid
      fits
      rows="fit"
      most={6}
      sizes={sizes}
      spare={<div>Add a widget</div>}
      more={() => <button type="button">More rows</button>}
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
    },
    {
      name: 'a full row: no free cell, so no Add square',
      sizes: ['1x1', '1x1', '1x1', '1x1'],
      height: '282px',
      scrolls: false,
      spare: false,
    },
    {
      name: 'twelve wide tiles: six rows, so three whole rows show and it scrolls',
      sizes: Array.from({ length: 12 }, (): TileSize => '2x1'),
      height: '205px',
      scrolls: true,
      spare: false,
    },
    {
      name: 'tiles taller than the room: one whole tile row shows and it scrolls',
      sizes: ['2x2', '2x2', '4x2'],
      height: '314px',
      scrolls: true,
      spare: false,
    },
  ] satisfies {
    name: string;
    sizes: TileSize[];
    height: string;
    scrolls: boolean;
    spare: boolean;
  }[])('$name', ({ sizes, height, scrolls, spare }) => {
    const { container, queryByText } = renderUi(<Board sizes={sizes} />);
    const board = container.querySelector<HTMLElement>('[data-board]');
    const grid = container.querySelector<HTMLElement>('[data-fitted]');
    expect(grid?.style.getPropertyValue('--row-fit')).toBe(height);
    expect(board?.hasAttribute('data-scrolls')).toBe(scrolls);
    expect(queryByText('Add a widget') !== null).toBe(spare);
    // The control for the rows below is drawn only under a board that scrolls.
    expect(queryByText('More rows') !== null).toBe(scrolls);
  });

  it('takes more, narrower columns when a wide tile would leave a hole beside a tall one', () => {
    const { container } = renderUi(<Board sizes={['1x2', '4x1', '1x1']} />);
    expect(container.querySelector<HTMLElement>('[data-fitted]')?.dataset['cols']).toBe('5');
  });
});
