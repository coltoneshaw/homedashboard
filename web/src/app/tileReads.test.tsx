import { QueryClient } from '@tanstack/react-query';
import { screen, waitFor } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { useNow } from '@/shared/board';
import type { Placement } from '@/shared/board';
import { renderUi, stubApi } from '@/test/renderUi';
import {
  fitnessStrengthList,
  fitnessWeek,
  moduleSettings,
  groceryList,
  groceryLists,
  personList,
  session,
  todoList,
  weather,
} from '@/test/wireFixtures';
import { modules } from './modules';

/**
A server that answers each tile's reads with nothing yet, and writes down
every one asked, as its route and query.
*/
function countingServer() {
  const asked: string[] = [];
  const note = (route: string, query: URLSearchParams) => {
    const said = query.toString();
    asked.push(said === '' ? route : `${route}?${said}`);
  };
  stubApi({
    'GET /session': () => session({ kind: 'device', deviceKind: 'wall', canAdmin: false }),
    'GET /people': () => personList(),
    'GET /notices': () => ({ notices: [] }),
    'GET /calendar/events': ({ query }) => {
      note('GET /calendar/events', query);
      return { events: [] };
    },
    'GET /modules/{id}/settings': ({ path, query }) => {
      note(`GET /modules/${path['id'] ?? ''}/settings`, query);
      return moduleSettings({ settings: {} });
    },
    'GET /weather': ({ query }) => {
      note('GET /weather', query);
      return weather({
        connected: false,
        observedAt: '',
        tempF: 0,
        feelsF: 0,
        sky: 'sun',
        summary: '',
        highF: 0,
        lowF: 0,
        windMph: 0,
        humidityPct: 0,
        rainPct: 0,
        hours: [],
        days: [],
      });
    },
    'GET /meals/plan': ({ query }) => {
      note('GET /meals/plan', query);
      return { days: [] };
    },
    'GET /lists': ({ query }) => {
      note('GET /lists', query);
      return groceryLists([]);
    },
    'GET /lists/{id}': ({ path, query }) => {
      note(`GET /lists/${path['id'] ?? ''}`, query);
      return groceryList([]);
    },
    'GET /meals/stock': ({ query }) => {
      note('GET /meals/stock', query);
      return { items: [] };
    },
    'GET /todos': ({ query }) => {
      note('GET /todos', query);
      return todoList();
    },
    'GET /fitness/week': ({ query }) => {
      note('GET /fitness/week', query);
      return fitnessWeek({ weekOf: '2026-12-14', people: [], isKept: false });
    },
    'GET /fitness/strength': ({ query }) => {
      note('GET /fitness/strength', query);
      return fitnessStrengthList({ lifts: [], isKept: false });
    },
  });
  return asked;
}

const byName = (a: string, b: string) => a.localeCompare(b);

const widget = (id: string) =>
  modules.flatMap((module) => module.widgets ?? []).find((each) => each.id === id);

/**
The tile drawn as a board draws it, and its `reads` for the same moment.
*/
function Probe({
  placement,
  onReads,
}: {
  placement: Placement;
  onReads: (reads: ReturnType<NonNullable<ReturnType<typeof widget>>['readsFor']>) => void;
}) {
  const now = useNow();
  const each = widget(placement.widget);
  if (!each || now.isSample) return null;
  onReads(each.readsFor(placement, now));
  return <div data-testid="tile">{each.render(placement)}</div>;
}

/**
Every widget whose `reads` asks something, and how many reads it has beyond
its first draw. A widget that reads ahead needs a row here.
*/
const rows = [
  { id: 'calendar.day', size: '2x3', also: 0 },
  { id: 'calendar.week', size: '4x1', also: 0 },
  // Both months are read ahead, as a parent's choice in Admin decides which shows.
  { id: 'calendar.month', size: '4x2', also: 1 },
  { id: 'calendar.weather', size: '2x1', also: 0 },
  { id: 'meals.tonight', size: '2x1', also: 0 },
  { id: 'meals.week', size: '1x1', also: 0 },
  { id: 'meals.days', size: '6x1', also: 0 },
  { id: 'meals.groceries', size: '4x2', also: 0 },
  { id: 'meals.stock', size: '2x2', also: 0 },
  { id: 'me.person', size: '2x2', also: 0 },
  { id: 'fitness.done', size: '1x1', also: 0 },
  { id: 'fitness.week', size: '3x1', also: 0 },
  { id: 'fitness.log', size: '2x1', also: 0 },
  { id: 'fitness.people', size: '2x1', also: 0 },
  { id: 'fitness.lifts', size: '2x1', also: 0 },
  { id: 'fitness.next', size: '2x2', also: 0 },
  { id: 'fitness.lift', size: '2x1', also: 0 },
] as const;

/**
A moment to ask `reads` for, outside any screen.
*/
const someMoment = {
  today: '2026-12-14',
  date: 'Monday, December 14',
  time: '10:05',
  period: 'am',
  minutes: 605,
  timezone: 'America/Chicago',
  isSample: false,
  at: 0,
} as const;

describe("a tile's reads are what its first draw asks", () => {
  it('has a row for every widget that reads ahead', () => {
    const reading = modules
      .flatMap((module) => module.widgets ?? [])
      .filter((each) => {
        const size = each.sizes[0];
        return each.readsFor({ id: each.id, widget: each.id, size }, someMoment).length > 0;
      })
      .map((each) => each.id);
    expect(reading.toSorted(byName)).toEqual(rows.map((row) => row.id).toSorted(byName));
  });

  it.each(rows)('$id', async ({ id, size, also }) => {
    const asked = countingServer();
    let reads: Parameters<Parameters<typeof Probe>[0]['onReads']>[0] = [];
    renderUi(
      <Probe
        placement={{ id, widget: id, size }}
        onReads={(given) => {
          reads = given;
        }}
      />,
    );
    expect(await screen.findByTestId('tile')).toBeInTheDocument();
    await waitFor(() => {
      expect(asked.length).toBeGreaterThan(0);
    });
    // Every read of the draw, once it has settled.
    await waitFor(() => {
      expect(new Set(asked).size).toBeGreaterThanOrEqual(reads.length - also);
    });
    const drawn = new Set(asked);
    asked.length = 0;
    const client = new QueryClient();
    for (const read of reads) await read.fetch(client);
    const warmed = new Set(asked);
    // Nothing the draw asks is left out, and nothing more is read than it
    // says (the month's other range aside).
    for (const each of drawn) expect(warmed).toContain(each);
    expect(warmed.size).toBe(drawn.size + also);
  });
});
