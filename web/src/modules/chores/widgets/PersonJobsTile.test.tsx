import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { choresStubs } from '@/test/choresHousehold';
import { renderUi, stubApi } from '@/test/renderUi';
import { person, personList } from '@/test/wireFixtures';
import type { TileSize } from '@/shared/ds';
import { PersonJobsTile } from './PersonJobsTile';

/**
The people the household's chores belong to: Alex 2, Jo 3 and Fi 4.
*/
const family = () =>
  personList({
    people: [
      person({ id: 2, name: 'Alex' }),
      person({ id: 3, name: 'Jo', color: '#ffb3d4', sortOrder: 2 }),
      person({ id: 4, name: 'Fi', color: '#9be7b8', role: 'kid', sortOrder: 3 }),
    ],
  });

describe('PersonJobsTile', () => {
  it.each<{ size: TileSize; shows: string[]; ticks: number }>([
    { size: '1x1', shows: ['3 of 4', 'Still to do'], ticks: 0 },
    { size: '2x1', shows: ['Feed the cat', 'Take out the bins'], ticks: 3 },
    {
      size: '2x2',
      shows: ['Last four weeks', 'Stars this week', 'Take out the bins'],
      ticks: 3,
    },
  ])('draws Alex at $size', async ({ size, shows, ticks }) => {
    stubApi({ ...choresStubs(), 'GET /people': family });
    renderUi(<PersonJobsTile settings={{ personId: 2 }} size={size} />);
    expect(await screen.findByRole('heading', { name: 'Alex' })).toBeVisible();
    for (const text of shows) expect(screen.getAllByText(text).length).toBeGreaterThan(0);
    expect(screen.queryAllByRole('checkbox')).toHaveLength(ticks);
  });
});
