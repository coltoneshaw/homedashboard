import { screen } from '@testing-library/react';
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
});
