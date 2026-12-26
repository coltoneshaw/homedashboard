import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { CalendarEvent, CalendarEventInput, CalendarFeed } from '@/lib/wire';
import { renderModule } from '@/test/renderModule';
import { refuse } from '@/test/stubApi';
import { calendarEvent, calendarEventDetail, calendarFeed, session } from '@/test/wireFixtures';
import { repeatOptions } from './eventDraft';
import type { WriteBlock } from './eventDraft';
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

// A calendar Add does not work on, and why, as the server says.
function blocked(writeBlock: WriteBlock | 'fromANewerServer') {
  // A newer server may send a reason this screen does not know yet.
  return Object.assign(calendarFeed({ id: 9, canWrite: false }), { writeBlock });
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
    { who: 'wall' as const, isDrawn: true },
  ])('is drawn for a $who: $isDrawn', async ({ who, isDrawn }) => {
    open({ who });
    await screen.findAllByText('This month');
    if (isDrawn) {
      // One way to add on the board: Everyone's day. The week and month tiles keep their room.
      const pluses = await screen.findAllByRole('button', { name: 'Add event' });
      expect(pluses).toHaveLength(1);
    } else {
      expect(screen.queryByRole('button', { name: 'Add event' })).toBeNull();
    }
    expect(screen.queryAllByRole('button', { name: /^Add event on/ }).length > 0).toBe(isDrawn);
  });

  it('is on the opened week too, which is where the week adds from', async () => {
    open();
    const [expand] = await screen.findAllByRole('button', { name: 'Open This week full screen' });
    if (!expand) throw new Error('This week has no expand button');
    await userEvent.click(expand);
    const sheet = within(await screen.findByRole('dialog', { name: /^This week/ }));
    expect(sheet.getByRole('button', { name: 'Add event' })).toBeVisible();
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

  it.each(repeatOptions.filter((option) => option.value !== 'never'))(
    'sends Repeat $label as $value',
    async ({ label, value }) => {
      const sent = open();
      const add = await form();
      await userEvent.type(add.getByRole('textbox', { name: 'Title' }), 'Piano');
      await userEvent.selectOptions(add.getByRole('combobox', { name: 'Repeat' }), label);
      await userEvent.click(add.getByRole('button', { name: 'Save' }));
      await waitFor(() => {
        expect(sent[0]?.body?.repeats).toBe(value);
      });
    },
  );

  it('sends no repeat for Never', async () => {
    const sent = open();
    const add = await form();
    await userEvent.type(add.getByRole('textbox', { name: 'Title' }), 'Piano');
    await userEvent.click(add.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent).toHaveLength(1);
    });
    expect(sent[0]?.body).not.toHaveProperty('repeats');
  });

  it.each([
    { what: 'an end day before the day', endDay: '2026-12-13', isSent: false },
    { what: 'the next day, across midnight', endDay: '2026-12-15', isSent: true },
  ])('with $what sends: $isSent', async ({ endDay, isSent }) => {
    const sent = open();
    const add = await form();
    await userEvent.type(add.getByRole('textbox', { name: 'Title' }), 'Night drive');
    const end = add.getByRole('textbox', { name: /End day/ });
    await userEvent.clear(end);
    await userEvent.type(end, endDay);
    await userEvent.tab();
    await userEvent.click(add.getByRole('button', { name: 'Save' }));
    if (isSent) {
      await waitFor(() => {
        expect(sent[0]?.body).toMatchObject({
          start: '2026-12-14T17:00:00Z',
          end: '2026-12-15T18:00:00Z',
        });
      });
    } else {
      expect(await add.findByText('It cannot end before it starts.')).toBeVisible();
      expect(sent).toEqual([]);
    }
  });

  it("shows the server's 422 sentence in the form", async () => {
    open({ answer: () => refuse(422, 'It cannot end before it starts.') });
    const add = await form();
    await userEvent.type(add.getByRole('textbox', { name: 'Title' }), 'Dentist');
    await userEvent.click(add.getByRole('button', { name: 'Save' }));
    expect(await add.findByText('It cannot end before it starts.')).toBeVisible();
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
    {
      block: 'readOnlyGrant' as const,
      sentence: 'Google lets the wall read only.',
      link: { name: 'Reconnect', href: '/admin/integrations' },
      hint: 'Connect again and check the box that lets it change events.',
    },
    {
      block: 'readOnlyCalendar' as const,
      sentence: 'Google lets the wall read these calendars only.',
      link: { name: 'Admin, Calendar', href: '/admin/calendar' },
      hint: undefined,
    },
    {
      block: 'notShown' as const,
      sentence: 'These calendars are hidden on the wall.',
      link: { name: 'Admin, Calendar', href: '/admin/calendar' },
      hint: undefined,
    },
    {
      block: 'private' as const,
      sentence: 'These calendars are kept private on the wall.',
      link: { name: 'Admin, Calendar', href: '/admin/calendar' },
      hint: undefined,
    },
    {
      block: 'notConnected' as const,
      sentence: 'Google is not connected.',
      link: { name: 'Connect', href: '/admin/integrations' },
      hint: undefined,
    },
    {
      block: 'fromANewerServer' as const,
      sentence: 'Google or the wall does not allow adding here.',
      link: { name: 'Admin, Calendar', href: '/admin/calendar' },
      hint: undefined,
    },
  ])('says why there is no calendar to add to: $block', async ({ block, sentence, link, hint }) => {
    open({ feeds: [blocked(block)] });
    const add = await form();
    expect(await add.findByText('No calendar to add to.')).toBeVisible();
    expect(add.getByText(sentence)).toBeVisible();
    if (hint) expect(add.getByText(hint)).toBeVisible();
    else expect(add.queryByText(/check the box/)).toBeNull();
    expect(add.getByRole('link', { name: link.name })).toHaveAttribute('href', link.href);
    expect(add.queryByRole('button', { name: 'Save' })).toBeNull();
  });

  it('says each reason once, Google first, and one link to a place', async () => {
    open({
      feeds: [
        blocked('private'),
        blocked('notShown'),
        blocked('readOnlyGrant'),
        blocked('private'),
      ],
    });
    const add = await form();
    await add.findByText('No calendar to add to.');
    expect(add.getAllByText(/^(Google|These)/).map((each) => each.textContent)).toEqual([
      'Google lets the wall read only.',
      'These calendars are hidden on the wall.',
      'These calendars are kept private on the wall.',
    ]);
    expect(add.getAllByRole('link').map((each) => each.textContent)).toEqual([
      'Reconnect',
      'Admin, Calendar',
    ]);
  });

  it('says a reason it does not know last, beside the ones it does', async () => {
    open({ feeds: [blocked('fromANewerServer'), blocked('readOnlyCalendar')] });
    const add = await form();
    await add.findByText('No calendar to add to.');
    expect(add.getAllByText(/^Google/).map((each) => each.textContent)).toEqual([
      'Google lets the wall read these calendars only.',
      'Google or the wall does not allow adding here.',
    ]);
  });

  it('offers only the calendars Add works on', async () => {
    const sent = open({ feeds: [blocked('readOnlyCalendar'), calendarFeed({ id: 4 })] });
    const add = await form();
    await userEvent.type(add.getByRole('textbox', { name: 'Title' }), 'Dentist');
    await userEvent.click(add.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent[0]?.body?.feedId).toBe(4);
    });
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

