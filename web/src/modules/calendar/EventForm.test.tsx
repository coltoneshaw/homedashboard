import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { CalendarEvent, CalendarEventInput, CalendarFeed } from '@/lib/wire';
import { renderModule } from '@/test/renderModule';
import { refuse } from '@/test/stubApi';
import { calendarEvent, calendarEventDetail, calendarFeed } from '@/test/wireFixtures';
import { calendarModule } from './module';

// Today is Monday, Dec 14, 10:05 in Chicago in the tests.
const writable = [calendarFeed({ id: 1, name: 'Family' })];

interface Sent {
  route: string;
  series: string | null;
  body?: CalendarEventInput;
}

function open({
  who = 'parent' as const,
  feeds = writable,
  events = [] as CalendarEvent[],
  answer,
}: {
  who?: 'parent' | 'kid' | 'wall';
  feeds?: CalendarFeed[];
  events?: CalendarEvent[];
  answer?: () => Response;
} = {}) {
  const sent: Sent[] = [];
  renderModule(calendarModule, {
    at: '/calendar',
    who,
    api: {
      'GET /calendar/events': () => ({ events }),
      'GET /calendar/feeds': () => ({ feeds }),
      'GET /calendar/events/{id}': () =>
        calendarEventDetail({ event: events[0] ?? calendarEvent() }),
      'POST /calendar/events': ({ body }) => {
        sent.push({ route: 'POST', series: null, body });
        return answer ? answer() : calendarEvent({ title: body.title });
      },
      'PUT /calendar/events/{id}': ({ path, query, body }) => {
        sent.push({ route: `PUT ${path['id'] ?? ''}`, series: query.get('series'), body });
        return answer ? answer() : calendarEvent({ title: body.title });
      },
      'DELETE /calendar/events/{id}': ({ path, query }) => {
        sent.push({ route: `DELETE ${path['id'] ?? ''}`, series: query.get('series') });
        return answer ? answer() : new Response(null, { status: 204 });
      },
    },
  });
  return sent;
}

async function form() {
  const [plus] = await screen.findAllByRole('button', { name: 'Add event' });
  if (!plus) throw new Error('no Add event');
  await userEvent.click(plus);
  return within(await screen.findByRole('dialog', { name: 'Add event' }));
}

describe('Add event', () => {
  it.each([
    { who: 'parent' as const, isDrawn: true },
    { who: 'kid' as const, isDrawn: false },
    { who: 'wall' as const, isDrawn: false },
  ])('is drawn for a $who: $isDrawn', async ({ who, isDrawn }) => {
    open({ who });
    await screen.findAllByText('This month');
    if (isDrawn) {
      const pluses = await screen.findAllByRole('button', { name: 'Add event' });
      expect(pluses).toHaveLength(3);
    } else {
      expect(screen.queryByRole('button', { name: 'Add event' })).toBeNull();
    }
    expect(screen.queryAllByRole('button', { name: /^Add event on/ }).length > 0).toBe(isDrawn);
  });

  it.each([
    {
      what: 'a timed event, at the next hour',
      allDay: false,
      body: {
        feedId: 1,
        title: 'Dentist',
        start: '2026-12-14T17:00:00Z',
        end: '2026-12-14T18:00:00Z',
        isAllDay: false,
      },
    },
    {
      what: 'an all-day event',
      allDay: true,
      body: {
        feedId: 1,
        title: 'Dentist',
        start: '2026-12-14T06:00:00Z',
        end: '2026-12-14T06:00:00Z',
        isAllDay: true,
      },
    },
  ])('sends $what', async ({ allDay, body }) => {
    const sent = open();
    const add = await form();
    await userEvent.type(add.getByRole('textbox', { name: 'Title' }), 'Dentist');
    if (allDay) await userEvent.click(add.getByRole('switch', { name: 'All day' }));
    await userEvent.click(add.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent).toEqual([{ route: 'POST', series: null, body }]);
    });
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'Add event' })).toBeNull();
    });
  });

  it('opens on the day tapped in the month, at 9', async () => {
    const sent = open();
    await userEvent.click(await screen.findByRole('button', { name: 'Add event on Dec 20' }));
    const add = within(await screen.findByRole('dialog', { name: 'Add event' }));
    await userEvent.type(add.getByRole('textbox', { name: 'Title' }), 'Party');
    await userEvent.click(add.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent[0]?.body?.start).toBe('2026-12-20T15:00:00Z');
    });
  });

  it("shows the server's sentence and keeps what was typed", async () => {
    open({ answer: () => refuse(502, 'Google Calendar did not answer.') });
    const add = await form();
    await userEvent.type(add.getByRole('textbox', { name: 'Title' }), 'Dentist');
    await userEvent.click(add.getByRole('button', { name: 'Save' }));
    expect(await add.findByText('Google Calendar did not answer.')).toBeVisible();
    expect(add.getByRole('textbox', { name: 'Title' })).toHaveValue('Dentist');
  });

  it.each([
    { what: 'none can be written', feeds: [calendarFeed({ canWrite: false })] },
    { what: 'none shows everything', feeds: [calendarFeed({ shows: 'busy' })] },
  ])('says there is no calendar to add to when $what', async ({ feeds }) => {
    open({ feeds });
    const add = await form();
    expect(await add.findByText('No calendar to add to.')).toBeVisible();
    expect(add.getByRole('link', { name: 'Admin, Calendar' })).toHaveAttribute(
      'href',
      '/admin/calendar',
    );
    expect(add.queryByRole('button', { name: 'Save' })).toBeNull();
  });
});

