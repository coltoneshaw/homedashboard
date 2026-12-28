import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderAdmin, renderModule } from '@/test/renderModule';
import {
  calendarEvent,
  calendarEventDetail,
  calendarEventSource,
  personList,
} from '@/test/wireFixtures';
import type { CalendarEventSource } from '@/lib/wire';
import { calendarModule } from './module';

const alex = calendarEventSource({ feedId: 1, feedName: "Alex's calendar", personId: 1 });
const jo = calendarEventSource({ feedId: 2, feedName: "Jo's calendar", personId: 2 });
const family: CalendarEventSource = calendarEventSource({ feedId: 3, feedName: 'Family' });

// Today is Dec 14 in the tests.
const together = calendarEvent({
  id: 'feed-9',
  entryId: 9,
  title: 'Parent meeting',
  isFamily: false,
  personIds: [1, 2],
  sources: [alex, jo],
});

const moved = (id: string, who: CalendarEventSource, start: string, end: string, label: string) =>
  calendarEvent({
    id,
    title: 'Piano',
    isFamily: false,
    personIds: [who.personId].filter((person) => person !== undefined),
    sources: [who],
    start,
    end,
    timeLabel: label,
  });

const settings = (monthView?: string) => ({
  'GET /modules/{id}/settings': () => ({ settings: monthView ? { monthView } : {} }),
});

describe('an event on two calendars', () => {
  it('is one line in the month', async () => {
    renderModule(calendarModule, {
      at: '/calendar',
      api: { 'GET /calendar/events': () => ({ events: [together] }) },
    });
    expect(await screen.findByRole('button', { name: 'Dec 14: 1 on the calendar' })).toBeVisible();
  });

  it('shows the names as plain text in the week', async () => {
    renderModule(calendarModule, {
      at: '/calendar',
      api: { 'GET /calendar/events': () => ({ events: [together] }) },
    });
    // Once in the week and once on the day's block: each tile draws when its own read answers.
    await waitFor(() => {
      expect(screen.getAllByText('Alex + Jo')).toHaveLength(2);
    });
  });

  it('is one block across both columns in the day, each part named', async () => {
    const { container } = renderModule(calendarModule, {
      at: '/calendar',
      api: { 'GET /calendar/events': () => ({ events: [together] }) },
    });
    await screen.findAllByText('Alex + Jo');
    await waitFor(() => {
      expect(container.querySelectorAll('[data-joined]')).toHaveLength(2);
    });
    const [start, end] = [...container.querySelectorAll('[data-joined]')];
    expect(start).toHaveAttribute('data-joined', 'start');
    expect(end).toHaveAttribute('data-joined', 'end');
    expect(start).toHaveTextContent('Parent meeting');
    // The other column's part says the title too: a block is never empty.
    expect(end).toHaveTextContent('Parent meeting');
  });

  it.each([
    {
      name: "two people's",
      sources: [alex, jo] as CalendarEventSource[],
      line: "On Alex's and Jo's calendars",
    },
    {
      name: "a person's and the family's",
      sources: [alex, family],
      line: "On Alex's and the family's calendars",
    },
    {
      name: 'two feeds of one person',
      sources: [alex, calendarEventSource({ feedId: 4, feedName: 'Work', personId: 1 })],
      line: "On Alex's calendar",
    },
    {
      name: 'three people',
      sources: [
        alex,
        jo,
        calendarEventSource({ feedId: 5, feedName: "Fi's calendar", personId: 3 }),
      ],
      line: "On Alex's, Jo's and Fi's calendars",
    },
    {
      name: 'a name that ends in s',
      sources: [
        alex,
        calendarEventSource({ feedId: 6, feedName: "Chris's calendar", personId: 4 }),
      ],
      line: "On Alex's and Chris's calendars",
    },
    {
      name: 'the family only',
      sources: [family, calendarEventSource({ feedId: 7, feedName: 'School' })],
      line: "On the family's calendar",
    },
    {
      name: 'a person who is gone, left out',
      sources: [alex, calendarEventSource({ feedId: 8, feedName: 'Old', personId: 99 })],
      line: "On Alex's calendar",
    },
  ] as { name: string; sources: CalendarEventSource[]; line: string }[])(
    'says in one line whose calendars it is on: $name',
    async ({ sources, line }) => {
      const event = calendarEvent({ ...together, sources });
      renderModule(calendarModule, {
        at: '/calendar',
        api: {
          // The fourth person is Chris here, for a name that ends in s.
          'GET /people': () =>
            personList({
              people: personList().people.map((each) =>
                each.id === 4 ? { ...each, name: 'Chris', initial: 'C' } : each,
              ),
            }),
          'GET /calendar/events': () => ({ events: [event] }),
          'GET /calendar/events/{id}': () => calendarEventDetail({ event }),
        },
      });
      await userEvent.click(await screen.findByRole('button', { name: /^Parent meeting 5:00/ }));
      const sheet = within(await screen.findByRole('dialog', { name: 'Parent meeting' }));
      expect(await sheet.findByText(line)).toBeVisible();
      expect(sheet.getByText('When')).toBeVisible();
      expect(sheet.getByText('Where')).toBeVisible();
      expect(sheet.queryByText('On calendars')).toBeNull();
      expect(sheet.queryByText(/Shown once/)).toBeNull();
      // Both initials, one face each.
      expect(sheet.getByText('A')).toBeVisible();
      expect(sheet.getByText('J')).toBeVisible();
    },
  );

  it('says no calendar line when every person it names is gone', async () => {
    const event = calendarEvent({
      ...together,
      sources: [
        calendarEventSource({ feedId: 8, feedName: 'Old', personId: 99 }),
        calendarEventSource({ feedId: 9, feedName: 'Older', personId: 98 }),
      ],
    });
    renderModule(calendarModule, {
      at: '/calendar',
      api: {
        'GET /calendar/events': () => ({ events: [event] }),
        'GET /calendar/events/{id}': () => calendarEventDetail({ event }),
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: /^Parent meeting 5:00/ }));
    const sheet = within(await screen.findByRole('dialog', { name: 'Parent meeting' }));
    await sheet.findByText('When');
    expect(sheet.queryByText(/^On /)).toBeNull();
    expect(sheet.queryByText(/the family/)).toBeNull();
  });

  it('shows an event twice when the times differ, because it is not the same event', async () => {
    renderModule(calendarModule, {
      at: '/calendar',
      api: {
        'GET /calendar/events': () => ({
          events: [
            moved('a', alex, '2026-12-14T23:00:00Z', '2026-12-15T00:00:00Z', '4:00 to 5:00'),
            moved('b', jo, '2026-12-15T00:00:00Z', '2026-12-15T01:00:00Z', '5:00 to 6:00'),
          ],
        }),
      },
    });
    expect(await screen.findByText('Piano 4:00')).toBeVisible();
    expect(screen.getByText('Piano 5:00')).toBeVisible();
    expect(screen.queryByText('A J')).toBeNull();
  });
});