describe("an event's sheet", () => {
  it.each([
    {
      what: 'a health event with no repeats and no guests',
      event: calendarEvent({ title: 'Soccer practice', isHealth: true, entryId: 3 }),
      detail: { guests: [] },
    },
    {
      what: 'an event whose people have all left the family',
      event: calendarEvent({
        title: 'Soccer practice',
        entryId: 5,
        personIds: [],
        isFamily: false,
        sources: [{ feedId: 9, feedName: 'Book club' }],
      }),
      detail: {},
    },
  ])('for $what says no blank repeats and no face', async ({ event, detail }) => {
    renderModule(calendarModule, {
      at: '/calendar',
      api: {
        'GET /calendar/events': () => ({ events: [event] }),
        'GET /calendar/events/{id}': () => calendarEventDetail({ event, ...detail }),
      },
    });
    const sheet = await details();
    expect(await sheet.findByText('When')).toBeVisible();
    expect(sheet.queryByText(/^Repeats/)).toBeNull();
    expect(sheet.queryAllByRole('img')).toHaveLength(0);
  });
});

describe('who sees an event', () => {
  it.each([
    { seenBy: { audience: 'everyone' as const, personIds: [] }, says: 'Everyone sees this' },
    { seenBy: { audience: 'parents' as const, personIds: [] }, says: 'Only parents see this' },
    {
      seenBy: { audience: 'people' as const, personIds: [3, 4] },
      says: 'Parents, Fi and Wren see this',
    },
    {
      seenBy: { audience: 'people' as const, personIds: [3, 99] },
      says: 'Parents and Fi see this',
    },
    {
      seenBy: { audience: 'people' as const, personIds: [] },
      says: 'Parents see this',
    },
  ])('says $says', async ({ seenBy, says }) => {
    const event = calendarEvent({ title: 'Soccer practice', entryId: 5 });
    renderModule(calendarModule, {
      at: '/calendar',
      api: {
        'GET /calendar/events': () => ({ events: [event] }),
        'GET /calendar/events/{id}': () => calendarEventDetail({ event, seenBy }),
      },
    });
    const sheet = await details();
    expect(await sheet.findByText(says)).toBeVisible();
  });
});

