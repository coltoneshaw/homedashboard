import { screen } from '@testing-library/react';
import { QueryClient } from '@tanstack/react-query';
import { describe, expect, it, vi } from 'vitest';
import type * as Board from '@/shared/board';
import { renderUi, stubApi } from '@/test/renderUi';
import {
  goal,
  goalList,
  goalRunning,
  goalTrack,
  goalUnit,
  personList,
  session,
} from '@/test/wireFixtures';
import { goalKeys } from '../api/goalKeys';
import { StreaksPreview } from '../StreaksTile';
import {
  AboutPreview,
  HistoryPreview,
  PacePreview,
  PeoplePreview,
  RecordPreview,
  StepsPreview,
} from './Previews';

// The size the gallery card draws the tile at, set by each test.
const drawnAt = vi.hoisted(() => ({ size: '1x1' }));

vi.mock('@/shared/board', async (importOriginal) => ({
  ...(await importOriginal<typeof Board>()),
  useFrame: () => ({ placement: { id: 'x', widget: 'x', size: drawnAt.size } }),
}));

const previews = [
  ['About', AboutPreview],
  ['Pace', PacePreview],
  ['Record', RecordPreview],
  ['History', HistoryPreview],
  ['Steps', StepsPreview],
  ['People', PeoplePreview],
  ['Streaks', StreaksPreview],
] as const;

describe('gallery previews of goal tiles', () => {
  it.each(previews)('%s says nothing about a particular goal', (_name, Preview) => {
    renderUi(<Preview settings={{ seriesId: 0 }} />);
    const words = document.body.textContent;
    for (const claim of ['Read 20 books', '3 runs a week', 'Run three times a week', 'habit']) {
      expect(words).not.toContain(claim);
    }
  });

  it.each([
    { size: '1x1', shows: 'What it asks, in words' },
    { size: '2x1', shows: 'What it asks, in words' },
  ])('draws the About tile at the card’s size, $size', ({ size, shows }) => {
    drawnAt.size = size;
    renderUi(<AboutPreview settings={{ seriesId: 0 }} />);
    expect(screen.getByText(shows)).toBeVisible();
    // Only the wide tile has the room for the facts beside it.
    if (size === '2x1') expect(screen.getByText('Started')).toBeVisible();
    else expect(screen.queryByText('Started')).not.toBeInTheDocument();
  });

  // A goal the page already listed; the gallery reads it from the cache only.
  const listed = goal({
    seriesId: 7,
    title: 'Practice piano',
    unit: goalUnit({ label: 'minutes' }),
    tracks: [
      goalTrack({ standing: '30 of 600 minutes', running: goalRunning({ doneMilli: 45_000 }) }),
    ],
  });

  function drawnFromCache(Preview: (typeof previews)[number][1], seriesId: number) {
    stubApi({ 'GET /session': () => session(), 'GET /people': () => personList() });
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    client.setQueryData(goalKeys.list({ state: 'active' }), goalList({ goals: [listed] }));
    drawnAt.size = '2x1';
    renderUi(<Preview settings={{ seriesId }} />, { client });
  }

  // What only the listed goal's own figures say, never the made-up goal's.
  const cards = [
    { card: 'Record', Preview: RecordPreview, says: 'No month missed' },
    { card: 'Pace', Preview: PacePreview, says: '4 of 11 due' },
    { card: 'People', Preview: PeoplePreview, says: '45 of 1' },
    { card: 'Over the year', Preview: HistoryPreview, says: 'minutes so far' },
    { card: 'Steps', Preview: StepsPreview, says: '30 of 600 minutes' },
    { card: 'About this goal', Preview: AboutPreview, says: 'Jan 1, 2026' },
  ];

  it.each(cards)('$card draws the listed goal it is set to', async ({ Preview, says }) => {
    drawnFromCache(Preview, 7);
    expect(await screen.findByText(says)).toBeInTheDocument();
  });

  it.each(cards)(
    '$card draws the made-up goal when its goal is not listed',
    ({ card, Preview, says }) => {
      drawnFromCache(Preview, 99);
      expect(screen.getByText(card)).toBeInTheDocument();
      expect(screen.queryByText(says)).not.toBeInTheDocument();
    },
  );
});