describe('an event with no calendar', () => {
  it('shows no tag and no calendar list, in the month or the sheet', async () => {
    const trip = calendarEvent({
      id: 'trip-1',
      entryId: 9,
      title: 'Trip to Lisbon',
      isFamily: true,
      personIds: [1, 2],
      sources: [],
    });
    renderModule(calendarModule, {
      at: '/calendar',
      api: {
        'GET /calendar/events': () => ({ events: [trip] }),
        'GET /calendar/events/{id}': () => calendarEventDetail({ event: trip }),
      },
    });
    const [open] = await screen.findAllByRole('button', { name: /Trip to Lisbon/ });
    if (open === undefined) throw new Error('no event button');
    await userEvent.click(open);
    const sheet = within(await screen.findByRole('dialog', { name: 'Trip to Lisbon' }));
    expect(sheet.queryByText(/calendars:/)).toBeNull();
    expect(sheet.queryByText(/Shown once/)).toBeNull();
    expect(screen.queryByText('A J')).toBeNull();
    expect(screen.queryByText('Alex + Jo')).toBeNull();
  });
});

describe('a merged event with a busy-only copy', () => {
  it('opens a sheet with no calendar list', async () => {
    const busy = calendarEvent({
      id: 'feed-5',
      entryId: 5,
      title: 'Busy',
      isMasked: true,
      personIds: [1, 2],
      sources: [
        calendarEventSource({ feedId: 1, feedName: 'Busy', personId: 1 }),
        calendarEventSource({ feedId: 2, feedName: 'Work', personId: 2 }),
      ],
    });
    renderModule(calendarModule, {
      at: '/calendar',
      api: {
        'GET /calendar/events': () => ({ events: [busy] }),
        'GET /calendar/events/{id}': () => calendarEventDetail({ event: busy }),
      },
    });
    const [open] = await screen.findAllByRole('button', { name: /Busy/ });
    if (open === undefined) throw new Error('no event button');
    await userEvent.click(open);
    const sheet = within(await screen.findByRole('dialog', { name: 'Busy' }));
    expect(sheet.queryByText(/calendars:/)).toBeNull();
    expect(sheet.queryByText(/Shown once/)).toBeNull();
  });
});

