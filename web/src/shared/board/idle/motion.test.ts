import { describe, expect, it } from 'vitest';
import { deal, everyPace } from './collage';
import type { Photo, Shape } from './collage';
import {
  driftFor,
  motion,
  moveMs,
  neighbors,
  nextDirection,
  nextKind,
  start,
  step,
} from './motion';
import type { Direction, Kind, Show } from './motion';

function make(shape: Shape, count: number): Photo[] {
  return Array.from({ length: count }, (_, index) => ({
    id: `${shape}-${String(index)}`,
    shape,
    url: `/p/${shape}-${String(index)}`,
    color: '#445566',
  }));
}

const photos = [...make('wide', 12), ...make('tall', 8), ...make('square', 12)];

// A fixed "random": the same every run, so a failure can be read.
function seeded(seed = 7) {
  let value = seed;
  return () => {
    value = (value * 48_271) % 2_147_483_647;
    return value / 2_147_483_647;
  };
}

/**
Plays turns from a fresh deal and gives each show after a turn.
*/
function play(turns: number, { isCalm = false, seed = 7 } = {}) {
  const random = seeded(seed);
  let show: Show = start(deal(photos, random));
  const shows: Show[] = [];
  for (let turn = 1; turn <= turns; turn += 1) {
    show = step(show, photos, everyPace, { isCalm, random });
    shows.push(show);
  }
  return shows;
}

/**
The slots a turn changed, and how.
*/
function changed(before: Show, after: Show) {
  return Object.keys(after.moves).filter((slot) => after.moves[slot] !== before.moves[slot]);
}

describe('the timings', () => {
  it.each([
    ['a flip', motion.kinds.flip.ms, 900],
    ['a slide', motion.kinds.slide.ms, 700],
    ['a wave between cards', motion.waveStaggerMs, 150],
    ['a wave, in turns (two minutes at ten seconds)', motion.waveEveryTurns, 12],
    ['the wake', motion.wakeMs, 200],
  ])('%s is %i', (_name, value, expected) => {
    expect(value).toBe(expected);
  });

  it('deals all eight slots in about a second', () => {
    const total = 7 * motion.dealStaggerMs + motion.dealMs;
    expect(total).toBeGreaterThanOrEqual(900);
    expect(total).toBeLessThanOrEqual(1500);
  });

  it.each([
    ['a flip', { kind: 'flip', direction: 'left', delayMs: 0 }, 900],
    ['a wave card', { kind: 'flip', direction: 'up', delayMs: 300 }, 1200],
    ['a slide', { kind: 'slide', direction: 'right', delayMs: 0 }, 700],
    ['a fade, from the pace', { kind: 'fade', direction: 'left', delayMs: 0 }, 2000],
  ] as const)('%s plays for %i ms', (_name, move, ms) => {
    expect(moveMs(move, everyPace)).toBe(ms);
  });
});

describe('the next kind', () => {
  it.each<[Kind[], Kind[]]>([
    [[], ['flip', 'slide']],
    [['zoom'], ['flip', 'slide']],
    [['flip'], ['slide']],
    [['slide'], ['flip']],
    [['zoom', 'flip'], ['slide']],
    [['flip', 'slide'], ['zoom']],
    [['slide', 'flip'], ['zoom']],
  ])('after %j is one of %j', (recent, allowed) => {
    for (const seed of [1, 2, 3, 4, 5]) {
      expect(allowed).toContain(nextKind(recent, seeded(seed)));
    }
  });

  it('is never the same twice in a row, over many turns', () => {
    const kinds: Kind[] = [];
    let before = start(deal(photos, seeded()));
    for (const show of play(200)) {
      const slots = changed(before, show);
      kinds.push(slots.length === 1 ? (show.moves[slots[0] ?? '']?.kind ?? 'fade') : 'flip');
      before = show;
    }
    for (let index = 1; index < kinds.length; index += 1) {
      expect(kinds[index]).not.toBe(kinds[index - 1]);
    }
    expect(new Set(kinds)).toEqual(new Set(['flip', 'slide', 'zoom']));
  });
});

describe('the direction', () => {
  it.each(Object.keys(neighbors))('of %s is not the way a neighbor last went', (slot) => {
    const held = Object.fromEntries(
      (neighbors[slot] ?? []).map((each, index): [string, Direction] => [
        each,
        index % 2 === 0 ? 'left' : 'up',
      ]),
    );
    for (const seed of [1, 2, 3, 4, 5]) {
      expect(['right', 'down']).toContain(nextDirection(slot, held, seeded(seed)));
    }
  });

  it('every neighbor of a slot names it back', () => {
    for (const [slot, list] of Object.entries(neighbors)) {
      for (const each of list) expect(neighbors[each]).toContain(slot);
    }
  });
});

describe('the wave', () => {
  it.each([1, 2, 3, 4, 5, 6])(
    'turns three or four cards 150 ms apart, all flips (seed %i)',
    (seed) => {
      const shows = play(motion.waveEveryTurns, { seed });
      const before = shows.at(-2);
      const wave = shows.at(-1);
      if (!before || !wave) throw new Error('no turns played');
      const cards = changed(before, wave);
      expect(cards.length).toBeGreaterThanOrEqual(3);
      expect(cards.length).toBeLessThanOrEqual(4);
      const moves = cards.map((slot) => wave.moves[slot]);
      expect(moves.map((move) => move?.kind)).toEqual(cards.map(() => 'flip'));
      expect(moves.map((move) => move?.delayMs ?? 0).toSorted((a, b) => a - b)).toEqual(
        cards.map((_, index) => index * 150),
      );
      // Each card shows a new photo, and none is on the wall twice.
      for (const slot of cards) {
        expect(wave.collage.shown[slot]?.id).not.toBe(before.collage.shown[slot]?.id);
      }
      const ids = Object.values(wave.collage.shown).map((photo) => photo?.id);
      expect(new Set(ids).size).toBe(ids.length);
    },
  );

  it('keeps the big slot to its five minutes', () => {
    const shows = play(60);
    const bigTurns = shows
      .map((show, index) => ({ show, before: shows[index - 1], turn: index + 1 }))
      .filter(
        ({ show, before }) => before && show.collage.shown['big'] !== before.collage.shown['big'],
      )
      .map(({ turn }) => turn);
    expect(bigTurns).toEqual([30, 60]);
  });

  it('does not come on a calm screen, which only fades', () => {
    const shows = play(30, { isCalm: true });
    let before = start(deal(photos, seeded()));
    for (const show of shows) {
      const slots = changed(before, show);
      expect(slots).toHaveLength(1);
      expect(show.moves[slots[0] ?? '']?.kind).toBe('fade');
      before = show;
    }
  });
});

describe('the drift', () => {
  it.each([
    ['a small slot, for the seven turns it shows', false, 72_000, 1.05],
    ['the big slot, for its five minutes, most of all', true, 302_000, 1.09],
  ])('of %s', (_name, isBig, ms, scale) => {
    const drift = driftFor('wide-3', isBig, everyPace);
    expect(drift.ms).toBe(ms);
    expect(drift.scale).toBe(scale);
    expect(drift.steps).toBe(ms / motion.drift.stepMs);
    // It never moves further than it grew, so no edge of the slot shows.
    expect(Math.abs(drift.x)).toBeLessThan((scale - 1) / 2);
    expect(Math.abs(drift.y)).toBeLessThan((scale - 1) / 2);
  });
});
