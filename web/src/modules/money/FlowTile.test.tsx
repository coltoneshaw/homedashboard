import { act, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { MoneyFlow } from '@/lib/wire';
import { renderUi, stubApi } from '@/test/renderUi';
import { moneyBudget, session } from '@/test/wireFixtures';
import { FlowTile } from './FlowTile';
import { moneyMetrics } from './metrics';

const months = [
  { month: '2026-10-01', inOutPercent: 96 },
  { month: '2026-11-01', inOutPercent: 112 },
  { month: '2026-12-01', inOutPercent: 82 },
];
const share: MoneyFlow = { inOutPercent: 82, months };
const parent = () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });

describe('Money in and out', () => {
  it.each<{ name: string; flow: MoneyFlow; shows: readonly string[]; hides?: RegExp }>([
    {
      name: 'a share and the months, no amount, for a reader sent shares',
      flow: share,
      shows: ['82%', 'of what came in went out'],
      hides: /[$£€]\s?\d/,
    },
    {
      name: 'the amounts too for a parent',
      flow: { ...share, inCents: 500_000, outCents: 410_000 },
      shows: ['82%', '$4,100 out of $5,000 in'],
    },
    {
      name: 'more out than came in as it is sent',
      flow: { inOutPercent: 130, months },
      shows: ['130%', 'out against 100 in'],
      hides: /[$£€]\s?\d/,
    },
    {
      name: 'nothing in yet as words, never a share, for a parent',
      flow: { inOutPercent: 999, inCents: 0, outCents: 264_500, months },
      shows: ['Nothing in yet this month.', '$2,645 out so far'],
      hides: /999%/,
    },
    {
      name: 'nothing in yet as words, never a share, for a reader sent shares',
      flow: { inOutPercent: 999, months },
      shows: ['Nothing in yet this month.'],
      hides: /999%|[$£€]\s?\d/,
    },
  ])('draws $name', async ({ flow, shows, hides }) => {
    stubApi({ 'GET /session': parent, 'GET /money/budget': () => moneyBudget({ flow }) });
    renderUi(<FlowTile settings={undefined} size="1x1" />);
    for (const words of shows) expect(await screen.findByText(words)).toBeInTheDocument();
    if (hides) expect(document.body.textContent).not.toMatch(hides);
  });

  it.each([
    {
      name: 'a parent',
      flow: { inOutPercent: 999, inCents: 0, outCents: 264_500, months },
      shows: ['Nothing in yet this month.', '$2,645 out so far'],
    },
    {
      name: 'a reader sent shares',
      flow: { inOutPercent: 999, months },
      shows: ['Nothing in yet this month.'],
    },
  ])('says nothing came in, for $name, never 999%', async ({ flow, shows }) => {
    stubApi({ 'GET /session': parent, 'GET /money/budget': () => moneyBudget({ flow }) });
    renderUi(<FlowTile settings={undefined} size="2x1" />);
    for (const words of shows) expect(await screen.findByText(words)).toBeInTheDocument();
    expect(screen.queryByText(/999/)).toBeNull();
  });

  it.each<{
    name: string;
    flow: MoneyFlow;
    shows: readonly string[];
    said: RegExp;
    hides?: RegExp;
    heights?: readonly string[];
  }>([
    {
      name: 'a parent sees what is left over under each month',
      flow: {
        inOutPercent: 82,
        inCents: 500_000,
        outCents: 410_000,
        months: [
          { month: '2026-11-01', inOutPercent: 112, inCents: 400_000, outCents: 448_000 },
          { month: '2026-12-01', inOutPercent: 82, inCents: 500_000, outCents: 410_000 },
        ],
      },
      shows: ['+$900', '-$480'],
      said: /Nov: \$4,480 out of \$4,000 in\. Dec: \$4,100 out of \$5,000 in/,
    },
    {
      name: 'a reader sent shares sees the shares and no money',
      flow: share,
      shows: [],
      said: /Oct: 96 percent of what came in went out\. Nov: 112 percent/,
      hides: /[$£€]\s?\d/,
    },
    {
      name: 'five-figure amounts carry a short form to switch to on a narrow row',
      flow: {
        inOutPercent: 40,
        inCents: 2_000_000,
        outCents: 708_700,
        months: [
          { month: '2026-11-01', inOutPercent: 40, inCents: 2_000_000, outCents: 708_700 },
          { month: '2026-12-01', inOutPercent: 150, inCents: 1_000_000, outCents: 1_102_200 },
        ],
      },
      shows: ['+$12,913', '+$12.9k', '-$1,022', '-$1k'],
      said: /Nov: \$7,087 out of \$20,000 in/,
    },
    {
      name: 'a reader sent shares: a month with nothing in is out of the scale and says None in',
      flow: {
        inOutPercent: 40,
        months: [
          { month: '2026-11-01', inOutPercent: 999 },
          { month: '2026-12-01', inOutPercent: 40 },
        ],
      },
      shows: ['None in'],
      said: /Nov: nothing came in\. Dec: 40 percent of what came in went out/,
      hides: /999%|[$£€]\s?\d/,
      heights: ['2%', '2%', '100%', '40%'],
    },
    {
      name: 'a month with nothing in says so in words',
      flow: {
        inOutPercent: 40,
        inCents: 100_000,
        outCents: 40_000,
        months: [
          { month: '2026-11-01', inOutPercent: 999, inCents: 0, outCents: 20_000 },
          { month: '2026-12-01', inOutPercent: 40, inCents: 100_000, outCents: 40_000 },
        ],
      },
      shows: ['None in'],
      said: /Nov: nothing came in/,
      hides: /999%/,
    },
  ])('draws each month on the wide tile: $name', async ({ flow, shows, said, hides, heights }) => {
    stubApi({ 'GET /session': parent, 'GET /money/budget': () => moneyBudget({ flow }) });
    renderUi(<FlowTile settings={undefined} size="2x1" />);
    expect(await screen.findByText('of what came in went out')).toBeInTheDocument();
    expect(screen.getByRole('img', { name: said })).toBeVisible();
    for (const words of shows) expect(screen.getByText(words)).toBeInTheDocument();
    if (hides) expect(document.body.textContent).not.toMatch(hides);
    if (!heights) return;
    const boxes = [...document.querySelectorAll<HTMLElement>('[style*="--box-height"]')];
    expect(boxes.map((box) => box.style.getPropertyValue('--box-height'))).toEqual(heights);
  });

  it('draws nothing at all when the server sent no flow', async () => {
    stubApi({ 'GET /session': parent, 'GET /money/budget': () => moneyBudget() });
    renderUi(<FlowTile settings={undefined} size="1x1" />);
    expect(await screen.findByText('Money in and out')).toBeInTheDocument();
    expect(screen.queryByText(/came in went out/)).not.toBeInTheDocument();
    expect(screen.queryByText(/Nothing here yet/)).not.toBeInTheDocument();
    expect(screen.queryByText(/More for parents/)).not.toBeInTheDocument();
  });
});

