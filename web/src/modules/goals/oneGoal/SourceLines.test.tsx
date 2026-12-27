import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import type { GoalDetail } from '@/lib/wire';
import { renderUi, stubApi } from '@/test/renderUi';
import { goalSourceState, session } from '@/test/wireFixtures';
import { SourceLines } from './SourceLines';

type Source = NonNullable<GoalDetail['source']>;

const source = (overrides: Partial<Source>): Source => goalSourceState(overrides);

describe('SourceLines', () => {
  it.each([
    { name: 'a goal with no source', given: undefined, said: [] },
    { name: 'a source that reads well', given: source({}), said: [] },
    {
      name: 'some of it gone, for a kid',
      given: source({ state: 'partial' }),
      said: ['Some of what it counts is gone'],
    },
    {
      name: 'all of it gone, for a kid',
      given: source({ state: 'missing' }),
      said: ['No longer there'],
    },
    {
      name: 'its screen switched off',
      given: source({ state: 'paused' }),
      said: ['Paused while its screen is off'],
    },
    {
      name: 'a source never read',
      given: source({ state: 'unread' }),
      said: ['Not read yet'],
    },
    {
      name: 'a parent, who is told why and where to fix it',
      given: source({
        state: 'missing',
        detail: 'That account is gone.',
        openLabel: 'Open Tracker',
        openUrl: '/tracker',
      }),
      said: ['No longer there', 'That account is gone.', 'Open Tracker'],
    },
  ])('says $name', ({ given, said }) => {
    const { container } = renderUi(<SourceLines source={given} />);
    for (const words of said) expect(screen.getByText(words)).toBeVisible();
    const lines = [...container.querySelectorAll('p')].map((line) => line.textContent);
    expect(lines).toEqual(said);
    expect(lines.join('')).not.toContain('undefined');
  });

  // The household's today is 14 December 2026 in Chicago.
  it.each([
    {
      name: 'unread since yesterday',
      state: 'unread' as const,
      lastReadAt: '2026-12-13T20:00:00Z',
      said: 'Not read since yesterday',
    },
    {
      name: 'unread since early December',
      state: 'unread' as const,
      lastReadAt: '2026-12-02T18:00:00Z',
      said: 'Not read since December 2',
    },
    {
      name: 'yesterday',
      state: 'paused' as const,
      lastReadAt: '2026-12-13T20:00:00Z',
      said: 'Paused since yesterday',
    },
    {
      name: 'a day further back',
      state: 'paused' as const,
      lastReadAt: '2026-12-02T18:00:00Z',
      said: 'Paused since December 2',
    },
    {
      name: 'the household day, not UTC',
      state: 'paused' as const,
      lastReadAt: '2026-12-03T03:00:00Z',
      said: 'Paused since December 2',
    },
    {
      name: 'today',
      state: 'paused' as const,
      lastReadAt: '2026-12-14T15:00:00Z',
      said: 'Paused since today',
    },
  ])('names the day of its last read: $name', async ({ state, lastReadAt, said }) => {
    stubApi({ 'GET /session': () => session() });
    renderUi(<SourceLines source={source({ state, lastReadAt })} />);
    expect(await screen.findByText(said)).toBeVisible();
  });

  it('links the way to open the number only when the server sent both words', () => {
    renderUi(<SourceLines source={source({ openLabel: 'Open Tracker' })} />);
    expect(screen.queryByRole('link')).toBeNull();
  });

  it('links to where the number is kept', () => {
    renderUi(<SourceLines source={source({ openLabel: 'Open Tracker', openUrl: '/tracker' })} />);
    expect(screen.getByRole('link', { name: 'Open Tracker' })).toHaveAttribute('href', '/tracker');
  });
});
