import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { lockAudio } from '@/shared/sounds';
import { renderUi, stubApi } from '@/test/renderUi';
import { calendarEvent, sounds } from '@/test/wireFixtures';
import { ComingUpBell } from './ComingUpBell';

function serve(minutes: readonly number[]) {
  stubApi({
    'GET /calendar/sounds': () => sounds({}),
    'GET /calendar/events': () => ({
      events: minutes.map((m, index) =>
        calendarEvent({
          id: `e${String(index)}`,
          title: `Event ${String(index)}`,
          start: new Date(Date.now() + m * 60_000 + 20_000).toISOString(),
          timeLabel: '3:30',
        }),
      ),
    }),
  });
}

beforeEach(() => {
  localStorage.clear();
  lockAudio();
});

describe('ComingUpBell', () => {
  it('nothing due: the panel says so', async () => {
    serve([]);
    renderUi(<ComingUpBell />);
    await userEvent.click(await screen.findByRole('button', { name: 'Coming up: nothing' }));
    expect(await screen.findByText('Nothing coming up')).toBeVisible();
  });

  it('lists soonest first, coral only under 5 minutes, and Got it takes one away', async () => {
    serve([8, 3]);
    renderUi(<ComingUpBell />);
    await userEvent.click(
      await screen.findByRole('button', { name: 'Coming up: 2' }, { timeout: 5000 }),
    );
    expect(await screen.findByText('2 things')).toBeVisible();
    const cards = screen.getAllByRole('listitem');
    expect(cards[0]).toHaveTextContent('Event 1');
    expect(cards[0]).toHaveTextContent('In 4 min');
    expect(cards[0]).toHaveAttribute('data-soon', 'true');
    expect(cards[1]).toHaveTextContent('In 9 min');
    expect(cards[1]).not.toHaveAttribute('data-soon');
    await userEvent.click(screen.getByRole('button', { name: 'Got it: Event 1' }));
    expect(screen.queryByText('Event 1')).toBeNull();
    expect(screen.getByText('1 thing')).toBeVisible();
  });
});
