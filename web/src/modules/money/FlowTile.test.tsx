import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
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
  it.each<{ name: string; flow: MoneyFlow; shows: readonly string[]; hides: RegExp }>([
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
      hides: /^$/,
    },
    {
      name: 'more out than came in as it is sent',
      flow: { inOutPercent: 130, months },
      shows: ['130%', 'out against 100 in'],
      hides: /[$£€]\s?\d/,
    },
  ])('draws $name', async ({ flow, shows, hides }) => {
    stubApi({ 'GET /session': parent, 'GET /money/budget': () => moneyBudget({ flow }) });
    renderUi(<FlowTile />);
    for (const words of shows) expect(await screen.findByText(words)).toBeInTheDocument();
    expect(document.body.textContent).not.toMatch(hides);
  });

  it('draws nothing at all when the server sent no flow', async () => {
    stubApi({ 'GET /session': parent, 'GET /money/budget': () => moneyBudget() });
    renderUi(<FlowTile />);
    expect(await screen.findByText('Money in and out')).toBeInTheDocument();
    expect(screen.queryByText(/came in went out/)).not.toBeInTheDocument();
    expect(screen.queryByText(/Nothing here yet/)).not.toBeInTheDocument();
    expect(screen.queryByText(/More for parents/)).not.toBeInTheDocument();
  });
});

describe('the flow as a metric', () => {
  it('is published from the server share, and only when it was sent', async () => {
    stubApi({ 'GET /money/budget': () => moneyBudget({ flow: share }) });
    const withFlow = await moneyMetrics.read();
    expect(withFlow.find((metric) => metric.id === 'money.flow')).toMatchObject({
      name: 'Money out against money in',
      reading: { percent: 82, big: '82%' },
    });
    stubApi({ 'GET /money/budget': () => moneyBudget() });
    const without = await moneyMetrics.read();
    expect(without.some((metric) => metric.id === 'money.flow')).toBe(false);
  });
});
