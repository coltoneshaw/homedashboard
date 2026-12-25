/**
The shape of a photo and of a place for it. A slot takes a photo of any
shape, cropped to fill it; it prefers one of its own shape when one is free.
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
  /**
  The point the crop keeps in view, as fractions of the width and height
  from the top left: the server's focusX and focusY, when it sends them.
  */
  focus?: { x: number; y: number };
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
The places on the wall and how they are laid out. A full album fills eight;
one, two or three photos get that many large places, so the same picture is
never on the wall twice.
*/
export interface Layout {
  name: 'one' | 'two' | 'three' | 'full';
  slots: readonly Slot[];
  /**
  The slots that touch each one, side by side or one above the other.
  */
  neighbors: Readonly<Record<string, readonly string[]>>;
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

export const full: Layout = {
  name: 'full',
  slots,
  neighbors: {
    big: ['tall-1', 'square-1', 'wide-1', 'square-2'],
    'tall-1': ['big', 'tall-2', 'square-2', 'wide-2'],
    'tall-2': ['tall-1', 'wide-2', 'square-3'],
    'square-1': ['big', 'wide-1'],
    'wide-1': ['big', 'square-1', 'square-2'],
    'square-2': ['big', 'tall-1', 'wide-1', 'wide-2'],
    'wide-2': ['tall-1', 'tall-2', 'square-2', 'square-3'],
    'square-3': ['tall-2', 'wide-2'],
  },
};

const few: readonly Layout[] = [
  { name: 'one', slots: [{ id: 'one', shape: 'wide', isBig: true }], neighbors: {} },
  {
    name: 'two',
    slots: [
      { id: 'two-1', shape: 'square', isBig: true },
      { id: 'two-2', shape: 'square', isBig: true },
    ],
    neighbors: { 'two-1': ['two-2'], 'two-2': ['two-1'] },
  },
  {
    name: 'three',
    slots: [
      { id: 'three-1', shape: 'wide', isBig: true },
      { id: 'three-2', shape: 'square', isBig: true },
      { id: 'three-3', shape: 'square', isBig: true },
    ],
    neighbors: {
      'three-1': ['three-2', 'three-3'],
      'three-2': ['three-1', 'three-3'],
      'three-3': ['three-1', 'three-2'],
    },
  },
];

/**
The layout for an album of so many photos: one to three get their own
large places; four and more fill the eight.
*/
export function layoutFor(count: number): Layout {
  return few[count - 1] ?? full;
}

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
What is in each slot, and the photos still to come this round: every photo
in the album is shown once before any is shown again.
*/
export interface Collage {
  layout: Layout;
  shown: Readonly<Record<string, Photo | undefined>>;
  /**
  The ids still to show this round, in the order they come.
  */
  deck: readonly string[];
  /**
  The ids shown last, newest at the end, half the album or the wall's worth,
  whichever is more: a new round puts them at its end in the order they
  were shown, so a photo shown late in one round comes late in the next.
  */
  recent: readonly string[];
  turn: number;
  /**
  Photos whose picture did not load: never chosen again.
  */
  failed: readonly string[];
}

type Random = () => number;

/**
The ids of the photos on the wall now, a photo twice if it is in two slots.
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

/**
The items in a new order. A random that always answers 0 keeps them as
they are, so shuffle off plays the album in its own order.
*/
function shuffled<T>(items: readonly T[], random: Random): T[] {
  const order = [...items];
  for (let index = 0; index < order.length - 1; index += 1) {
    const other = index + Math.floor(random() * (order.length - index));
    const here = order[index];
    const there = order[other];
    if (here === undefined || there === undefined) continue;
    order[index] = there;
    order[other] = here;
  }
  return order;
}

/**
The first of the photos whose shape suits the slot, or the first of any.
*/
function suited(candidates: readonly Photo[], slot: Slot) {
  return candidates.find((photo) => photo.shape === slot.shape) ?? candidates[0];
}

/**
The photo that goes in a slot next. It comes from this round's deck and is
not on the wall now; when the deck has none a new round starts. An album
smaller than the wall shows a photo twice, but never in two slots side by
side when it can help it, and the one shown least goes first. Nothing when
every photo has failed.
*/
function choose(
  photos: readonly Photo[],
  collage: Collage,
  slot: Slot,
  random: Random,
): Pick<Collage, 'deck' | 'recent'> & { photo: Photo | undefined } {
  const usable = photos.filter((photo) => !collage.failed.includes(photo.id));
  const byId = new Map(usable.map((photo) => [photo.id, photo]));
  const onWall = new Set(wallIds(collage));
  const fromDeck = (deck: readonly string[]) =>
    deck.flatMap((id) => {
      const photo = byId.get(id);
      return photo && !onWall.has(id) ? [photo] : [];
    });
  let deck = collage.deck;
  let candidates = fromDeck(deck);
  if (candidates.length === 0) {
    // A new round has every photo. What is on the wall or was shown last goes
    // at its end, longest gone first, so nothing comes straight back.
    const order = shuffled(
      usable.map((photo) => photo.id),
      random,
    );
    const isLate = (id: string) => onWall.has(id) || collage.recent.includes(id);
    const late = order
      .filter((id) => isLate(id))
      .toSorted((one, other) => collage.recent.indexOf(one) - collage.recent.indexOf(other));
    deck = [...order.filter((id) => !isLate(id)), ...late];
    candidates = fromDeck(deck);
  }
  const photo = suited(candidates, slot);
  if (photo) {
    return {
      photo,
      deck: deck.filter((id) => id !== photo.id),
      recent: [...collage.recent.filter((id) => id !== photo.id), photo.id].slice(
        -Math.max(collage.layout.slots.length, Math.ceil(usable.length / 2)),
      ),
    };
  }
  return { photo: again(usable, collage, slot), deck, recent: collage.recent };
}

/**
A photo shown a second time, for an album smaller than the wall: not the one
the slot has now, not one beside it, and the one on the wall least. When
none is free the slot keeps what it has; an album as big as the wall keeps
its photos where they are.
*/
function again(usable: readonly Photo[], collage: Collage, slot: Slot) {
  const current = collage.shown[slot.id];
  if (current && usable.length >= collage.layout.slots.length) return current;
  const beside = new Set(
    (collage.layout.neighbors[slot.id] ?? []).map((id) => collage.shown[id]?.id),
  );
  const times = (id: string) => wallIds(collage).filter((each) => each === id).length;
  const apart = usable
    .filter((photo) => photo.id !== current?.id && !beside.has(photo.id))
    .toSorted((one, other) => times(one.id) - times(other.id));
  return suited(apart, slot) ?? current ?? usable[0];
}

function put(collage: Collage, photos: readonly Photo[], slot: Slot, random: Random): Collage {
  const { photo, deck, recent } = choose(photos, collage, slot, random);
  return photo
    ? { ...collage, deck, recent, shown: { ...collage.shown, [slot.id]: photo } }
    : collage;
}

/**
Fills the wall from an album: every slot gets a photo when the album has
any that loads.
*/
export function deal(photos: readonly Photo[], random: Random = Math.random): Collage {
  const layout = layoutFor(photos.length);
  let collage: Collage = { layout, shown: {}, deck: [], recent: [], turn: 0, failed: [] };
  for (const slot of layout.slots) {
    collage = put(collage, photos, slot, random);
  }
  return collage;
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
Whether the wall changes at all: one to three photos each have a place and
stay in it.
*/
export function isTurning(collage: Collage) {
  return collage.layout.name === 'full';
}

/**
One change: the next turn's slot gets its next photo.
*/
export function advance(
  collage: Collage,
  photos: readonly Photo[],
  pace: Pace = everyPace,
  random: Random = randomFor(pace),
) {
  if (!isTurning(collage)) return collage;
  const turn = collage.turn + 1;
  return put({ ...collage, turn }, photos, slotForTurn(turn, bigEvery(pace)), random);
}

/**
A photo whose picture did not load: it is never chosen again, and each slot
that held it gets the next photo. If there is none the slot keeps its color.
*/
export function skip(
  collage: Collage,
  photos: readonly Photo[],
  id: string,
  random: Random = Math.random,
): Collage {
  if (collage.failed.includes(id)) return collage;
  let next: Collage = { ...collage, failed: [...collage.failed, id] };
  for (const slot of collage.layout.slots) {
    if (next.shown[slot.id]?.id !== id) continue;
    const { [slot.id]: _gone, ...rest } = next.shown;
    next = put({ ...next, shown: rest }, photos, slot, random);
  }
  return next;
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

/**
Where a photo's crop sits in its slot, as a CSS object position. Its focus
point when it has one; a tall photo in a slot that is not tall keeps its
upper middle, where faces usually are; otherwise the middle.
*/
export function cropFor(photo: Photo, slot: Slot): string | undefined {
  if (photo.focus) return `${String(photo.focus.x * 100)}% ${String(photo.focus.y * 100)}%`;
  if (photo.shape === 'tall' && slot.shape !== 'tall') return '50% 30%';
  return undefined;
}