const box = (scrollHeight: number) => {
  vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    // The months count toward the height only while they are in the layout.
    const marks = this.querySelector<HTMLElement>('[aria-label*="spent less than came in"]');
    const shown = marks && marks.parentElement?.style.display !== 'none';
    return shown ? scrollHeight : scrollHeight - 100;
  });
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(150);
};

describe('the months on a short box', () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });
  it.each([
    {
      name: 'takes the months out when they do not fit, and keeps them out',
      tall: 200,
      gone: true,
    },
    { name: 'keeps the months when they fit', tall: 140, gone: false },
  ])('$name', async ({ tall, gone }) => {
    box(tall);
    stubApi({ 'GET /session': parent, 'GET /money/budget': () => moneyBudget({ flow: share }) });
    renderUi(<FlowTile settings={undefined} size="1x1" />);
    await screen.findByText('82%');
    const marks = document.querySelector<HTMLElement>('[aria-label*="spent less than came in"]');
    expect(marks).not.toBeNull();
    expect(marks?.parentElement?.style.display === 'none').toBe(gone);
  });
});

// A band can arrive after the tile first drew: its cell shrinks, the size
// watcher reports it, and the months must leave (and come back) with it.
describe('the months when the cell changes after the first draw', () => {
  afterEach(() => {
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });
  it('leave when the cell gets shorter and come back when it grows', async () => {
    const watchers: ((entries: unknown[]) => void)[] = [];
    vi.stubGlobal(
      'ResizeObserver',
      class {
        unobserve = vi.fn();
        observe = vi.fn();
        disconnect = vi.fn();
        constructor(callback: (entries: unknown[]) => void) {
          watchers.push(callback);
        }
      },
    );
    const room = { height: 300 };
    const marksOf = () =>
      document.querySelector<HTMLElement>('[aria-label^="Money out against money in"]');
    const isOut = () => marksOf()?.closest('[style*="display: none"]') !== null;
    vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockImplementation(() => room.height);
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(function (
      this: HTMLElement,
    ) {
      const marks = this.querySelector('[aria-label^="Money out against money in"]');
      const shown = marks && !marks.closest('[style*="display: none"]');
      return shown ? 200 : 100;
    });
    const resize = async (height: number) => {
      room.height = height;
      act(() => {
        for (const watch of watchers)
          watch([
            {
              contentRect: { width: 600, height },
              borderBoxSize: [{ inlineSize: 600, blockSize: height }],
            },
          ]);
      });
      await act(async () => {
        await new Promise((done) => {
          requestAnimationFrame(() => {
            done(null);
          });
        });
      });
    };
    stubApi({ 'GET /session': parent, 'GET /money/budget': () => moneyBudget({ flow: share }) });
    renderUi(<FlowTile settings={undefined} size="2x1" />);
    await screen.findByText('of what came in went out');
    expect(marksOf()).not.toBeNull();
    expect(isOut()).toBe(false);
    await resize(150);
    await waitFor(() => {
      expect(isOut()).toBe(true);
    });
    await resize(300);
    await waitFor(() => {
      expect(isOut()).toBe(false);
    });
  });
});

describe('the flow as a metric', () => {
  it('is published from the server share, and only when it was sent', async () => {
    stubApi({ 'GET /money/budget': () => moneyBudget({ flow: share }) });
    const withFlow = await moneyMetrics.read();
    expect(withFlow.find((metric) => metric.id === 'money.flow')).toMatchObject({
      name: 'Money out against money in',
      reading: { percent: 82, value: 82, unit: { kind: 'percent' } },
    });
    stubApi({ 'GET /money/budget': () => moneyBudget() });
    const without = await moneyMetrics.read();
    expect(without.some((metric) => metric.id === 'money.flow')).toBe(false);
  });
});
