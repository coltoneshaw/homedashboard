import { describe, expect, it } from 'vitest';
import {
  advance,
  cropFor,
  deal,
  everyPace,
  full,
  layoutFor,
  skip,
  slotForTurn,
  slots,
  wallIds,
} from './collage';
import type { Collage, Photo, Shape } from './collage';

function make(shape: Shape, count: number): Photo[] {
  return Array.from({ length: count }, (_, index) => ({
    id: `${shape}-${String(index)}`,
    shape,
    url: `/p/${shape}-${String(index)}`,
    color: '#445566',
  }));
}

function album(wide: number, tall: number, square: number): Photo[] {
  return [...make('wide', wide), ...make('tall', tall), ...make('square', square)];
}

// A fixed "random": the same every run, so a failure can be read.
function seeded() {
  let value = 7;
  return () => {
    value = (value * 48_271) % 2_147_483_647;
    return value / 2_147_483_647;
  };
}

function play(photos: readonly Photo[], turns: number, from: Collage = deal(photos, seeded())) {
  const random = seeded();
  let collage = from;
  const each: Collage[] = [];
  for (let turn = 0; turn < turns; turn += 1) {
    collage = advance(collage, photos, everyPace, random);
    each.push(collage);
  }
  return each;
}

const albums = [
  { name: 'all tall', photos: album(0, 20, 0) },
  { name: 'all wide', photos: album(20, 0, 0) },
  { name: 'wide and tall, no square', photos: album(8, 20, 0) },
  { name: 'mixed', photos: album(9, 6, 9) },
  { name: 'eight', photos: album(3, 3, 2) },
];

describe('the eight slots', () => {
  it('are three wide, two tall and three square', () => {
    const count = (shape: Shape) => slots.filter((slot) => slot.shape === shape).length;
    expect([count('wide'), count('tall'), count('square')]).toEqual([3, 2, 3]);
    expect(slots).toHaveLength(8);
  });

  it('touch each other both ways', () => {
    for (const [slot, list] of Object.entries(full.neighbors)) {
      for (const each of list) expect(full.neighbors[each]).toContain(slot);
    }
  });
});

describe('the layout', () => {
  it.each([
    [0, 'full', 8],
    [1, 'one', 1],
    [2, 'two', 2],
    [3, 'three', 3],
    [4, 'full', 8],
    [28, 'full', 8],
  ])('for %i photos is %s, %i places', (count, name, places) => {
    const layout = layoutFor(count);
    expect(layout.name).toBe(name);
    expect(layout.slots).toHaveLength(places);
  });
});

describe('dealing an album', () => {
  it.each(albums)('fills every slot, no photo twice: $name', ({ photos }) => {
    const collage = deal(photos, seeded());
    const used = wallIds(collage);
    expect(used).toHaveLength(8);
    expect(new Set(used).size).toBe(8);
  });

  it('gives a slot a photo of its own shape when one is free', () => {
    const collage = deal(album(9, 6, 9), seeded());
    for (const slot of slots) expect(collage.shown[slot.id]?.shape).toBe(slot.shape);
  });

  it.each([1, 2, 3])('gives %i photos a place each', (count) => {
    const collage = deal(album(0, count, 0), seeded());
    expect(new Set(wallIds(collage)).size).toBe(count);
    expect(wallIds(collage)).toHaveLength(count);
  });

  it.each([4, 5, 7])(
    'fills the eight with %i photos, all of them, never twice side by side',
    (count) => {
      const photos = album(0, count, 0);
      const first = deal(photos, seeded());
      expect(new Set(wallIds(first)).size).toBe(count);
      for (const collage of [first, ...play(photos, 60, first)]) {
        expect(wallIds(collage)).toHaveLength(8);
        for (const [slot, list] of Object.entries(full.neighbors)) {
          for (const each of list) {
            expect(collage.shown[slot]?.id).not.toBe(collage.shown[each]?.id);
          }
        }
      }
    },
  );

  it('fills nothing with no photos', () => {
    const collage = deal([], seeded());
    expect(wallIds(collage)).toEqual([]);
  });
});

describe('which slot changes', () => {
  it.each([
    [1, 'tall-1'],
    [2, 'tall-2'],
    [7, 'square-3'],
    [8, 'tall-1'],
    [29, 'tall-1'],
    [30, 'big'],
    [31, 'tall-2'],
    [60, 'big'],
  ])('turn %i is %s', (turn, id) => {
    expect(slotForTurn(turn).id).toBe(id);
  });
});

describe('turning over', () => {
  it.each(albums)(
    'shows every photo, and half the album between two showings of one: $name',
    ({ photos }) => {
      let before = deal(photos, seeded());
      const arrivals = [...wallIds(before)];
      for (const collage of play(photos, 600, before)) {
        arrivals.push(...wallIds(collage).filter((id) => !wallIds(before).includes(id)));
        before = collage;
      }
      expect(new Set(arrivals).size).toBe(photos.length);
      let fewest = photos.length;
      for (const [at, id] of arrivals.entries()) {
        const next = arrivals.indexOf(id, at + 1);
        if (next !== -1) fewest = Math.min(fewest, new Set(arrivals.slice(at + 1, next)).size);
      }
      expect(fewest).toBeGreaterThanOrEqual(Math.floor(photos.length / 2) - 1);
    },
  );

  it.each(albums)('never has two slots showing the same photo: $name', ({ photos }) => {
    for (const collage of play(photos, 200)) {
      const ids = wallIds(collage);
      expect(new Set(ids).size).toBe(ids.length);
      expect(ids).toHaveLength(8);
    }
  });

  it('changes one slot a turn and nothing else', () => {
    const photos = album(9, 6, 9);
    const before = deal(photos, seeded());
    const after = advance(before, photos, everyPace, seeded());
    const changed = slots.filter((slot) => before.shown[slot.id]?.id !== after.shown[slot.id]?.id);
    expect(changed.map((slot) => slot.id)).toEqual(['tall-1']);
  });

  it.each([1, 2, 3])('leaves %i photos where they are', (count) => {
    const photos = album(count, 0, 0);
    const first = deal(photos, seeded());
    expect(play(photos, 50, first).at(-1)?.shown).toEqual(first.shown);
  });

  it('plays the album in its own order when shuffle is off', () => {
    const photos = album(9, 6, 9);
    const pace = { ...everyPace, shuffle: false };
    const first = deal(photos, () => 0);
    expect(first.shown['big']?.id).toBe('wide-0');
    expect(first.shown['tall-1']?.id).toBe('tall-0');
    const next = advance(first, photos, pace);
    expect(next.shown['tall-1']?.id).toBe('tall-2');
  });
});

