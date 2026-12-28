import { describe, expect, it } from 'vitest';
import { device, health, integration, notice, personDetail } from '@/test/wireFixtures';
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