const editable = calendarEvent({ entryId: 7, isEditable: true });
const repeating = calendarEvent({ entryId: 7, isEditable: true, isRepeating: true });

async function details() {
  const [line] = await screen.findAllByRole('button', { name: /Soccer practice/ });
  if (!line) throw new Error('no event');
  await userEvent.click(line);
  return within(await screen.findByRole('dialog', { name: 'Soccer practice' }));
}

describe('an event a parent can change', () => {
  it.each([
    { who: 'parent' as const, event: editable, isDrawn: true },
    { who: 'parent' as const, event: calendarEvent({ entryId: 7 }), isDrawn: false },
    { who: 'kid' as const, event: editable, isDrawn: false },
  ])('draws Edit and Delete for a $who: $isDrawn', async ({ who, event, isDrawn }) => {
    open({ who, events: [event] });
    const sheet = await details();
    await sheet.findByText('Field 3');
    expect(sheet.queryByRole('button', { name: 'Edit' }) !== null).toBe(isDrawn);
    expect(sheet.queryByRole('button', { name: 'Delete' }) !== null).toBe(isDrawn);
  });

  it.each([
    { event: editable, pick: null, series: null },
    { event: repeating, pick: 'This one', series: null },
    { event: repeating, pick: 'Every one', series: 'true' },
  ])('saves an edit, asking which: $pick', async ({ event, pick, series }) => {
    const sent = open({ events: [event] });
    const sheet = await details();
    await userEvent.click(await sheet.findByRole('button', { name: 'Edit' }));
    const edit = within(await screen.findByRole('dialog', { name: 'Edit event' }));
    const title = edit.getByRole('textbox', { name: 'Title' });
    await userEvent.clear(title);
    await userEvent.type(title, 'Soccer game');
    await userEvent.click(edit.getByRole('button', { name: 'Save' }));
    if (pick) await userEvent.click(await screen.findByRole('button', { name: pick }));
    await waitFor(() => {
      expect(sent).toEqual([
        {
          route: 'PUT 7',
          series,
          body: {
            feedId: 1,
            title: 'Soccer game',
            start: '2026-12-14T23:00:00Z',
            end: '2026-12-15T00:00:00Z',
            isAllDay: false,
          },
        },
      ]);
    });
  });

  it.each([
    { event: editable, pick: 'Delete', series: null },
    { event: repeating, pick: 'This one', series: null },
    { event: repeating, pick: 'Every one', series: 'true' },
  ])('deletes, asking which: $pick', async ({ event, pick, series }) => {
    const sent = open({ events: [event] });
    const sheet = await details();
    await userEvent.click(await sheet.findByRole('button', { name: 'Delete' }));
    const asked = await screen.findAllByRole('button', { name: pick });
    const last = asked.at(-1);
    if (!last) throw new Error(`no ${pick}`);
    await userEvent.click(last);
    await waitFor(() => {
      expect(sent).toEqual([{ route: 'DELETE 7', series }]);
    });
  });

  it("shows the server's sentence when a delete is refused", async () => {
    open({ events: [editable], answer: () => refuse(502, 'Google Calendar did not answer.') });
    const sheet = await details();
    await userEvent.click(await sheet.findByRole('button', { name: 'Delete' }));
    const asked = await screen.findAllByRole('button', { name: 'Delete' });
    const last = asked.at(-1);
    if (!last) throw new Error('no Delete');
    await userEvent.click(last);
    expect(await screen.findByText('Google Calendar did not answer.')).toBeVisible();
  });
});
