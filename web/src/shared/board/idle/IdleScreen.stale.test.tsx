import { readFileSync } from 'node:fs';
import { act, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { markStreamDown, markStreamUp } from '@/lib/liveState';
import { renderUi, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
import { IdleScreen } from './IdleScreen';

describe('an idle wall that is out of date', () => {
  beforeEach(() => {
    vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval', 'Date'] });
    vi.setSystemTime(new Date('2026-12-24T22:20:00Z'));
  });

  afterEach(() => {
    markStreamUp();
    vi.useRealTimers();
  });

  it.each([
    { what: 'in step', seconds: undefined, label: null },
    { what: 'down for two minutes', seconds: 120, label: 'Out of date since 4:18 PM' },
  ])('with the stream $what: $label', async ({ seconds, label }) => {
    stubApi({
      'GET /session': () =>
        session({
          serverTime: '2026-12-24T22:20:00Z',
          timezone: 'America/Chicago',
          clockFrozen: true,
        }),
    });
    renderUi(
      <IdleScreen
        album={{ kind: 'none' }}
        canConnect={false}
        onWake={() => undefined}
        onConnect={() => undefined}
      />,
    );
    await act(async () => {
      await vi.advanceTimersByTimeAsync(0);
    });
    if (seconds !== undefined) {
      act(() => {
        markStreamDown(Date.now());
      });
      await act(async () => {
        await vi.advanceTimersByTimeAsync(seconds * 1000);
      });
    }
    if (label) expect(screen.getByRole('status', { name: label })).toBeInTheDocument();
    else expect(screen.queryByRole('status', { name: /Out of date/ })).toBeNull();
  });

  it('sits at the bottom right, above the hint, where the clock (never there) does not go', () => {
    const css = readFileSync(`${import.meta.dirname}/IdleScreen.module.css`, 'utf8');
    const block = /\n\.stale \{([^}]*)\}/.exec(css)?.[1] ?? '';
    expect(block).toMatch(/right:/);
    expect(block).not.toMatch(/left:/);
    expect(block).toMatch(/bottom: calc\([\s\S]*1\.3vw/);
  });
});
