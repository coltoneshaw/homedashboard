import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderModule';
import { calendarEvent } from '@/test/wireFixtures';
import { calendarModule } from './module';

// Today is Monday, Dec 14 in the tests.
const christmas = calendarEvent({
  id: 'date-1',
  title: 'Christmas Eve',
  kind: 'special_date',
  isAllDay: true,
  start: '2026-12-24T06:00:00Z',
  end: '2026-12-25T06:00:00Z',
  timeLabel: 'All day',
});
const swim = calendarEvent({
  id: 'feed-2',
  title: 'Swim class',
  start: '2026-12-15T22:00:00Z',
  end: '2026-12-15T23:00:00Z',
  timeLabel: '4:00 to 5:00',
});

function open() {
  const asked: string[] = [];
  renderModule(calendarModule, {
    at: '/calendar',
    api: {
      'GET /calendar/events': ({ query }) => {
        asked.push(`${query.get('from') ?? ''} to ${query.get('to') ?? ''}`);
        return { events: [christmas, swim] };
      },
    },
  });
  return asked;
}

async function sheet() {
  const [expand] = await screen.findAllByRole('button', { name: 'Open This week full screen' });
  if (!expand) throw new Error('This week has no expand button');
  await userEvent.click(expand);
  return within(await screen.findByRole('dialog', { name: /^This week/ }));
}

describe('the opened week', () => {
  it('opens from This week with the week, a small month and the dates', async () => {
    open();
    const week = await sheet();
    expect(week.getByText('Mon, Dec 14 to Sun, Dec 20')).toBeVisible();
    expect(week.getByText('December 2026')).toBeVisible();
    expect(week.getByText('Dates')).toBeVisible();
    expect(week.getByText('Thu, Dec 24')).toBeVisible();
    expect(await week.findByText('Swim class')).toBeVisible();
    expect(week.getByText('4:00')).toBeVisible();
  });

  it.each([
    {
      steps: ['Next week'],
      title: 'Week',
      range: 'Mon, Dec 21 to Sun, Dec 27',
      asks: '2026-12-21 to 2026-12-27',
    },
    {
      steps: ['Last week'],
      title: 'Week',
      range: 'Mon, Dec 7 to Sun, Dec 13',
      asks: '2026-12-07 to 2026-12-13',
    },
    {
      steps: ['Next week', 'Today'],
      title: 'This week',
      range: 'Mon, Dec 14 to Sun, Dec 20',
      asks: '2026-12-14 to 2026-12-20',
    },
  ])('after $steps shows $range', async ({ steps, title, range, asks }) => {
    const asked = open();
    let week = await sheet();
    for (const step of steps) await userEvent.click(week.getByRole('button', { name: step }));
    week = within(await screen.findByRole('dialog', { name: new RegExp(`^${title}`) }));
    expect(week.getByText(range)).toBeVisible();
    await waitFor(() => {
      expect(asked).toContain(asks);
    });
  });

  it('has Today off while on this week', async () => {
    open();
    const week = await sheet();
    expect(week.getByRole('button', { name: 'Today' })).toBeDisabled();
  });

  it.each([
    { step: 'Next month', month: 'January 2027', asks: '2027-01-01 to 2027-01-31' },
    { step: 'Last month', month: 'November 2026', asks: '2026-11-01 to 2026-11-30' },
  ])('steps the small month on its own: $step', async ({ step, month, asks }) => {
    const asked = open();
    const week = await sheet();
    await userEvent.click(week.getByRole('button', { name: step }));
    expect(await week.findByText(month)).toBeVisible();
    await waitFor(() => {
      expect(asked).toContain(asks);
    });
  });
});

describe('This month', () => {
  it.each([
    { steps: ['Next month'], month: 'January 2027', asks: '2027-01-01 to 2027-01-31' },
    {
      steps: ['Last month', 'Last month'],
      month: 'October 2026',
      asks: '2026-10-01 to 2026-10-31',
    },
    { steps: ['Next month', 'Today'], month: 'December 2026', asks: '2026-12-01 to 2026-12-31' },
  ])('after $steps shows $month', async ({ steps, month, asks }) => {
    const asked = open();
    for (const step of steps) {
      await userEvent.click(await screen.findByRole('button', { name: step }));
    }
    expect(await screen.findByText(month)).toBeVisible();
    await waitFor(() => {
      expect(asked).toContain(asks);
    });
  });
});
