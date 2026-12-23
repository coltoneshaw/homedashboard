import { advance, bigEvery, refill, slotForTurn, slots } from './collage';
import type { Collage, Pace, Photo } from './collage';

/**
How a slot turns to its next photo. A card flip, a slide, a soft zoom
through, or for a screen that asks for less motion a plain fade.
*/
export type Kind = 'flip' | 'slide' | 'zoom' | 'fade';

/**
The way a change moves: the side a slide pushes toward, or the way a card
turns over.
*/
export type Direction = 'left' | 'right' | 'up' | 'down';

/**
Every timing of the idle wall's motion, in one place.
*/
export const motion = {
  /**
  How long each kind of change takes, and the ease it settles with. The fade
  takes the server's `fadeSeconds` instead.
  */
  kinds: {
    flip: { ms: 900, ease: 'cubic-bezier(0.3, 1.15, 0.5, 1)' },
    slide: { ms: 700, ease: 'cubic-bezier(0.22, 0.9, 0.24, 1)' },
    zoom: { ms: 1200, ease: 'cubic-bezier(0.45, 0, 0.25, 1)' },
  },
  /**
  A wave comes on every so many turns: two minutes at a slot every ten
  seconds.
  */
  waveEveryTurns: 12,
  /**
  How many cards a wave turns, fewest and most.
  */
  waveCards: { fewest: 3, most: 4 },
  waveStaggerMs: 150,
  /**
  When the wall goes idle the slots deal in one after another, about a
  second for all eight.
  */
  dealStaggerMs: 125,
  dealMs: 500,
  /**
  A touch lifts the collage away this fast; the wall under it works at once.
  */
  wakeMs: 200,
  /**
  The clock card's glide to its next corner on the hour.
  */
  clockGlideMs: 2400,
  /**
  A picture that arrives late fades in over this.
  */
  loadFadeMs: 600,
  /**
  The slow drift of a photo while it shows: how much bigger it gets and how
  far it moves, as fractions of the slot. The big slot drifts most.
  */
  drift: {
    small: { grow: 0.05, shift: 0.02 },
    big: { grow: 0.09, shift: 0.035 },
    /**
    It moves in steps this far apart, each too small to see, so the screen
    is drawn again twice a second rather than every frame.
    */
    stepMs: 500,
  },
} as const;

/**
One slot's change, as the slot plays it.
*/
export interface Move {
  kind: Kind;
  direction: Direction;
  /**
  How long after the change it starts: a wave's later cards wait their turn.
  */
  delayMs: number;
}

/**
The collage and what is playing on it: each slot's last change, the last two
kinds played, and each slot's last direction.
*/
export interface Show {
  collage: Collage;
  moves: Readonly<Record<string, Move | undefined>>;
  recent: readonly Kind[];
  directions: Readonly<Record<string, Direction | undefined>>;
}

type Random = () => number;

const directions: readonly Direction[] = ['left', 'right', 'up', 'down'];

/**
The slots that touch each one, side by side or one above the other.
*/
export const neighbors: Readonly<Record<string, readonly string[]>> = {
  big: ['tall-1', 'square-1', 'wide-1', 'square-2'],
  'tall-1': ['big', 'tall-2', 'square-2', 'wide-2'],
  'tall-2': ['tall-1', 'wide-2', 'square-3'],
  'square-1': ['big', 'wide-1'],
  'wide-1': ['big', 'square-1', 'square-2'],
  'square-2': ['big', 'tall-1', 'wide-1', 'wide-2'],
  'wide-2': ['tall-1', 'tall-2', 'square-2', 'square-3'],
  'square-3': ['tall-2', 'wide-2'],
};

function pickOne<T>(items: readonly T[], random: Random): T | undefined {
  return items[Math.floor(random() * items.length)];
}

/**
The kind of the next change: never the one just played, and the soft zoom
when the flip and the slide have both just played.
*/
export function nextKind(recent: readonly Kind[], random: Random): Kind {
  const last = recent.at(-1);
  const lately = recent.slice(-2);
  if (lately.includes('flip') && lately.includes('slide')) return 'zoom';
  const choices = (['flip', 'slide'] as const).filter((kind) => kind !== last);
  return pickOne(choices, random) ?? 'flip';
}