describe('an event a parent can change', () => {
  it.each([
    { who: 'parent' as const, event: editable, isDrawn: true },
    { who: 'parent' as const, event: calendarEvent({ entryId: 7 }), isDrawn: false },
    { who: 'wall' as const, event: editable, isDrawn: true },
    { who: 'kid' as const, event: editable, isDrawn: false },
  ])('draws Edit and Delete for a $who: $isDrawn', async ({ who, event, isDrawn }) => {
    open({ who, events: [event] });
    const sheet = await details();
    await sheet.findByText('Field 3');
    expect(sheet.queryByRole('button', { name: 'Edit' }) !== null).toBe(isDrawn);
    expect(sheet.queryByRole('button', { name: 'Delete' }) !== null).toBe(isDrawn);
  });

  const merged = calendarEvent({
    entryId: 7,
    isEditable: true,
    sources: [
      { feedId: 1, feedName: 'Family' },
      { feedId: 2, feedName: 'jo@home', personId: 2 },
    ],
  });
  const soccer = {
    title: 'Soccer game',
    start: '2026-12-14T23:00:00Z',
    end: '2026-12-15T00:00:00Z',
    isAllDay: false,
  };
  it.each([
    { what: 'one event', event: editable, pick: null, series: null, body: soccer },
    {
      what: 'this one of a series',
      event: repeating,
      pick: 'This one',
      series: null,
      body: soccer,
    },
    { what: 'every one', event: repeating, pick: 'Every one', series: 'true', body: soccer },
    {
      what: 'a merged event, on its own calendar',
      event: merged,
      pick: null,
      series: null,
      body: soccer,
    },
    {
      what: 'a three-day all-day event, still three days',
      event: calendarEvent({
        entryId: 7,
        isEditable: true,
        isAllDay: true,
        start: '2026-12-14T06:00:00Z',
        end: '2026-12-17T06:00:00Z',
      }),
      pick: null,
      series: null,
      body: {
        title: 'Soccer game',
        start: '2026-12-14T06:00:00Z',
        end: '2026-12-16T06:00:00Z',
        isAllDay: true,
      },
    },
    {
      what: 'an event from 11 pm to 1 am',
      event: calendarEvent({
        entryId: 7,
        isEditable: true,
        start: '2026-12-15T05:00:00Z',
        end: '2026-12-15T07:00:00Z',
      }),
      pick: null,
      series: null,
      body: {
        title: 'Soccer game',
        start: '2026-12-15T05:00:00Z',
        end: '2026-12-15T07:00:00Z',
        isAllDay: false,
      },
    },
  ])('saves an edit of $what, with no calendar sent', async ({ event, pick, series, body }) => {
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
      expect(sent).toEqual([{ route: 'PUT 7', series, body }]);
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

  it('sends one delete for a double tap on Every one', async () => {
    const sent = open({ events: [repeating] });
    const sheet = await details();
    await userEvent.click(await sheet.findByRole('button', { name: 'Delete' }));
    await userEvent.dblClick(await screen.findByRole('button', { name: 'Every one' }));
    await waitFor(() => {
      expect(sent).toHaveLength(1);
    });
    expect(sent).toEqual([{ route: 'DELETE 7', series: 'true' }]);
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

// The calendars are a parent's to read, as on the server: a parent_needed 403 until one is in.
function wall() {
  const asked = { feeds: 0 };
  const sent: Sent[] = [];
  let isParent = false;
  const parent = session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });
  renderModule(calendarModule, {
    at: '/calendar',
    who: 'wall',
    api: {
      'GET /session': () => (isParent ? parent : session()),
      'POST /session/pin': () => {
        isParent = true;
        return parent;
      },
      'GET /calendar/events': () => ({ events: [] }),
      'GET /calendar/feeds': () => {
        asked.feeds += 1;
        return isParent ? { feeds: writable } : refuse(403, 'This needs a parent.');
      },
      'POST /calendar/events': ({ body }) => {
        sent.push({ route: 'POST', series: null, body });
        return calendarEvent({ title: body.title });
      },
    },
  });
  return { asked, sent };
}

async function addEvent() {
  const [plus] = await screen.findAllByRole('button', { name: 'Add event' });
  if (!plus) throw new Error('no Add event');
  await userEvent.click(plus);
}

describe('at the bare wall', () => {
  it('asks for a parent first, then opens the form with its calendars and saves', async () => {
    const { asked, sent } = wall();
    await addEvent();
    const gate = within(await screen.findByRole('dialog', { name: "Parent's PIN" }));
    expect(screen.queryByRole('dialog', { name: 'Add event' })).toBeNull();
    expect(asked.feeds).toBe(0);
    for (const digit of '1234') await userEvent.click(gate.getByRole('button', { name: digit }));
    await userEvent.click(gate.getByRole('button', { name: 'OK' }));
    const add = within(await screen.findByRole('dialog', { name: 'Add event' }));
    await userEvent.type(add.getByRole('textbox', { name: 'Title' }), 'Dentist');
    await userEvent.click(add.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent).toHaveLength(1);
    });
  });

  it('leaves no form and asks for no calendars when the pad is closed', async () => {
    const { asked } = wall();
    await addEvent();
    await screen.findByRole('dialog', { name: "Parent's PIN" });
    await userEvent.keyboard('{Escape}');
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: "Parent's PIN" })).toBeNull();
    });
    expect(screen.queryByRole('dialog', { name: 'Add event' })).toBeNull();
    expect(asked.feeds).toBe(0);
  });
});
