import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { choresStubs } from '@/test/choresHousehold';
import { renderUi, stubApi } from '@/test/renderUi';
import {
  chorePerson,
  choreWeek,
  choresBoard,
  person,
  personList,
  without,
} from '@/test/wireFixtures';
import { FourWeeksTile } from './FourWeeksTile';

const family = () =>
  personList({
    people: [
      person({ id: 2, name: 'Alex' }),
      person({ id: 4, name: 'Fi', color: '#9be7b8', role: 'kid', sortOrder: 3 }),
    ],
  });

/**
A week the server sends without a place, as a kid reading a hidden race gets it.
*/
const unplaced = without(choreWeek({ weekStart: '2026-12-07', stars: 4 }), 'place');

describe('FourWeeksTile', () => {
  // One row a person; a week with a place says it, one without (a kid's reader) says the stars only.
  it('draws a row a person, with a place only when one is sent', async () => {
    stubApi({
      ...choresStubs(),
      'GET /people': family,
      'GET /chores': () =>
        choresBoard({
          people: [
            chorePerson({
              personId: 2,
              weeks: [choreWeek({ weekStart: '2026-12-07', stars: 6, place: 1 })],
            }),
            chorePerson({
              personId: 4,
              weeks: [unplaced],
            }),
          ],
        }),
    });
    renderUi(<FourWeeksTile />);
    expect(await screen.findByText('Last four weeks')).toBeVisible();
    expect(await screen.findByText('Alex')).toBeVisible();
    expect(screen.getByText('Fi')).toBeVisible();
    expect(screen.getByText('6 ★ 1st')).toBeVisible();
    expect(screen.getByText('4 ★')).toBeVisible();
  });

  it('says so when no week has ended yet', async () => {
    stubApi({
      ...choresStubs(),
      'GET /people': family,
      'GET /chores': () => choresBoard({ people: [chorePerson({ personId: 2, weeks: [] })] }),
    });
    renderUi(<FourWeeksTile />);
    expect(await screen.findByText('No weeks yet')).toBeVisible();
  });
});
