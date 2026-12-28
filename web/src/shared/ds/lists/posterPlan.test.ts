import { describe, expect, it } from 'vitest';
import { leastPicture, planPosters } from './posterPlan';

// A card's caption is 60 px and a picture at least 96 px tall; no gap, so the sums stay plain.
const room = { gap: 0, caption: 60, least: 96 };

describe('posters fill their room', () => {
  it.each([
    {
      name: 'a one-row room shows a strip and "+N more" as its last cell',
      width: 600,
      height: 300,
      count: 8,
      want: { rows: 1, columns: 3, posterHeight: 240, shown: 2, hasMore: true },
    },
    {
      name: 'a two-row room shows every poster at the biggest size that does',
      width: 600,
      height: 500,
      count: 8,
      want: { rows: 2, columns: 4, posterHeight: 190, shown: 8, hasMore: false },
    },
    {
      name: 'posters with cells to spare fill the first row before the next',
      width: 600,
      height: 500,
      count: 6,
      want: { rows: 2, columns: 4, posterHeight: 190, shown: 6, hasMore: false },
    },
    {
      name: 'one more poster than a row holds steps the pictures down to keep one row',
      width: 600,
      height: 300,
      count: 4,
      want: { rows: 1, columns: 4, posterHeight: 225, shown: 4, hasMore: false },
    },
    {
      name: 'a few posters take one row at the biggest size',
      width: 600,
      height: 500,
      count: 2,
      want: { rows: 1, columns: 2, posterHeight: 440, shown: 2, hasMore: false },
    },
    {
      name: 'a room for one cell keeps a poster and "+N more" side by side',
      width: 150,
      height: 300,
      count: 5,
      want: { rows: 1, columns: 2, posterHeight: 112.5, shown: 1, hasMore: true },
    },
    {
      name: 'a room for one cell and one poster shows it at full size',
      width: 150,
      height: 300,
      count: 1,
      want: { rows: 1, columns: 1, posterHeight: 225, shown: 1, hasMore: false },
    },
    {
      name: 'seven films on one row, stepped down, rather than a second row of small ones',
      width: 900,
      height: 330,
      count: 7,
      want: { rows: 1, columns: 7, shown: 7, hasMore: false },
    },
  ])('$name', ({ width, height, count, want }) => {
    expect(planPosters({ ...room, width, height }, count)).toMatchObject(want);
  });

  it.each([
    // One row of 8 in 1800 px: cells of 225 px, pictures 93 px wide.
    { name: 'a wide row of few posters', width: 1800, height: 200, count: 8, isBeside: true },
    // Two rows of 4 in 600 px: cells of 150 px, pictures 127 px wide.
    { name: 'whole rows', width: 600, height: 500, count: 8, isBeside: false },
    { name: 'a room too short for a poster', width: 1800, height: 24, count: 8, isBeside: false },
  ])(
    'a card lays its words beside its picture in $name: $isBeside',
    ({ width, height, count, isBeside }) => {
      expect(planPosters({ ...room, width, height }, count).isBeside).toBe(isBeside);
    },
  );

  it.each([
    // Cells of 225 px: the picture takes the row less nothing, held to half its cell wide.
    { name: 'a wide row of few posters', width: 1800, height: 200, count: 8, posterHeight: 168.75 },
    // Cells of 600 px: the whole 200 px row.
    { name: 'a wide row of three', width: 1800, height: 200, count: 3, posterHeight: 200 },
  ])(
    'words beside the picture leave it the whole row in $name',
    ({ width, height, count, posterHeight }) => {
      expect(planPosters({ ...room, width, height }, count)).toMatchObject({
        isBeside: true,
        posterHeight,
      });
    },
  );

  it.each([
    // The Movies board's rooms at 1920x1080: New releases 6x1 and Ready to watch.
    { name: 'twelve new releases across the top', width: 1840, height: 188, count: 12 },
    { name: 'six films ready to watch', width: 1840, height: 204, count: 6 },
  ])('$name read as one row, all shown', ({ width, height, count }) => {
    expect(planPosters({ ...room, width, height }, count)).toMatchObject({
      rows: 1,
      shown: count,
      hasMore: false,
    });
  });

  it.each([
    { name: 'a full row', width: 600, height: 300, count: 4, isSpread: true },
    { name: 'a few posters in a wide room', width: 1800, height: 200, count: 3, isSpread: false },
    { name: 'posters left out', width: 600, height: 300, count: 30, isSpread: true },
    { name: 'one column', width: 100, height: 300, count: 3, isSpread: true },
  ])(
    'the columns spread to both edges in $name: $isSpread',
    ({ width, height, count, isSpread }) => {
      expect(planPosters({ ...room, width, height }, count).isSpread).toBe(isSpread);
    },
  );

  it('a short wide room lays one row of pictures with their words beside', () => {
    // 150 px is under a caption and the least picture, but a picture of 150 px with words beside fits.
    expect(planPosters({ ...room, width: 1400, height: 150 }, 3)).toMatchObject({
      rows: 1,
      shown: 3,
      hasMore: false,
      isBeside: true,
      posterHeight: 150,
    });
  });

  it('a short wide room with more films than cells keeps a count', () => {
    expect(planPosters({ ...room, width: 1400, height: 150 }, 10)).toMatchObject({
      isBeside: true,
      shown: 3,
      hasMore: true,
    });
  });

  it.each([
    { name: 'shorter than the least picture', height: 95 },
    { name: 'one cell wide with many films', height: 155 },
    { name: 'the height of the line', height: 24 },
  ])('a room $name shows the count alone', ({ height }) => {
    expect(planPosters({ ...room, width: 600, height }, 6)).toMatchObject({
      shown: 0,
      hasMore: true,
    });
  });

  it('shows every poster in a room not laid out yet', () => {
    expect(planPosters({ ...room, width: 0, height: 0 }, 6)).toMatchObject({
      shown: 6,
      hasMore: false,
    });
  });

  it('never draws a picture shorter than the least', () => {
    const plan = planPosters({ ...room, width: 2000, height: 300 }, 40);
    expect(plan.rows).toBe(1);
    expect(plan.posterHeight).toBeGreaterThanOrEqual(room.least);
  });

  it('shows four posters and more in a wall 2x2 tile, not the count alone', () => {
    // The wall's type: 1 em is 23.04 px. At 6 em the least picture (138) left
    // no room over a 100 px caption in a 231 px list, so only the count showed.
    const em = 23.04;
    const plan = planPosters(
      { width: 522, height: 231, gap: 11.52, caption: 100, least: leastPicture(em) },
      6,
    );
    expect(plan).toMatchObject({ shown: 4, hasMore: true });
  });
});