describe('the sheet of a merged event', () => {
  it.each([
    {
      name: 'one person',
      personIds: [2],
      sources: [jo],
      line: "parent Meeting 7:00 to 8:00 on Jo's calendar is a separate event.",
    },
    {
      name: 'several people',
      personIds: [1, 2],
      sources: [alex, jo],
      line: "parent Meeting 7:00 to 8:00 on Alex's and Jo's calendars is a separate event.",
    },
    {
      name: 'nobody',
      personIds: [],
      sources: [family],
      line: 'parent Meeting 7:00 to 8:00 is a separate event.',
    },
  ] as { name: string; personIds: number[]; sources: CalendarEventSource[]; line: string }[])(
    'lists the same event at another time as one plain line: $name',
    async ({ personIds, sources, line }) => {
      const later = calendarEvent({
        id: 'feed-10',
        entryId: 10,
        title: 'parent  Meeting',
        personIds,
        sources,
        start: '2026-12-15T01:00:00Z',
        end: '2026-12-15T02:00:00Z',
        timeLabel: '7:00 to 8:00',
      });
      renderModule(calendarModule, {
        at: '/calendar',
        api: {
          'GET /calendar/events': () => ({ events: [together, later] }),
          'GET /calendar/events/{id}': () => calendarEventDetail({ event: together }),
        },
      });
      await userEvent.click(await screen.findByRole('button', { name: /^Parent meeting 5:00/ }));
      const sheet = within(await screen.findByRole('dialog', { name: 'Parent meeting' }));
      expect(await sheet.findByText(/is a separate event/)).toHaveTextContent(line);
      expect(sheet.queryByText(/not merged/i)).toBeNull();
    },
  );

  it('has no separate-event line when nothing is close', async () => {
    renderModule(calendarModule, {
      at: '/calendar',
      api: {
        'GET /calendar/events': () => ({ events: [together] }),
        'GET /calendar/events/{id}': () => calendarEventDetail({ event: together }),
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: /^Parent meeting 5:00/ }));
    const sheet = within(await screen.findByRole('dialog', { name: 'Parent meeting' }));
    await sheet.findByText("On Alex's and Jo's calendars");
    expect(sheet.queryByText(/is a separate event/)).toBeNull();
  });
});

describe('the rolling month', () => {
  it('stays the calendar month unless a parent chooses rolling', async () => {
    const asked: string[] = [];
    renderModule(calendarModule, {
      at: '/calendar',
      api: {
        ...settings(),
        'GET /calendar/events': ({ query }) => {
          asked.push(`${query.get('from') ?? ''} to ${query.get('to') ?? ''}`);
          return { events: [] };
        },
      },
    });
    expect(await screen.findByText('This month')).toBeVisible();
    await waitFor(() => {
      expect(asked).toContain('2026-11-30 to 2027-01-03');
    });
    expect(screen.queryByRole('button', { name: /Earlier weeks/ })).toBeNull();
  });

  it('starts at the start of this week, runs five weeks and steps back and home', async () => {
    const asked: string[] = [];
    renderModule(calendarModule, {
      at: '/calendar',
      api: {
        ...settings('rolling'),
        'GET /calendar/events': ({ query }) => {
          asked.push(`${query.get('from') ?? ''} to ${query.get('to') ?? ''}`);
          return { events: [] };
        },
      },
    });
    const earlier = await screen.findByRole('button', { name: /Earlier weeks/ });
    // Monday Dec 14 and five weeks: to Sunday Jan 17.
    await waitFor(() => {
      expect(asked).toContain('2026-12-14 to 2027-01-17');
    });
    expect(screen.queryByText(/Showing from/)).toBeNull();
    // Home is always there, and lit while on this week.
    expect(screen.getByRole('button', { name: 'This week' })).toHaveAttribute(
      'aria-current',
      'date',
    );
    expect(screen.getByRole('button', { name: 'Later weeks' })).toBeDisabled();
    expect(screen.getByText('Rolling month')).toBeVisible();
    expect(screen.getByText('Dec 14 to Jan 17')).toBeVisible();

    await userEvent.click(earlier);
    expect(await screen.findByText('Showing from Dec 7')).toBeVisible();
    expect(asked).toContain('2026-12-07 to 2027-01-10');
    await userEvent.click(screen.getByRole('button', { name: /Earlier weeks/ }));
    expect(await screen.findByText('Showing from Nov 30')).toBeVisible();

    await userEvent.click(screen.getByRole('button', { name: 'This week' }));
    await waitFor(() => {
      expect(screen.queryByText(/Showing from/)).toBeNull();
    });
  });

  it('shows an event on two calendars once', async () => {
    renderModule(calendarModule, {
      at: '/calendar',
      api: { ...settings('rolling'), 'GET /calendar/events': () => ({ events: [together] }) },
    });
    await screen.findByRole('button', { name: /Earlier weeks/ }, { timeout: 5000 });
    expect(
      await screen.findByRole('button', { name: 'Dec 14: 1 on the calendar' }, { timeout: 5000 }),
    ).toBeVisible();
  });

  it('is chosen in Admin, Calendar and saved with the module settings', async () => {
    const saved: unknown[] = [];
    renderAdmin(calendarModule, 'calendar', {
      api: {
        ...settings(),
        'GET /calendar/feeds': () => ({ feeds: [] }),
        'PUT /modules/{id}/settings': ({ path, body }) => {
          saved.push([path['id'], body]);
          return body;
        },
      },
    });
    const choice = await screen.findByRole('combobox', { name: 'Month view' });
    expect(choice).toHaveValue('calendar');
    await userEvent.selectOptions(choice, 'Rolling');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(saved).toEqual([
        ['calendar', { settings: { monthView: 'rolling', leaveAlert: false, leaveMinutes: 30 } }],
      ]);
    });
  });
});
