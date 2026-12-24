import { readFileSync } from 'node:fs';
import { act, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { markStreamDown, markStreamUp } from '@/lib/liveState';
import { renderUi, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
import { StaleChip } from './StaleChip';

const SECOND = 1000;

function serve(time: string, timezone: string) {
  stubApi({
    'GET /session': () => session({ serverTime: time, timezone, clockFrozen: true }),
  });
}

describe('StaleChip', () => {
  beforeEach(() => {
    vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval', 'Date'] });
    vi.setSystemTime(new Date('2026-12-24T22:20:00Z'));
  });

  afterEach(() => {
    markStreamUp();
    vi.useRealTimers();
  });

  it.each([
    { what: 'the first minute', seconds: 30, label: null },
    {
      what: 'two minutes, named in the household clock',
      seconds: 120,
      label: 'Out of date since 4:18 PM',
    },
  ])('after $what of a dropped stream: $label', async ({ seconds, label }) => {
    serve('2026-12-24T22:20:00Z', 'America/Chicago');
    renderUi(<StaleChip />);
    await act(async () => {
      await vi.advanceTimersByTimeAsync(0);
    });
    act(() => {
      markStreamDown(Date.now());
    });
    await act(async () => {
      await vi.advanceTimersByTimeAsync(seconds * SECOND);
    });
    if (label) expect(screen.getByRole('status', { name: label })).toBeInTheDocument();
    else expect(screen.queryByRole('status', { name: /Out of date/ })).toBeNull();
  });

  it('trims the icon-only form at the same width the words go (Mantine sm, 48em)', () => {
    const css = readFileSync(`${import.meta.dirname}/StaleChip.module.css`, 'utf8');
    expect(css).toMatch(/@media \(max-width: 47\.99375em\)/);
    const source = readFileSync(`${import.meta.dirname}/StaleChip.tsx`, 'utf8');
    expect(source).toMatch(/visibleFrom="sm"/);
  });
});
