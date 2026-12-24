import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { moneyComing, moneyReview, session } from '@/test/wireFixtures';
import { ComingTile, WaitingTile } from './LedgerTiles';

const parent = () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });

describe('Waiting for a parent', () => {
  it.each([
    ['counts and a way in', moneyReview(), ['8', '6 to approve', '2 with no category']],
    [
      'nothing waiting',
      moneyReview({ unapproved: 0, uncategorized: 0, link: '' }),
      ['Nothing waiting'],
    ],
  ])('shows %s', async (_name, review, words) => {
    stubApi({ 'GET /session': parent, 'GET /money/review': () => review });
    renderUi(<WaitingTile />);
    for (const word of words) expect(await screen.findByText(word)).toBeInTheDocument();
  });

  it('links to the budget app', async () => {
    stubApi({ 'GET /session': parent, 'GET /money/review': () => moneyReview() });
    renderUi(<WaitingTile />);
    expect(await screen.findByRole('link', { name: 'Open the budget' })).toHaveAttribute(
      'href',
      'https://budget.example/open',
    );
  });
});

describe('Coming up', () => {
  it('lists what is scheduled and marks money coming in', async () => {
    stubApi({ 'GET /session': parent, 'GET /money/coming': () => moneyComing() });
    renderUi(<ComingTile />);
    expect(await screen.findByText('Water company')).toBeInTheDocument();
    expect(screen.getByText('Pay day')).toBeInTheDocument();
    expect(screen.getAllByText('In')).toHaveLength(1);
  });

  it('says so when nothing is coming', async () => {
    stubApi({ 'GET /session': parent, 'GET /money/coming': () => moneyComing({ items: [] }) });
    renderUi(<ComingTile />);
    expect(await screen.findByText('Nothing coming')).toBeInTheDocument();
  });
});
