import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type * as Board from '@/shared/board';
import { renderUi } from '@/test/renderUi';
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
});
