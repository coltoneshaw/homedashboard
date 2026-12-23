import { describe, expect, it } from 'vitest';
import { advance, deal, everyPace, skip, slotForTurn, slots, wallIds } from './collage';
import type { Photo, Shape } from './collage';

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

describe('the eight slots', () => {
  it('are three wide, two tall and three square', () => {
    const count = (shape: Shape) => slots.filter((slot) => slot.shape === shape).length;
    expect([count('wide'), count('tall'), count('square')]).toEqual([3, 2, 3]);
    expect(slots).toHaveLength(8);
  });
});

describe('dealing an album', () => {
  it.each([
    ['a full album', album(9, 6, 9), 8],
    ['an album with one of each shape', album(1, 1, 1), 3],
    ['no photos', [], 0],
    ['only wide photos', album(5, 0, 0), 3],
  ])('puts a photo only in a slot of its own shape, none twice: %s', (_name, photos, filled) => {
    const collage = deal(photos, seeded());
    for (const slot of slots) {
      const photo = collage.shown[slot.id];
      if (photo) expect(photo.shape).toBe(slot.shape);
    }
    const used = wallIds(collage);
    expect(used).toHaveLength(filled);
    expect(new Set(used).size).toBe(used.length);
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
  it('does not show a photo again until the others of its shape were shown', () => {
    const photos = album(9, 6, 9);
    let collage = deal(photos, seeded());
    const random = seeded();
    const arrivals: string[] = [];
    for (let turn = 0; turn < 600; turn += 1) {
      const before = collage;
      collage = advance(collage, photos, everyPace, random);
      const slot = slotForTurn(collage.turn);
      const now = collage.shown[slot.id];
      if (now && slot.shape === 'wide' && now.id !== before.shown[slot.id]?.id)
        arrivals.push(now.id);
    }
    // Nine wide photos: four other arrivals come before one returns.
    for (let start = 0; start + 4 <= arrivals.length; start += 1) {
      expect(new Set(arrivals.slice(start, start + 4)).size).toBe(4);
    }
    expect(new Set(arrivals).size).toBe(9);
  });

  it('never has two slots showing the same photo', () => {
    const photos = album(4, 3, 4);
    let collage = deal(photos, seeded());
    const random = seeded();
    for (let turn = 0; turn < 120; turn += 1) {
      collage = advance(collage, photos, everyPace, random);
      const ids = wallIds(collage);
      expect(new Set(ids).size).toBe(ids.length);
    }
  });

  it('changes one slot a turn and nothing else', () => {
    const photos = album(9, 6, 9);
    const before = deal(photos, seeded());
    const after = advance(before, photos, everyPace, seeded());
    const changed = slots.filter((slot) => before.shown[slot.id]?.id !== after.shown[slot.id]?.id);
    expect(changed.map((slot) => slot.id)).toEqual(['tall-1']);
  });

  it('plays the album in its own order when shuffle is off', () => {
    const photos = album(9, 6, 9);
    const pace = { ...everyPace, shuffle: false };
    const first = deal(photos, () => 0);
    expect(first.shown['big']?.id).toBe('wide-0');
    const next = advance(first, photos, pace);
    expect(next.shown['tall-1']?.id).toBe('tall-2');
  });
});

describe('a picture that does not load', () => {
  it('is replaced in its slot by another of the same shape, and never chosen again', () => {
    const photos = album(9, 6, 9);
    let collage = deal(photos, seeded());
    const broken = collage.shown['big'];
    expect(broken).toBeDefined();
    collage = skip(collage, photos, broken?.id ?? '', seeded());
    expect(collage.shown['big']?.shape).toBe('wide');
    expect(collage.shown['big']?.id).not.toBe(broken?.id);
    const random = seeded();
    for (let turn = 0; turn < 200; turn += 1) {
      collage = advance(collage, photos, everyPace, random);
      expect(wallIds(collage)).not.toContain(broken?.id);
    }
  });

  it('leaves the slot as it is when no other photo of its shape is left', () => {
    const photos = album(3, 0, 0);
    let collage = deal(photos, seeded());
    const broken = collage.shown['big'];
    collage = skip(collage, photos, broken?.id ?? '', seeded());
    expect(collage.shown['big']?.id).toBe(broken?.id);
  });
});
