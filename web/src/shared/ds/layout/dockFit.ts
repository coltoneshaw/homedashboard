/**
How far the dock has folded to fit its own width. Each step keeps the ones
before it, so the order a narrower dock gives things up in is always the same.
The first three are taken as soon as a page link would go under Pages; the
rest only when not even the page being shown fits.

1. Talk to me and Read to me lose their words, and "Tap your face" goes.
2. My page moves under Pages.
3. Pages loses its word.
4. The faces get smaller.
5. Only whoever is here stays in the row; everyone else is under Who.
6. Talk to me and Read to me move under Pages.
7. The page links lose their words.

The voice buttons rank above the faces: they stay in the row as icons until
the faces are already under Who and there is still no room.

The page links that still do not fit move under Pages at every step.
*/
export const DOCK_STEPS = {
  quietVoice: 1,
  myPageInPages: 2,
  quietPages: 3,
  smallerFaces: 4,
  facesInWho: 5,
  voiceInPages: 6,
  quietLinks: 7,
} as const;

/**
The last step: past it, whatever does not fit is under Pages.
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
