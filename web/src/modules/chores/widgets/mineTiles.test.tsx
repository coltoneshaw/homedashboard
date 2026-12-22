import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { choresHousehold, choresStubs } from '@/test/choresHousehold';
import { renderModule, refuse } from '@/test/renderUi';
import { choreFamily, chorePerson, choreTickResult, choresBoard } from '@/test/wireFixtures';
import { BoardPage, defineModule } from '@/shared/board';
import type { TileSize } from '@/shared/ds';
import { choresModule } from '../module';

// Jo is 2, Fi is 3 and Wren is 4 in the seed family; Wren is hidden from the race.
function tileModule(widget: string, size: TileSize, personId: number) {
  function Harness() {
    return (
      <BoardPage
        board="tilehost"
        title="Host"
        personId={personId}
        defaults={[{ id: widget, widget, size }]}
      />
    );
  }
  return defineModule({
    id: 'tilehost',
    name: 'Host',
    routes: [{ path: '/host', Component: Harness }],
  });
}

type Options = Omit<Parameters<typeof renderModule>[1], 'at' | 'beside'>;

function show(widget: string, size: TileSize, personId: number, options: Options) {
  return renderModule(tileModule(widget, size, personId), {
    ...options,
    at: '/host',
    beside: [choresModule],
  });
}

const JOBS = 'chores.mine';
const STARS = 'chores.stars';

const race = () =>
  choresBoard({
    family: choreFamily({}),
    people: [
      chorePerson({
        personId: 2,
        starsThisWeek: 4,
        place: 2,
        starsLastWeek: 6,
        leftThisWeek: 3,
        leftStars: 5,
      }),
      chorePerson({ personId: 3, starsThisWeek: 6, place: 1 }),
    ],
  });

describe('My jobs', () => {
  const rows: [string, TileSize, number, string[], string[]][] = [
    ['1x1', '1x1', 2, ['left today', 'Then: Take out the bins'], ["I'll do it"]],
    ['2x1', '2x1', 2, ['3 left today', 'Take out the bins', 'Water the plants'], ["I'll do it"]],
    [
      '2x2',
      '2x2',
      2,
      ['3 left today', 'Return the library books', 'Up to 4 more stars from my jobs this week.'],
      [],
    ],
    ['2x2 for Fi, with the week and month', '2x2', 3, ['Tidy the shed', 'Clean the car'], []],
  ];

  it.each(rows)('draws %s', async (_name, size, personId, shown, absent) => {
    show(JOBS, size, personId, { api: choresStubs() });
    for (const words of shown) {
      expect(await screen.findByText(words)).toBeVisible();
    }
    for (const words of absent) {
      expect(screen.queryByRole('button', { name: words })).toBeNull();
    }
  });

  it('ticks a job and takes a grab, as whoever is here', async () => {
    const asked: string[] = [];
    show(JOBS, '2x2', 2, {
      who: 'kid',
      personId: 2,
      api: {
        ...choresStubs(),
        'PUT /chores/jobs/{id}/done': ({ path }) => {
          asked.push(String(path['id']));
          return choreTickResult();
        },
      },
    });
    await userEvent.click(await screen.findByRole('checkbox', { name: /Take out the bins/ }));
    await userEvent.click(screen.getByRole('button', { name: "I'll do it" }));
    await waitFor(() => {
      expect(asked).toEqual(['11', '14']);
    });
  });

  it("shows the server's refusal and nothing else", async () => {
    show(JOBS, '2x2', 2, {
      who: 'kid',
      personId: 3,
      api: {
        ...choresStubs(),
        'PUT /chores/jobs/{id}/done': () => refuse(403, 'That job is not yours to tick.'),
      },
    });
    await userEvent.click(await screen.findByRole('checkbox', { name: /Take out the bins/ }));
    expect(await screen.findByRole('alert')).toHaveTextContent('That job is not yours to tick.');
  });

  it('says so when the board cannot be read', async () => {
    show(JOBS, '2x1', 2, {
      api: { ...choresStubs(), 'GET /chores': () => refuse(500, 'Chores are unavailable.') },
    });
    expect(await screen.findByRole('alert')).toHaveTextContent('Chores are unavailable.');
  });
});

describe('My stars', () => {
  const rows: [string, TileSize, number, string[]][] = [
    ['1x1, first, tied', '1x1', 2, ['1st this week', '5 ★ last week']],
    ['2x1, first, tied', '2x1', 2, ['1st this week', '5 stars last week', 'Up 1 on last week']],
  ];

  it.each(rows)('draws %s', async (_name, size, personId, shown) => {
    show(STARS, size, personId, { api: choresStubs() });
    for (const words of shown) {
      expect(await screen.findByText(words)).toBeVisible();
    }
  });

  it.each<[TileSize, string[]]>([
    ['1x1', ['2nd this week', '2 behind Fi', '3 jobs left']],
    ['2x1', ['2nd this week', '2 behind Fi', 'Up to 5 more: you could pass Fi']],
  ])('says how far behind at %s', async (size, shown) => {
    show(STARS, size, 2, {
      api: { ...choresStubs(), 'GET /chores': race },
    });
    for (const words of shown) {
      expect(await screen.findByText(words)).toBeVisible();
    }
  });

  it('never guesses a place for someone hidden from the race', async () => {
    const { container } = show(STARS, '2x1', 4, {
      api: choresStubs(),
    });
    expect(await screen.findByText('job left this week')).toBeVisible();
    expect(container).not.toHaveTextContent(/1st|2nd|3rd|4th|behind|last week/);
    expect(choresHousehold().board.people[2]?.starsThisWeek).toBeUndefined();
  });
});
