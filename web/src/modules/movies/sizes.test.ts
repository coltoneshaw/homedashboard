import { describe, expect, it } from 'vitest';
import type { TileSize } from '@/shared/ds';
import { moviesModule } from './module';

const sizesOf = (id: string): readonly TileSize[] =>
  moviesModule.widgets?.find((widget) => widget.id === id)?.sizes ?? [];

// The requests dropped 1x2: a list of a few lines in a column one cell wide.
// A board saved at it is drawn at the nearest size still offered (2x1), the
// board's rule, tested in shared/board.
describe('the sizes the Movies tiles offer', () => {
  it.each<{ widget: string; offers: readonly TileSize[] }>([
    { widget: 'movies.waiting', offers: ['2x1', '1x1', '2x2'] },
    { widget: 'movies.coming', offers: ['2x1', '1x1'] },
    // New releases spans the wall's top row, one row of posters.
    { widget: 'movies.new', offers: ['4x2', '3x2', '2x2', '6x2', '6x1'] },
  ])('$widget offers $offers', ({ widget, offers }) => {
    expect(sizesOf(widget)).toEqual(offers);
  });
});