/**
The way a slot's change moves: not the way any of its neighbors last moved,
so two side by side never turn the same way one after the other.
*/
export function nextDirection(
  slot: string,
  held: Readonly<Record<string, Direction | undefined>>,
  random: Random,
): Direction {
  const taken = new Set((neighbors[slot] ?? []).map((each) => held[each]));
  const free = directions.filter((direction) => !taken.has(direction));
  return pickOne(free.length > 0 ? free : directions, random) ?? 'left';
}

/**
The first show, before anything has changed.
*/
export function start(collage: Collage): Show {
  return { collage, moves: {}, recent: [], directions: {} };
}

const small = slots.filter((slot) => slot.isBig !== true);

/**
One turn. The turn's slot gets its next photo with a change of its own kind;
every `waveEveryTurns` the next few small slots turn over with it, one after
another, like cards. A calm screen (one that asks for less motion) only
fades, and has no wave.
*/
export function step(
  show: Show,
  photos: readonly Photo[],
  pace: Pace,
  { isCalm, random }: { isCalm: boolean; random: Random },
): Show {
  const turn = show.collage.turn + 1;
  const slot = slotForTurn(turn, bigEvery(pace));
  let collage = advance(show.collage, photos, pace);
  const isWave = !isCalm && slot.isBig !== true && turn % motion.waveEveryTurns === 0;
  if (!isWave) {
    // The turn before a wave is not a flip, so no flip plays twice in a row.
    const isBeforeWave = (turn + 1) % motion.waveEveryTurns === 0;
    const recent = isBeforeWave ? [...show.recent, 'flip' as const] : show.recent;
    const kind = isCalm ? 'fade' : nextKind(recent, random);
    const direction = nextDirection(slot.id, show.directions, random);
    return {
      collage,
      moves: { ...show.moves, [slot.id]: { kind, direction, delayMs: 0 } },
      recent: [...show.recent, kind].slice(-2),
      directions: { ...show.directions, [slot.id]: direction },
    };
  }
  const { fewest, most } = motion.waveCards;
  const count = fewest + Math.floor(random() * (most - fewest + 1));
  const first = small.indexOf(slot);
  const cards = Array.from({ length: count }, (_, index) => small[(first + index) % small.length]);
  const moves = { ...show.moves };
  const held = { ...show.directions };
  for (const [index, card] of cards.entries()) {
    if (!card) continue;
    if (index > 0) collage = refill(collage, photos, card, pace);
    const direction = nextDirection(card.id, held, random);
    held[card.id] = direction;
    moves[card.id] = { kind: 'flip', direction, delayMs: index * motion.waveStaggerMs };
  }
  return { collage, moves, recent: ['flip'], directions: held };
}

/**
How long a move plays, its delay included.
*/
export function moveMs(move: Move, pace: Pace) {
  const length = move.kind === 'fade' ? pace.fadeSeconds * 1000 : motion.kinds[move.kind].ms;
  return move.delayMs + length;
}

/**
A photo's drift while it shows: how long (the time it stays in its slot),
how much it grows and which way it moves. The way is read from the photo's
id, so the same photo drifts the same way each time.
*/
export function driftFor(id: string, isBig: boolean, pace: Pace) {
  let hash = 0;
  for (const character of id) hash = (hash * 31 + (character.codePointAt(0) ?? 0)) % 9973;
  const { grow, shift } = isBig ? motion.drift.big : motion.drift.small;
  const ms = isBig ? pace.bigSlotMinutes * 60_000 : pace.slotSeconds * 1000 * small.length;
  const total = ms + pace.fadeSeconds * 1000;
  return {
    ms: total,
    steps: Math.max(1, Math.round(total / motion.drift.stepMs)),
    scale: 1 + grow,
    x: (hash % 2 === 0 ? 1 : -1) * shift,
    y: (hash % 3 === 0 ? 1 : -1) * shift,
  };
}

/**
How dark the layer over the photos is for a brightness: none at 100
percent, nine tenths at 10.
*/
export function dimOpacity(dimPercent: number) {
  const brightness = Math.min(100, Math.max(10, dimPercent));
  return (100 - brightness) / 100;
}
