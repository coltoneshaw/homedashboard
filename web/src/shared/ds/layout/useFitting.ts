import { useLayoutEffect, useRef, useState } from 'react';
import { afterFonts } from './afterFonts';
import { watchSizes } from './watchSizes';
import { measureAfter } from './measureQueue';

interface Fit {
  signature: string;
  level: number;
  shown: number | null;
  /**
  The "+N more" line has been drawn and checked: it fits under what is shown.
  */
  isChecked?: boolean;
}

/**
The room a box gives, in the drawn (screen) pixels the rows are measured in.
clientHeight is rounded, and on a board drawn at a scale (a fitted wall)
it is in layout pixels, so a row ending at the box's edge reads as past it:
it is scaled by how much taller the box is drawn than laid out. Where the
drawn height is within a pixel of that, the drawn one is the room.
*/
function roomOf(box: HTMLElement, drawn: number): number {
  const laid = box.offsetHeight;
  const room = box.clientHeight * (laid > 0 ? drawn / laid : 1);
  return Math.abs(room - drawn) < 1 ? drawn : room;
}

/**
What a list of things does in a box that cannot grow: it shows as many as
fit and says how many it left out, so nothing is cut at the edge.

Put `ref` on a box that takes the room its tile has left (flex 1, min height
0, overflow hidden) and draw its things as its direct children, `shown` of
them. While `shown` is null every thing is drawn so they can be measured.
A box that has not been given a height shows all of them.

`levels` is how many ways there are to draw one thing, roomiest first: a
list that does not fit at level 0 is tried at level 1 before anything is left
out. `signature` changes when what is drawn does, so the fit is worked out again.

`hasMore` says whether the caller draws a "+N more" line (MoreLine): if so one
place is held back for it and at least one thing is kept. If not, nothing is
held back and none may fit, so nothing is ever cut.

`isBoxed` is FitList's way: the box is `fit.room` in a list that draws the
"+N more" line after the box, outside it, so the line is never clipped. Then a
height of 0 is no room rather than no height given, the line is checked
against the list's foot, the list (not the box, which gives the line its
room) is watched for a new size, and none may be kept: with room for no
thing the line shows alone.
*/
export function useFitting<Element extends HTMLElement>(
  levels: number,
  signature: string,
  hasMore = true,
  isBoxed = false,
) {
  const reference = useRef<Element>(null);
  // The fewest things kept beside a "+N more" line.
  const least = isBoxed ? 0 : 1;
  const [state, setFit] = useState<Fit>({ signature, level: 0, shown: null });
  // What is drawn changed: start again, measuring everything.
  const fit: Fit = state.signature === signature ? state : { signature, level: 0, shown: null };
  const size = useRef('');
  const firstEnd = useRef(0);
  useLayoutEffect(() => {
    const box = reference.current;
    if (!box) return undefined;
    const watched = (isBoxed ? box.parentElement : null) ?? box;
    // The tile it sits in too: a list as tall as the rows it shows does not
    // grow when its tile does (the rows of a fitted board settle after the
    // first fit), and a tile that grows has room for more.
    const tile = box.closest<HTMLElement>('[data-tile]');
    // Fitted again before the browser paints (watchSizes): a tile that grew is
    // never drawn, or measured, with the rows and line its old size had room for.
    const unwatch = watchSizes(tile && tile !== watched ? [watched, tile] : [watched], () => {
      const now = `${watched.clientWidth}x${watched.clientHeight} ${String(tile?.clientHeight ?? 0)}`;
      if (now === size.current) return;
      size.current = now;
      // A lack measured at the old size is not this size's: TileGrid must not
      // add it to rows the tile was just given. The pass writes it again.
      delete box.dataset['need'];
      delete box.dataset['first'];
      setFit({ signature, level: 0, shown: null });
    });
    const stop = afterFonts(() => {
      delete box.dataset['need'];
      delete box.dataset['first'];
      setFit({ signature, level: 0, shown: null });
    });
    return () => {
      unwatch();
      stop();
    };
  }, [isBoxed, signature]);
  useLayoutEffect(() => {
    const box = reference.current;
    if (!box || fit.shown !== null) return undefined;
    let isStopped = false;
    // After the lists' floors are read (useFloor), so they read all rows drawn.
    measureAfter(() => {
      if (isStopped || !box.isConnected) return undefined;
      const things = [...box.children].filter(
        (element): element is HTMLElement =>
          element instanceof HTMLElement && element.dataset['more'] === undefined,
      );
      const { top, height } = box.getBoundingClientRect();
      const room = roomOf(box, height);
      const fitting =
        room === 0 && !isBoxed
          ? things.length
          : things.filter((element) => element.getBoundingClientRect().bottom - top <= room + 1)
              .length;
      // How much taller a boxed list must be to show everything (data-need, in
      // px), read off this pass that draws it all: a tile on a fitted board takes
      // that many more rows where the board has room for them (TileGrid).
      const last = things.at(-1);
      const need =
        isBoxed && last && fitting < things.length && fit.level === levels - 1
          ? String(Math.ceil(last.getBoundingClientRect().bottom - top - room))
          : undefined;
      // Where the first thing ends, for data-first once the line is checked below.
      const first = things[0];
      const firstBottom =
        first && fit.level === levels - 1 ? first.getBoundingClientRect().bottom - top : 0;
      // Written once every list has read (measureAfter), so all read in one layout.
      return () => {
        if (isStopped) return;
        if (need !== undefined) box.dataset['need'] = need;
        else if (fitting === things.length) delete box.dataset['need'];
        firstEnd.current = firstBottom;
        if (fitting === things.length)
          setFit({ signature, level: fit.level, shown: things.length });
        else if (fit.level < levels - 1) setFit({ signature, level: fit.level + 1, shown: null });
        // The most that fit are shown, then the "+N more" line is drawn and checked below.
        else
          setFit({
            signature,
            level: fit.level,
            shown: hasMore ? Math.max(least, fitting) : fitting,
            isChecked: !hasMore,
          });
      };
    });
    return () => {
      isStopped = true;
    };
  }, [fit.level, fit.shown, fit.signature, hasMore, isBoxed, least, levels, signature]);
  // The line that says how many are left out takes room too: where it does not
  // fit under the rows shown, one row gives way to it, and not before.
  const { level, shown, isChecked } = fit;
  useLayoutEffect(() => {
    const box = reference.current;
    if (!box || shown === null || isChecked) return undefined;
    let isStopped = false;
    // Read with every other list's (measureAfter), then written.
    measureAfter(() => {
      if (isStopped || !box.isConnected) return undefined;
      const after = box.nextElementSibling;
      const line =
        isBoxed && after instanceof HTMLElement && after.dataset['more'] !== undefined
          ? after
          : box.querySelector<HTMLElement>(':scope > [data-more]');
      const { top, height } = box.getBoundingClientRect();
      const room = roomOf(box, height);
      // Outside the box, the line has to end inside the list.
      const foot =
        isBoxed && box.parentElement
          ? box.parentElement.getBoundingClientRect().bottom
          : top + room;
      // The last row drawn and the line both end inside the box: a row is whole or not drawn.
      const last = [...box.children].findLast(
        (element) => element instanceof HTMLElement && element.dataset['more'] === undefined,
      );
      const isUnsized = room === 0 && !isBoxed;
      const isLastWhole =
        !last || isUnsized || last.getBoundingClientRect().bottom - top <= room + 1;
      const isRoomy =
        isLastWhole && (!line || isUnsized || line.getBoundingClientRect().bottom <= foot + 1);
      const isSettled = isRoomy || shown <= least;
      // How much taller the list must be to show its first thing and the line
      // under it (data-first, in px), when it settles on none: a fitted board
      // then draws the tile at a taller size it offers, where one keeps the
      // pages (planBoard's floors). The line counts: a first row that fits only
      // without it is still not shown.
      const lack =
        isBoxed && isSettled && shown === 0 && line && firstEnd.current > 0
          ? // The gap and the line are what sits under the rows box; the list's foot is the room.
            Math.ceil(
              firstEnd.current +
                (line.getBoundingClientRect().bottom - box.getBoundingClientRect().bottom) -
                (foot - top),
            )
          : 0;
      return () => {
        if (lack > 0) box.dataset['first'] = String(lack);
        else if (isSettled) delete box.dataset['first'];
        setFit(
          isSettled
            ? { signature, level, shown, isChecked: true }
            : { signature, level, shown: shown - 1 },
        );
      };
    });
    return () => {
      isStopped = true;
    };
  }, [level, shown, isChecked, isBoxed, least, signature]);
  // Once settled, a row that changes height on its own (a font arriving, a name
  // wrapping) without the box changing measures everything again.
  useLayoutEffect(() => {
    const box = reference.current;
    if (!box || !isChecked) return undefined;
    const rows = [...box.children].filter((element) => element instanceof HTMLElement);
    const heights = () => rows.map((element) => element.offsetHeight).join(',');
    // Read after the commit with the other measurers (measureAfter).
    let settled: string | undefined;
    let isStopped = false;
    measureAfter(() => {
      if (!isStopped) settled = heights();
      return undefined;
    });
    const unwatch = watchSizes(rows, () => {
      if (settled === undefined || heights() === settled) return;
      setFit({ signature, level: 0, shown: null });
    });
    return () => {
      isStopped = true;
      unwatch();
    };
  }, [level, shown, isChecked, signature]);
  return { ref: reference, level, shown, isChecked: isChecked === true };
}
