import { screen, waitFor } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
import { useNow } from './useNow';

function Clock() {
  const now = useNow();
  return (
    <p>
      {now.time} {now.period} on {now.date}, {now.today}
    </p>
  );
}

describe('useNow', () => {
  it('stands at the sample moment with no server', () => {
    renderUi(<Clock />);
    expect(screen.getByText('10:05 am on Monday, December 14, 2026-12-14')).toBeVisible();
  });

  it("tells the server's time in the household's zone, whatever zone the screen is in", async () => {
    stubApi({
      'GET /session': () =>
        session({ serverTime: '2027-01-01T03:30:00Z', timezone: 'America/Chicago' }),
    });
    renderUi(<Clock />);
    expect(await screen.findByText('9:30 pm on Thursday, December 31, 2026-12-31')).toBeVisible();
  });

  it.each([
    { case: 'an empty zone, as a browser nobody knows is sent', timezone: '' },
    { case: 'a zone no browser knows', timezone: 'Mars/Olympus' },
  ])('waits at the sample moment instead of throwing, given $case', async ({ timezone }) => {
    let isAsked = false;
    stubApi({
      'GET /session': () => {
        isAsked = true;
        return session({
          kind: 'none',
          authenticated: false,
          timezone,
          serverTime: '2027-01-01T03:30:00Z',
        });
      },
    });
    renderUi(<Clock />);
    await waitFor(() => {
      expect(isAsked).toBe(true);
    });
    await waitFor(() => {
      expect(screen.getByText('10:05 am on Monday, December 14, 2026-12-14')).toBeVisible();
    });
  });
});
