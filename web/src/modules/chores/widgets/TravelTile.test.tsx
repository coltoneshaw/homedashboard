import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { stubApi } from '@/test/stubApi';
import { choreTrip, choreTrips, personList } from '@/test/wireFixtures';
import { TravelTile } from './TravelTile';

describe('TravelTile', () => {
  it('shows the next trip and the way to all of them', async () => {
    stubApi({
      'GET /people': () => personList(),
      'GET /chores/trips': () =>
        choreTrips({
          trips: [
            choreTrip({
              personId: 1,
              title: 'Denver',
              firstDay: '2026-12-28',
              lastDay: '2026-12-31',
            }),
          ],
        }),
    });
    renderUi(<TravelTile />);
    expect(await screen.findByText('Alex, Denver')).toBeVisible();
    expect(screen.getByText('December 28 to 31')).toBeVisible();
    expect(screen.getByRole('link', { name: 'All trips' })).toHaveAttribute(
      'href',
      '/chores/travel',
    );
  });

  it('says so when no trip is coming', async () => {
    stubApi({ 'GET /chores/trips': () => choreTrips({ trips: [] }) });
    renderUi(<TravelTile />);
    expect(await screen.findByText('No trips coming up')).toBeVisible();
  });
});
