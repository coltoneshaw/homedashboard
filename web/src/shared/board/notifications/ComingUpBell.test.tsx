import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { lockAudio } from '@/shared/sounds';
import { renderUi, stubApi } from '@/test/renderUi';
import { calendarEvent, notice, sounds } from '@/test/wireFixtures';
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
          timeLabel: '3:30 to 4:30',
          startLabel: '3:30',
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
    await userEvent.click(await screen.findByRole('button', { name: 'Notifications: nothing' }));
    expect(await screen.findByText('Nothing new')).toBeVisible();
  });

  it('lists soonest first, coral only under 5 minutes, and Got it takes one away', async () => {
    serve([8, 3]);
    renderUi(<ComingUpBell />);
    await userEvent.click(
      await screen.findByRole('button', { name: 'Notifications: 2' }, { timeout: 5000 }),
    );
    expect(await screen.findByText('2 things')).toBeVisible();
    const cards = screen.getAllByRole('listitem');
    expect(cards[0]).toHaveTextContent('Event 1');
    expect(cards[0]).toHaveTextContent('In 4 min');
    expect(cards[0]).toHaveTextContent('3:30');
    expect(cards[0]).not.toHaveTextContent('4:30');
    expect(cards[0]).toHaveAttribute('data-soon', 'true');
    expect(cards[1]).toHaveTextContent('In 9 min');
    expect(cards[1]).not.toHaveAttribute('data-soon');
    await userEvent.click(screen.getByRole('button', { name: 'Got it: Event 1' }));
    expect(screen.queryByText('Event 1')).toBeNull();
    expect(screen.getByText('1 thing')).toBeVisible();
  });

  it('lists a raised notice with its count, counts it on the bell and opens its sheet', async () => {
    stubApi({
      'GET /calendar/sounds': () => sounds({}),
      'GET /calendar/events': () => ({ events: [] }),
      'GET /notices': () => ({
        notices: [
          notice({
            id: 7,
            type: 'money.waiting',
            module: 'money',
            subject: '',
            kind: 'standing',
            level: 'attention',
            title: 'Waiting on you',
            detail: '3 to look at',
            count: 3,
            createdAt: '2026-12-25T10:00:00Z',
          }),
        ],
      }),
    });
    renderUi(<ComingUpBell />);
    await userEvent.click(await screen.findByRole('button', { name: 'Notifications: 3' }));
    const card = await screen.findByRole('listitem');
    expect(card).toHaveTextContent('Waiting on you');
    expect(card).toHaveTextContent('3');
    expect(screen.getByText('3 things')).toBeVisible();
    expect(screen.queryByRole('button', { name: /Got it/ })).toBeNull();
    await userEvent.click(screen.getByRole('button', { name: 'Open: Waiting on you' }));
    expect(screen.queryByRole('listitem')).toBeNull();
  });

  it('a standing notice its module lets go shows Dismiss, and Dismiss clears it', async () => {
    let cleared = 0;
    stubApi({
      'GET /calendar/sounds': () => sounds({}),
      'GET /calendar/events': () => ({ events: [] }),
      'GET /notices': () => ({
        notices: [
          notice({
            id: 9,
            type: 'movies.failed',
            module: 'movies',
            subject: '101',
            kind: 'standing',
            level: 'attention',
            title: 'Could not get Dune',
            detail: 'Seerr could not get it.',
            count: 1,
            createdAt: '2026-12-25T10:00:00Z',
          }),
        ],
      }),
      'DELETE /notices/{id}': () => {
        cleared += 1;
        return undefined;
      },
    });
    renderUi(<ComingUpBell />);
    await userEvent.click(await screen.findByRole('button', { name: /^Notifications/ }));
    await userEvent.click(
      await screen.findByRole('button', { name: 'Dismiss: Could not get Dune' }),
    );
    expect(cleared).toBe(1);
  });
});
