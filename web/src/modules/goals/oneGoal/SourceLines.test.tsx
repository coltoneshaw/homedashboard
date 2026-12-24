import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import type { GoalDetail } from '@/lib/wire';
import { renderUi } from '@/test/renderUi';
import { SourceLines } from './SourceLines';

type Source = NonNullable<GoalDetail['source']>;

const source = (overrides: Partial<Source>): Source => ({
  offerKey: 'tracker.saving',
  module: 'tracker',
  state: 'ok',
  hand: 'none',
  ...overrides,
});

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
      said: ['What it counts is gone'],
    },
    {
      name: 'its screen switched off',
      given: source({ state: 'paused' }),
      said: ['Paused while its screen is off'],
    },
    {
      name: 'a parent, who is told why and where to fix it',
      given: source({
        state: 'missing',
        detail: 'That account is gone.',
        openLabel: 'Open Tracker',
        openUrl: '/tracker',
      }),
      said: ['What it counts is gone', 'That account is gone.', 'Open Tracker'],
    },
  ])('says $name', ({ given, said }) => {
    const { container } = renderUi(<SourceLines source={given} />);
    for (const words of said) expect(screen.getByText(words)).toBeVisible();
    const lines = [...container.querySelectorAll('p')].map((line) => line.textContent);
    expect(lines).toEqual(said);
    expect(lines.join('')).not.toContain('undefined');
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
