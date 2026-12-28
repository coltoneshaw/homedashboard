import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { refuse, stubApi } from '@/test/stubApi';
import type { Stubs } from '@/test/stubApi';
import {
  device,
  deviceList,
  health,
  integration,
  integrationList,
  logList,
  notice,
  personDetail,
  personDetailList,
} from '@/test/wireFixtures';
import { AdminHome } from './AdminHome';
import { healthOf, needsOf } from './useAdminHome';

const none = { notices: [], services: [], people: [], failures: 0 };
const at = Date.parse('2026-12-14T12:00:00Z');

describe('what needs a parent', () => {
  it.each([
    { name: 'nothing', given: none, words: [] },
    {
      name: 'a failing service comes first',
      given: {
        ...none,
        notices: [notice({ title: 'Jobs to do' })],
        services: [integration({ name: 'Mealie', state: 'failing' })],
      },
      words: ['Mealie is not answering', 'Jobs to do'],
    },
    {
      name: 'a person with no PIN',
      given: { ...none, people: [personDetail({ name: 'Sam', hasPin: false })] },
      words: ['Sam has no PIN'],
    },
    {
      name: 'a person who left is not asked for a PIN',
      given: { ...none, people: [personDetail({ hasPin: false, active: false })] },
      words: [],
    },
    {
      name: 'services not set up come last',
      given: {
        ...none,
        services: [
          integration({ key: 'a', state: 'needs_setup' }),
          integration({ key: 'b', state: 'needs_setup' }),
          integration({ key: 'c', name: 'Seerr', state: 'needs_choice' }),
        ],
        failures: 1,
      },
      words: ['1 failure in the last day', 'Seerr needs a choice', '2 services not set up'],
    },
  ])('$name', ({ given, words }) => {
    expect(needsOf(given).map((need) => need.words)).toEqual(words);
  });
});

describe('health', () => {
  it.each([
    {
      name: 'all well',
      given: {
        health: health({ version: '1.2.0' }),
        services: [integration()],
        screens: [device({ lastSeenAt: '2026-12-14T11:00:00Z' })],
      },
      lines: [
        'Server OK Version 1.2.0 true',
        'Database OK Answering true',
        'Services 1 working 0 not set up true',
        'Screens 1 of 1 seen In the last day true',
      ],
    },
    {
      name: 'a failing service and a screen not seen',
      given: {
        health: health({ version: '1.2.0', status: 'degraded', database: 'unreachable' }),
        services: [integration({ state: 'failing' })],
        screens: [device({ lastSeenAt: '2026-12-12T11:00:00Z' })],
      },
      lines: [
        'Server Trouble Version 1.2.0 false',
        'Database Down unreachable false',
        'Services 0 working 1 failing false',
        'Screens 0 of 1 seen In the last day false',
      ],
    },
  ])('$name', ({ given, lines }) => {
    expect(
      healthOf({ ...given, at }).map(
        (line) => `${line.name} ${line.state} ${line.detail} ${String(line.isFine)}`,
      ),
    ).toEqual(lines);
  });
});

describe('the first page when the server is in trouble', () => {
  const answers = {
    'GET /notices': () => ({ notices: [] }),
    'GET /integrations': () => integrationList(),
    'GET /people/details': () => personDetailList(),
    'GET /logs': () => logList(),
    'GET /devices': () => deviceList(),
    'GET /health': () => health(),
  } satisfies Stubs;

  it.each([
    {
      name: 'a read that is refused is a need, never the all clear',
      stubs: { ...answers, 'GET /notices': () => refuse(500, 'Down') },
      shows: 'Could not read notices',
    },
    {
      name: 'a 503 from health still draws its lines',
      stubs: {
        ...answers,
        'GET /health': () =>
          Response.json(health({ status: 'degraded', database: 'unreachable' }), { status: 503 }),
      },
      shows: 'Down',
    },
  ])('$name', async ({ stubs, shows }) => {
    stubApi(stubs);
    renderUi(<AdminHome />);
    expect(await screen.findByText(shows)).toBeVisible();
    expect(screen.queryByText('Nothing needs you.')).toBeNull();
    expect(screen.queryByText('Could not reach the server')).toBeNull();
  });
});
