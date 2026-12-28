import { QueryClient } from '@tanstack/react-query';
import { screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { choresStubs } from '@/test/choresHousehold';
import { qk } from '@/lib/queryKeys';
import { renderUi, stubApi } from '@/test/renderUi';
import {
  chorePerson,
  choreWeek,
  choresBoard,
  person,
  personList,
  without,
} from '@/test/wireFixtures';
import type { TileSize } from '@/shared/ds';
import { PersonJobsPreview, PersonJobsTile } from './PersonJobsTile';

/**
A week the server sends without a place.
*/
const unplacedWeek = without(choreWeek({ weekStart: '2026-11-30', stars: 4 }), 'place');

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
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  // The gallery draws one card for each person from the family the screen
  // holds, with nothing served: a gallery picture never asks the server.
  it.each([
    { personId: 2, held: true, name: 'Alex' },
    { personId: 3, held: true, name: 'Jo' },
    { personId: 4, held: true, name: 'Fi' },
    { personId: 3, held: false, name: 'Fi' },
  ])('previews person $personId as $name, family held: $held', ({ personId, held, name }) => {
    stubApi({});
    const client = new QueryClient();
    if (held) client.setQueryData(qk.people.list(), family);
    renderUi(<PersonJobsPreview settings={{ personId }} />, { client });
    expect(screen.getByRole('heading', { name })).toBeVisible();
  });

  it.each<{ size: TileSize; shows: string[]; ticks: number }>([
    { size: '1x1', shows: ['3 of 4', 'Still to do'], ticks: 0 },
    { size: '2x1', shows: ['Feed the cat', 'Take out the bins'], ticks: 3 },
    {
      size: '2x2',
      shows: ['Feed the cat', 'Take out the bins'],
      ticks: 3,
    },
  ])('draws Alex at $size', async ({ size, shows, ticks }) => {
    stubApi({ ...choresStubs(), 'GET /people': family });
    renderUi(<PersonJobsTile settings={{ personId: 2 }} size={size} />);
    expect(await screen.findByRole('heading', { name: 'Alex' })).toBeVisible();
    for (const text of shows) expect(screen.getAllByText(text).length).toBeGreaterThan(0);
    expect(screen.queryAllByRole('checkbox')).toHaveLength(ticks);
  });

  // A phone scrolls, so the tile lists every job, with no "+N more".
  it('lists every job on a phone', async () => {
    vi.stubGlobal('matchMedia', (query: string) => ({
      matches: query.includes('max-width'),
      media: query,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      addListener: vi.fn(),
      removeListener: vi.fn(),
    }));
    stubApi({ ...choresStubs(), 'GET /people': family });
    renderUi(<PersonJobsTile settings={{ personId: 2 }} size="2x1" />);
    expect(await screen.findByRole('heading', { name: 'Alex' })).toBeVisible();
    expect(screen.queryAllByRole('checkbox')).toHaveLength(3);
    expect(screen.queryByText(/^\+\d+ more$/)).not.toBeInTheDocument();
  });
});
