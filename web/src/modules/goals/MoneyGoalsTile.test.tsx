import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderModule } from '@/test/renderModule';
import { refuse } from '@/test/stubApi';
import { board, goal, goalList, goalTrack, goalUnit } from '@/test/wireFixtures';
import { goalsModule } from './module';

const money = goal({
  id: 5,
  title: 'Save for the roof',
  unit: goalUnit({ kind: 'money', label: '$', decimals: 0 }),
  tracks: [goalTrack({ trackId: 51, standingInWords: 'Most of the way there' })],
});
const books = goal({ id: 6, title: 'Read twelve books' });

function render(answer: () => unknown) {
  renderModule(goalsModule, {
    at: '/goals',
    api: {
      ...goalsStubs(),
      'GET /boards/{key}': () =>
        board({
          key: 'goals',
          isArranged: true,
          items: [{ id: 'goals.money', widget: 'goals.money', size: '2x2' }],
        }),
      'GET /goals': answer as never,
    },
  });
}

describe('Money goals tile', () => {
  it('shows the goals measured in money, as shares', async () => {
    render(() => goalList({ goals: [money, books] }));
    expect(await screen.findByText('Save for the roof')).toBeVisible();
    expect(screen.getByText('Most of the way there')).toBeVisible();
  });

  it('says so when there are none, whatever a pillar is called', async () => {
    render(() => goalList({ goals: [books] }));
    expect(await screen.findByText('No money goals yet')).toBeVisible();
  });

  it('says so when the goals cannot be read', async () => {
    render(() => refuse(500, 'Down'));
    expect(await screen.findAllByText('Down')).not.toHaveLength(0);
  });
});
