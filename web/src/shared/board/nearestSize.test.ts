import { describe, expect, it } from 'vitest';
import type { TileSize } from '@/shared/ds';
import { nearestSize, offeredSizes } from './nearestSize';

const movies: TileSize[] = ['2x1', '2x2', '3x2', '4x2'];

describe('nearestSize', () => {
  it.each([
    // An offered size is its own.
    { saved: '2x2', offered: movies, drawn: '2x2' },
    // Fewest cells changed.
    { saved: '1x1', offered: movies, drawn: '2x1' },
    { saved: '2x3', offered: movies, drawn: '3x2' },
    { saved: '6x2', offered: movies, drawn: '4x2' },
    { saved: '3x3', offered: movies, drawn: '4x2' },
    { saved: '1x3', offered: movies, drawn: '2x1' },
    // The same cells changed: the same rows first.
    { saved: '1x2', offered: ['2x1', '2x3'] as TileSize[], drawn: '2x1' },
    { saved: '2x2', offered: ['1x3', '3x1'] as TileSize[], drawn: '1x3' },
    { saved: '2x2', offered: ['4x1', '1x3', '2x1'] as TileSize[], drawn: '4x1' },
    { saved: '2x2', offered: ['3x1', '1x3', '4x2'] as TileSize[], drawn: '3x1' },
    // Still tied: the nearest width, then the smaller.
    { saved: '3x2', offered: ['1x2', '5x2'] as TileSize[], drawn: '1x2' },
    { saved: '2x2', offered: ['2x1', '2x3'] as TileSize[], drawn: '2x1' },
    // Nothing offered: nothing to change to.
    { saved: '2x2', offered: [] as TileSize[], drawn: '2x2' },
  ])('$saved among $offered is drawn $drawn', ({ saved, offered, drawn }) => {
    expect(nearestSize(saved as TileSize, offered)).toBe(drawn);
  });
});

describe('offeredSizes', () => {
  const items = [
    { id: 'a', widget: 'movies.next', size: '1x1' as TileSize },
    { id: 'b', widget: 'movies.next', size: '2x2' as TileSize },
    { id: 'c', widget: 'gone.widget', size: '9x9' as TileSize },
  ];
  const offeredBy = (widget: string) => (widget === 'movies.next' ? movies : undefined);

  it('draws each tile at an offered size, and leaves a widget it does not know as it is', () => {
    expect(offeredSizes(items, offeredBy).map((each) => each.size)).toEqual(['2x1', '2x2', '9x9']);
  });

  it('does not touch the saved list', () => {
    offeredSizes(items, offeredBy);
    expect(items.map((each) => each.size)).toEqual(['1x1', '2x2', '9x9']);
  });

  it('is the same list when nothing changes', () => {
    const fine = items.slice(1, 2);
    expect(offeredSizes(fine, offeredBy)).toBe(fine);
  });
});
