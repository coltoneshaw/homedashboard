/**
The shape of a photo and of a place for it. A photo only goes in a slot of
its own shape, so a face is never cropped away.
*/
export type Shape = 'wide' | 'tall' | 'square';

export interface Photo {
  id: string;
  shape: Shape;
  /**
  Where the bytes are; the slot adds the size it needs.
  */
  url: string;
  /**
  The photo's dominant color, the slot's background until it has loaded.
  */
  color: string;
}

export interface Slot {
  id: string;
  shape: Shape;
  /**
  The big one: the wide slot in the top left. It changes least often.
  */
  isBig?: true;
}

/**
The eight places, in the order they are drawn: three wide, two tall, three
square. The first row is the big wide one and two tall; the second is five
small ones. The layout never moves.
*/
const big: Slot = { id: 'big', shape: 'wide', isBig: true };
const small: readonly Slot[] = [
  { id: 'tall-1', shape: 'tall' },
  { id: 'tall-2', shape: 'tall' },
  { id: 'square-1', shape: 'square' },
  { id: 'wide-1', shape: 'wide' },
  { id: 'square-2', shape: 'square' },
  { id: 'wide-2', shape: 'wide' },
  { id: 'square-3', shape: 'square' },
];
export const slots: readonly Slot[] = [big, ...small];

/**
How the wall plays the album, from the server's settings for it.
*/
export interface Pace {
  /**
  Seconds between one small slot changing and the next.
  */
  slotSeconds: number;
  /**
  Minutes between the big slot changing.
  */
  bigSlotMinutes: number;
  fadeSeconds: number;
  /**
  Off plays the album in its own order.
  */
  shuffle: boolean;
}

export const everyPace: Pace = {
  slotSeconds: 10,
  bigSlotMinutes: 5,
  fadeSeconds: 2,
  shuffle: true,
};

/**
How many turns between the big slot's changes.
*/
export function bigEvery(pace: Pace) {
  return Math.max(1, Math.round((pace.bigSlotMinutes * 60) / pace.slotSeconds));
}

/**
What is in each slot (by photo id), and which photos of each shape have been
shown since the last time all of that shape had been.
*/
export interface Collage {
  shown: Readonly<Record<string, Photo | undefined>>;
  seen: Readonly<Record<Shape, readonly string[]>>;
  turn: number;
  /**
  Photos whose picture did not load: never chosen again.
  */
  failed: readonly string[];
}

type Random = () => number;

/**
The ids of the photos on the wall now.
*/
export function wallIds(collage: Collage): string[] {
  const ids: string[] = [];
  for (const photo of Object.values(collage.shown)) {
    if (photo) ids.push(photo.id);
  }
  return ids;
}

/**
The photo order for a pace: shuffled, or the album's own.
*/
export function randomFor(pace: Pace): Random {
  return pace.shuffle ? Math.random : () => 0;
}

function pickOne<T>(items: readonly T[], random: Random): T | undefined {
  return items[Math.floor(random() * items.length)];
}

/**
The photo that goes in a slot next: of its shape, not on the wall now, and
not shown since every photo of the shape was last shown. When all of the
shape have been shown the round starts again, with what is on the wall now
and what was shown last counted as shown. Nothing when the album has no photo of that shape that is
not already on the wall.
*/
function choose(
  photos: readonly Photo[],
  collage: Collage,
  slot: Slot,
  random: Random,
): { photo: Photo; seen: readonly string[] } | undefined {
  const own = photos.filter(
    (photo) => photo.shape === slot.shape && !collage.failed.includes(photo.id),
  );
  const onWall = new Set(wallIds(collage));
  const seen = new Set(collage.seen[slot.shape]);
  const fresh = own.filter((photo) => !seen.has(photo.id) && !onWall.has(photo.id));
  if (fresh.length > 0) {
    const photo = pickOne(fresh, random);
    return photo && { photo, seen: [...seen, photo.id] };
  }
  // A new round. What left the wall last stays out of it a while, so a photo
  // that has just gone does not come straight back: the round holds back all
  // but the photos that have been off the wall longest.
  const places = slots.filter((each) => each.shape === slot.shape).length;
  const order = collage.seen[slot.shape];
  const off = order.filter((id) => !onWall.has(id));
  const spare = Math.max(0, own.length - places - 1);
  const held = new Set(off.slice(Math.max(0, off.length - spare)));
  const again = own.filter((photo) => !onWall.has(photo.id));
  const rested = again.filter((each) => !held.has(each.id));
  const photo = pickOne(rested, random) ?? pickOne(again, random);
  if (!photo) return undefined;
  const kept = order.filter((id) => onWall.has(id) || held.has(id));
  return { photo, seen: [...kept.filter((id) => id !== photo.id), photo.id] };
}

/**
Fills the eight slots from an album. A shape with fewer photos than places
leaves the extra places empty rather than showing one twice.
*/
export function deal(photos: readonly Photo[], random: Random = Math.random): Collage {
  let collage: Collage = {
    shown: {},
    seen: { wide: [], tall: [], square: [] },
    turn: 0,
    failed: [],
  };
  for (const slot of slots) {
    collage = put(collage, photos, slot, random);
  }
  return collage;
}

function put(collage: Collage, photos: readonly Photo[], slot: Slot, random: Random): Collage {
  const chosen = choose(photos, collage, slot, random);
  if (!chosen) return collage;
  return {
    ...collage,
    shown: { ...collage.shown, [slot.id]: chosen.photo },
    seen: { ...collage.seen, [slot.shape]: chosen.seen },
  };
}

/**
Which slot changes on a turn: the small ones in turn, and every so many
turns (five minutes) the big one.
*/
export function slotForTurn(turn: number, every: number = bigEvery(everyPace)): Slot {
  if (turn > 0 && turn % every === 0) return big;
  const smallTurns = turn - Math.floor(turn / every);
  return small[(smallTurns - 1 + small.length) % small.length] ?? big;
}

/**
One change: the next turn's slot gets a new photo of its shape.
*/
export function advance(
  collage: Collage,
  photos: readonly Photo[],
  pace: Pace = everyPace,
  random: Random = randomFor(pace),
) {
  const turn = collage.turn + 1;
  return put({ ...collage, turn }, photos, slotForTurn(turn, bigEvery(pace)), random);
}

/**
A photo whose picture did not load: it is never chosen again, and the slot
that held it gets the next photo of its shape. If there is none the slot
keeps its color.
*/
export function skip(
  collage: Collage,
  photos: readonly Photo[],
  id: string,
  random: Random = Math.random,
): Collage {
  if (collage.failed.includes(id)) return collage;
  const next = { ...collage, failed: [...collage.failed, id] };
  const slot = slots.find((each) => collage.shown[each.id]?.id === id);
  return slot ? put(next, photos, slot, random) : next;
}

/**
One slot gets its next photo outside the turns, as a wave's extra cards do:
the turn count, and so the big slot's rhythm, stays as it was.
*/
export function refill(
  collage: Collage,
  photos: readonly Photo[],
  slot: Slot,
  pace: Pace = everyPace,
): Collage {
  return put(collage, photos, slot, randomFor(pace));
}
