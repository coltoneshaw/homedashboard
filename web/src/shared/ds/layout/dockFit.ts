/**
How far the dock has folded to fit its own width. Each step keeps the ones
before it, so the order a narrower dock gives things up in is always the same.
The first is taken as soon as a page link would go under More; the rest
only when not even the page being shown fits.

1. "Tap your face" goes.
2. The faces get smaller, and the pill of whoever is signed in keeps only
   their face (its name is still read out).
3. The other faces go under Who; the pill stays.
4. Talk to me and Read to me, when the screen has them, move under More.
5. The page links lose their words, and so does More, which is drawn as a tab: its dots with the word under them. Words come back to the page being shown first, then to the links from the start, for as long as the room left allows (`wordsFor`): a dock never leaves room empty that a word would use.

Talk to me and Read to me are icons at every width, and are drawn only when
the screen gives the dock something for them to do. More is the last tab in
the list, after the modules and the boards a parent made. It is there only
while something is under it, and the room it takes is kept before any link
is shown.

The voice buttons rank above the faces: they stay in the row as icons until
the faces are already under Who and there is still no room.

The page links that still do not fit move under More at every step.
*/
export const DOCK_STEPS = {
  quietHint: 1,
  smallerFaces: 2,
  facesInWho: 3,
  voiceInMore: 4,
  quietLinks: 5,
} as const;

/**
The last step: past it, whatever does not fit is under More.
*/
export const DOCK_LAST_STEP = DOCK_STEPS.quietLinks;

/**
Which page links fit in the room left beside the dock's controls, by index,
in order. The page being shown keeps its place when it fits at all: the
links before it give way first.
*/
export function fitLinks(
  widths: readonly number[],
  room: number,
  gap: number,
  active: number,
): number[] {
  const widthAt = (index: number) => widths[index] ?? 0;
  const used = (indices: readonly number[]) =>
    indices.reduce((total, index) => total + widthAt(index), 0) +
    gap * Math.max(indices.length - 1, 0);
  const shown: number[] = [];
  for (const index of widths.keys()) {
    if (used([...shown, index]) > room) break;
    shown.push(index);
  }
  if (active < 0 || active >= widths.length || shown.includes(active)) return shown;
  const withActive = [...shown, active];
  while (withActive.length > 1 && used(withActive) > room) withActive.splice(-2, 1);
  return used(withActive) > room ? [] : withActive;
}

/**
Whether any two faces in a row touch or overlap, each given as the left and
right of its whole box (a count's badge hangs past the face, so it is part of
the box). `clear` is the room that must be left between neighbors.
*/
export function areFacesTouching(
  boxes: readonly { left: number; right: number }[],
  clear: number,
): boolean {
  const sorted = boxes.toSorted((a, b) => a.left - b.left);
  return sorted.some((box, index) => {
    const next = sorted[index + 1];
    return next !== undefined && box.right + clear > next.left;
  });
}

/**
Which of the links in the row get their words back at the last step, by index.
`quiet` and `full` are each link's width without and with its words; `shown`
is the row fitLinks chose from the quiet widths. The page being shown goes
first, then the rest in order, and it stops at the first that does not fit,
so the row never has a gap a word could have filled.
*/
export function wordsFor(
  full: readonly number[],
  quiet: readonly number[],
  shown: readonly number[],
  room: number,
  gap: number,
  active: number,
): number[] {
  const widthAt = (list: readonly number[], index: number) => list[index] ?? 0;
  const base =
    shown.reduce((total, index) => total + widthAt(quiet, index), 0) +
    gap * Math.max(shown.length - 1, 0);
  let spare = room - base;
  const order = shown.includes(active)
    ? [active, ...shown.filter((index) => index !== active)]
    : [...shown];
  const words: number[] = [];
  for (const index of order) {
    const extra = widthAt(full, index) - widthAt(quiet, index);
    if (extra > spare) break;
    spare -= extra;
    words.push(index);
  }
  return words;
}