describe('a picture that does not load', () => {
  it('is replaced in its slot by another photo, and never chosen again', () => {
    const photos = album(9, 6, 9);
    let collage = deal(photos, seeded());
    const broken = collage.shown['big'];
    expect(broken).toBeDefined();
    collage = skip(collage, photos, broken?.id ?? '', seeded());
    expect(collage.shown['big']).toBeDefined();
    expect(collage.shown['big']?.id).not.toBe(broken?.id);
    for (const each of play(photos, 200, collage)) {
      expect(wallIds(each)).not.toContain(broken?.id);
    }
  });

  it('leaves the slot empty when no photo is left', () => {
    const photos = album(1, 0, 0);
    const collage = skip(deal(photos, seeded()), photos, 'wide-0', seeded());
    expect(wallIds(collage)).toEqual([]);
  });
});

function slotAt(id: string) {
  return slots.find((slot) => slot.id === id);
}

describe('the crop', () => {
  const tall = make('tall', 1)[0];
  const wide = make('wide', 1)[0];
  it.each([
    ['a tall photo in a wide slot keeps its upper middle', tall, 'big', '50% 30%'],
    ['a tall photo in a square slot keeps its upper middle', tall, 'square-1', '50% 30%'],
    ['a tall photo in a tall slot is centered', tall, 'tall-1', undefined],
    ['a wide photo in a tall slot is centered', wide, 'tall-1', undefined],
    [
      'a photo with a focus point keeps it',
      wide && { ...wide, focus: { x: 0.25, y: 0.5 } },
      'tall-1',
      '25% 50%',
    ],
    [
      'a face at the top left',
      wide && { ...wide, focus: { x: 0.1, y: 0.2 } },
      'square-1',
      '10% 20%',
    ],
    [
      'a face at the bottom right',
      tall && { ...tall, focus: { x: 0.9, y: 0.85 } },
      'big',
      '90% 85%',
    ],
  ])('%s', (_name, photo, slot, position) => {
    const where = slotAt(slot);
    if (!photo || !where) throw new Error('no photo');
    expect(cropFor(photo, where)).toBe(position);
  });
});

/*
A portrait shot sideways: the camera stored 4000 by 3000 and wrote EXIF
orientation 6, so it is shown 3000 across and 4000 down, and Immich's face
box is in those shown pixels (internal/idle/immich_rotated_test.go holds the
server half). The server's focus for the face at x 600 to 900, y 2800 to 3160
is its center as fractions of the shown picture.
*/
describe('the crop of a photo shot sideways keeps its face in view', () => {
  const shown = { width: 3000, height: 4000 };
  const face = { left: 600 / 3000, right: 900 / 3000, top: 2800 / 4000, bottom: 3160 / 4000 };
  const focus = { x: (600 + 900) / 2 / 3000, y: (2800 + 3160) / 2 / 4000 };

  // What object-fit: cover shows at an object-position, as fractions of the picture.
  function visible(position: string | undefined, slotAspect: number) {
    const [px = 0.5, py = 0.5] = (position?.match(/[\d.]+/g) ?? ['50', '50']).map(
      (each) => Number(each) / 100,
    );
    const aspect = shown.width / shown.height;
    const across = Math.min(1, slotAspect / aspect);
    const down = Math.min(1, aspect / slotAspect);
    return {
      left: px * (1 - across),
      right: px * (1 - across) + across,
      top: py * (1 - down),
      bottom: py * (1 - down) + down,
    };
  }

  const sideways = make('tall', 1)[0];
  it.each([
    ['the wall big slot', 'big', 16 / 9],
    ['a wall square slot', 'square-1', 1],
    ['a wall tall slot', 'tall-1', 0.6],
    ['the phone square slot', 'square-1', 1.1],
    ['the phone wide slot', 'big', 2],
  ])('%s', (_name, slot, aspect) => {
    const where = slotAt(slot);
    if (!sideways || !where) throw new Error('no photo');
    const window = visible(cropFor({ ...sideways, focus }, where), aspect);
    expect(window.left).toBeLessThanOrEqual(face.left);
    expect(window.right).toBeGreaterThanOrEqual(face.right);
    expect(window.top).toBeLessThanOrEqual(face.top);
    expect(window.bottom).toBeGreaterThanOrEqual(face.bottom);
  });

  it('would miss the face if the box were read in the sensor orientation', () => {
    const where = slotAt('big');
    if (!sideways || !where) throw new Error('no photo');
    const window = visible(
      cropFor({ ...sideways, focus: { x: focus.y, y: focus.x } }, where),
      16 / 9,
    );
    expect(window.bottom).toBeLessThan(face.bottom);
  });
});
