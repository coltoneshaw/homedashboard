import { act, render, waitFor } from '@testing-library/react';
import { useRef, useState } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { passBudget, planPass, useGrowing } from './useGrowing';
import type { Grown } from './useGrowing';

// jsdom lays nothing out: what the growing tile's content needs is set here.
const content = { need: 50 };

afterEach(() => {
  vi.restoreAllMocks();
});

function Grid({
  onGrown,
  heights = [100, 100],
}: {
  onGrown: (grown: Grown) => void;
  // The rows' height with nothing grown, then with the tile grown: as on a board, growing changes it.
  heights?: readonly [number, number];
}) {
  const grid = useRef<HTMLDivElement>(null);
  const [shown, setShown] = useState<Grown>({});
  useGrowing({
    grid,
    sizes: ['2x1', '2x1'],
    room: 'one room',
    height: Object.keys(shown).length > 0 ? heights[1] : heights[0],
    gap: 10,
    setGrown: (next) => {
      onGrown(next);
      // As FittedGrid does: an equal answer keeps the state it had.
      setShown((before) => (JSON.stringify(before) === JSON.stringify(next) ? before : next));
    },
  });
  return (
    <div ref={grid}>
      <div data-sized="">
        <div>plain</div>
      </div>
      <div data-sized="" data-grows="" data-testid="grows">
        <div data-testid="body">loading</div>
      </div>
    </div>
  );
}

describe('useGrowing', () => {
  it.each([
    ['content that fits keeps its size', 50, undefined],
    ['content two rows tall takes two', 200, '2'],
    ['content three rows tall takes three', 300, '3'],
  ])('%s', (_name, grown, rows) => {
    content.need = grown;
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(() => content.need);
    const { getByTestId } = render(<Grid onGrown={() => undefined} />);
    expect(getByTestId('grows').style.getPropertyValue('--grow-rows') || undefined).toBe(rows);
  });

  // Meals at 1440x900: the week's body was 444 in a tile of 444 whose border
  // left 440 inside. scrollHeight leaves the border out; the rows must hold it.
  it.each([
    ['content and border inside two rows take two', 206, '2'],
    ['content two rows tall takes a third for its border', 208, '3'],
  ])('%s', (_name, grown, rows) => {
    content.need = grown;
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(() => content.need);
    vi.spyOn(HTMLElement.prototype, 'offsetHeight', 'get').mockImplementation(() => 104);
    vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockImplementation(() => 100);
    const { getByTestId } = render(<Grid onGrown={() => undefined} />);
    expect(getByTestId('grows').style.getPropertyValue('--grow-rows')).toBe(rows);
  });

  it('measures again when what is in a growing tile changes after the first pass', async () => {
    content.need = 50;
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(() => content.need);
    const seen: Grown[] = [];
    const { getByTestId } = render(
      <Grid
        onGrown={(grown) => {
          seen.push(grown);
        }}
      />,
    );
    expect(seen.at(-1)).toEqual({});
    // The query answers: the month grid replaces "loading" and is three rows tall.
    content.need = 300;
    act(() => {
      getByTestId('body').textContent = 'the month';
    });
    await waitFor(() => {
      expect(seen.at(-1)).toEqual({ 1: 3 });
    });
    expect(getByTestId('grows').style.getPropertyValue('--grow-rows')).toBe('3');
  });

  // The month turns, the list empties: what is in it got shorter, so it gives
  // the rows back without the window changing.
  it('gives rows back when what is in a growing tile gets shorter', async () => {
    content.need = 300;
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(() => content.need);
    const seen: Grown[] = [];
    const { getByTestId } = render(
      <Grid
        onGrown={(grown) => {
          seen.push(grown);
        }}
      />,
    );
    expect(seen.at(-1)).toEqual({ 1: 3 });
    content.need = 50;
    act(() => {
      getByTestId('body').textContent = 'nothing left';
    });
    await waitFor(() => {
      expect(seen.at(-1)).toEqual({});
    });
    expect(getByTestId('grows').style.getPropertyValue('--grow-rows')).toBe('');
  });

  // Meals at 1280x800, 1200x900, 1138x900 and 1024x768 crashed with React's
  // maximum update depth: the week grew to two rows, the board then showed
  // fewer and taller rows, at that height the week fit in one, so it shrank,
  // the rows went back, and it grew again.
  it.each([
    ['short rows, then tall rows once it grows', 140, [100, 150]],
    ['a row that only just holds it once grown', 160, [120, 170]],
    ['grown, the rows get taller than all of it', 150, [90, 300]],
  ] as const)('settles when growing makes it fit in fewer rows: %s', (_name, grown, heights) => {
    content.need = grown;
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(() => content.need);
    const seen: Grown[] = [];
    const { getByTestId } = render(
      <Grid
        heights={heights}
        onGrown={(next) => {
          seen.push(next);
        }}
      />,
    );
    expect(seen.length).toBeLessThan(5);
    expect(seen.at(-1)).toEqual({ 1: 2 });
    expect(getByTestId('grows').style.getPropertyValue('--grow-rows')).toBe('2');
  });
});

// How the passes end: each goes one way, and a frame has a budget of them.
describe('planPass', () => {
  const room = 'board|1280 6 200';
  const grown = { 1: 3 };
  it.each([
    ['a new room measures afresh', { key: 'old', grown, hasShrunk: true }, false, {}],
    ['new rows only grow', { key: room, grown, hasShrunk: false }, false, grown],
    ['the first change of content may shrink', { key: room, grown, hasShrunk: false }, true, {}],
    ['a second change of content only grows', { key: room, grown, hasShrunk: true }, true, grown],
  ] as const)('%s', (_name, before, isFresh, least) => {
    expect(planPass(before, room, isFresh).least).toEqual(least);
  });

  // Calendar's month draws names with more rows and "+N more" with fewer, so
  // every pass changes what is in it. Shrinking once, then only growing, it
  // settles in the same room however often its content changes.
  it('settles when what is in a tile changes with every pass', () => {
    let kept = { key: '', grown: {}, hasShrunk: false };
    const needs = [3, 1, 3, 1, 3, 1, 3, 1];
    const given = needs.map((need, at) => {
      const plan = planPass(kept, room, at > 0);
      const tall = Math.max(need, plan.least[1] ?? 0);
      kept = plan.after(tall > 1 ? { 1: tall } : {});
      return kept.grown;
    });
    expect(given.slice(-4)).toEqual([{ 1: 3 }, { 1: 3 }, { 1: 3 }, { 1: 3 }]);
  });
});

describe('passBudget', () => {
  it('allows so many passes in a frame, then none until the next', () => {
    const budget = passBudget(4);
    const taken = Array.from({ length: 6 }, () => budget.take());
    expect(taken).toEqual([true, true, true, true, false, false]);
    budget.refill();
    expect(budget.take()).toBe(true);
  });
});
