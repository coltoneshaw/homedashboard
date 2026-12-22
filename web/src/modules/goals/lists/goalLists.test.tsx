import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderUi, stubApi } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import {
  goal,
  goalAsk,
  goalEntry,
  goalEntryList,
  goalList,
  goalTrack,
  goalUnit,
} from '@/test/wireFixtures';
import { ActivityTile } from './ActivityTile';
import { AllGoalsTile } from './AllGoalsTile';
import { DueTile } from './DueTile';

const none = {} as Record<string, never>;

const quiet = goalTrack();
delete quiet.ask;

const money = goal({
  unit: goalUnit({ kind: 'money', label: '$' }),
  tracks: [
    goalTrack({
      standing: '$412 of $500',
      standingInWords: 'Nearly there',
      ask: goalAsk({ short: 'Add $88 by Sunday', textInWords: 'Keep saving' }),
    }),
  ],
});

describe('the goal list tiles', () => {
  it.each([
    ['Our goals', '2x1', AllGoalsTile, 'Read twelve books'],
    ['Our goals', '2x2', AllGoalsTile, 'Walk three times a week'],
    ['Still to do', '1x1', DueTile, 'still to do'],
    ['Still to do', '2x1', DueTile, 'Read twelve books'],
    ['Still to do', '2x2', DueTile, 'By Dec 31'],
    ['Lately', '1x1', ActivityTile, 'logged this week'],
    ['Lately', '2x1', ActivityTile, 'Read twelve books'],
    ['Lately', '2x2', ActivityTile, 'Yesterday'],
  ] as const)('%s draws at %s', async (label, size, Tile, text) => {
    stubApi({
      ...goalsStubs(),
      'GET /goal-entries': () =>
        goalEntryList({
          entries: [
            goalEntry({
              id: 1,
              goalId: 1,
              goalTitle: 'Read twelve books',
              enteredAt: '2026-12-13T19:30:00Z',
              on: '2026-12-13',
            }),
          ],
        }),
    });
    renderUi(<Tile settings={none} size={size} />);
    expect(await screen.findByText(label)).toBeVisible();
    const found = await screen.findAllByText(text, { exact: false });
    expect(found.length).toBeGreaterThan(0);
  });

  it('says so when there is nothing to do', async () => {
    stubApi({
      ...goalsStubs(),
      'GET /goals': () => goalList({ goals: [goal({ tracks: [quiet] })] }),
    });
    renderUi(<DueTile settings={none} size="2x1" />);
    expect(await screen.findByText('Nothing left to do')).toBeVisible();
  });

  it('shows nothing logged when there are no entries', async () => {
    stubApi({ ...goalsStubs(), 'GET /goal-entries': () => goalEntryList({ entries: [] }) });
    renderUi(<ActivityTile settings={none} size="2x1" />);
    expect(await screen.findByText('Nothing logged yet')).toBeVisible();
  });

  it('never shows an amount of money', async () => {
    stubApi({
      ...goalsStubs(),
      'GET /goals': () => goalList({ goals: [money] }),
    });
    renderUi(<DueTile settings={none} size="2x1" />);
    expect(await screen.findByText('Keep saving')).toBeVisible();
    expect(screen.queryByText(/\$88/)).not.toBeInTheDocument();
  });

  it('says so when the goals cannot be read', async () => {
    stubApi({ ...goalsStubs(), 'GET /goals': () => refuse(500, 'Down') });
    renderUi(<AllGoalsTile settings={none} size="2x1" />);
    expect(await screen.findByText('This did not load')).toBeVisible();
  });
});
