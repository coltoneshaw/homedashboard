import { fireEvent, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { CalendarEvent, CalendarEventInput } from '@/lib/wire';
import { renderModule } from '@/test/renderModule';
import { refuse } from '@/test/stubApi';
import type { Stubs } from '@/test/stubApi';
import { calendarEvent, calendarEventDetail, calendarFeed } from '@/test/wireFixtures';
import { calendarModule } from './module';

// The test clock is 2026-12-14 in a zone six hours behind UTC.
const feeds = {
  'GET /calendar/feeds': () => ({
    feeds: [
      calendarFeed({ id: 1, name: 'Family' }),
      calendarFeed({ id: 2, name: 'Jo' }),
      calendarFeed({ id: 3, name: 'School', canWrite: false }),
      calendarFeed({ id: 4, name: 'Old', shows: 'hidden' }),
    ],
  }),
} satisfies Stubs;

function serving(event: CalendarEvent, more: Stubs = {}): Stubs {
  return {
    ...feeds,
    'GET /calendar/events': () => ({ events: [event] }),
    'GET /calendar/events/{id}': () => calendarEventDetail({ event }),
    ...more,
  };
}

const practice = calendarEvent({ id: 'feed-7', entryId: 7, isEditable: true });

async function openPractice() {
  await userEvent.click(await screen.findByRole('button', { name: 'Soccer practice 5:00' }));
  return within(await screen.findByRole('dialog', { name: 'Soccer practice' }));
}

describe('editing the calendar from the screen', () => {
  it('adds an event to a calendar that can be written to', async () => {
    const sent: CalendarEventInput[] = [];
    renderModule(calendarModule, {
      at: '/calendar',
      api: serving(practice, {
        'POST /calendar/events': ({ body }) => {
          sent.push(body);
          return calendarEvent({ id: 'feed-8', entryId: 8, title: body.title });
        },
      }),
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Add event' }));
    const form = within(await screen.findByRole('dialog', { name: 'Add an event' }));
    // Only a calendar that shows everything and can be written to is offered.
    const calendar = await form.findByRole('combobox', { name: 'Calendar' });
    expect(
      within(calendar)
        .getAllByRole('option')
        .map((option) => option.textContent),
    ).toEqual(['Family', 'Jo']);
    await userEvent.selectOptions(calendar, 'Jo');
    await userEvent.type(form.getByRole('textbox', { name: /Title/ }), 'Piano for Finn');
    await userEvent.type(form.getByRole('textbox', { name: 'Where' }), 'Front room');
    await userEvent.click(form.getByRole('button', { name: 'Add event' }));
    await screen.findByText('This month');
    expect(sent).toEqual([
      {
        title: 'Piano for Finn',
        feedId: 2,
        start: '2026-12-14T15:00:00.000Z',
        end: '2026-12-14T16:00:00.000Z',
        isAllDay: false,
        location: 'Front room',
        notes: '',
      },
    ]);
  });

  it('adds an all-day event that repeats, by its days', async () => {
    const sent: CalendarEventInput[] = [];
    renderModule(calendarModule, {
      at: '/calendar',
      api: serving(practice, {
        'POST /calendar/events': ({ body }) => {
          sent.push(body);
          return calendarEvent({ id: 'feed-8', entryId: 8 });
        },
      }),
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Add event' }));
    const form = within(await screen.findByRole('dialog', { name: 'Add an event' }));
    await userEvent.type(await form.findByRole('textbox', { name: /Title/ }), 'Wren at Grandma');
    await userEvent.click(form.getByRole('switch', { name: 'All day' }));
    expect(form.queryByLabelText(/Starts/)).toBeNull();
    fireEvent.change(form.getByLabelText(/Last day/), { target: { value: '2026-12-16' } });
    await userEvent.selectOptions(form.getByRole('combobox', { name: 'Repeats' }), 'Every week');
    fireEvent.change(form.getByRole('textbox', { name: /How many times/ }), {
      target: { value: '4' },
    });
    await userEvent.click(form.getByRole('button', { name: 'Add event' }));
    await screen.findByText('This month');
    expect(sent).toEqual([
      {
        title: 'Wren at Grandma',
        feedId: 1,
        start: '2026-12-14T06:00:00.000Z',
        end: '2026-12-16T06:00:00.000Z',
        isAllDay: true,
        location: '',
        notes: '',
        repeats: 'weekly',
        repeatCount: 4,
      },
    ]);
  });

  it('will not add an event that ends before it starts', async () => {
    renderModule(calendarModule, { at: '/calendar', api: serving(practice) });
    await userEvent.click(await screen.findByRole('button', { name: 'Add event' }));
    const form = within(await screen.findByRole('dialog', { name: 'Add an event' }));
    await userEvent.type(await form.findByRole('textbox', { name: /Title/ }), 'Backwards');
    fireEvent.change(form.getByLabelText(/Ends/), { target: { value: '08:00' } });
    await userEvent.click(form.getByRole('button', { name: 'Add event' }));
    expect(await form.findByText('It cannot end before it starts.')).toBeVisible();
  });

  it('changes an event where it is, and moves it when another calendar is picked', async () => {
    const sent: { id: string; series: string | null; body: CalendarEventInput }[] = [];
    renderModule(calendarModule, {
      at: '/calendar',
      api: serving(practice, {
        'PUT /calendar/events/{id}': ({ path, query, body }) => {
          sent.push({ id: path['id'] ?? '', series: query.get('series'), body });
          return practice;
        },
      }),
    });
    await userEvent.click((await openPractice()).getByRole('button', { name: 'Change' }));
    const form = within(await screen.findByRole('dialog', { name: 'Change the event' }));
    // It starts as the event is: its words and its times on the household's clock.
    expect(await form.findByRole('textbox', { name: /Title/ })).toHaveValue('Soccer practice');
    expect(form.getByLabelText(/Starts/)).toHaveValue('17:00');
    expect(form.getByLabelText(/Ends/)).toHaveValue('18:00');
    expect(form.getByRole('textbox', { name: 'Where' })).toHaveValue('Field 3');
    // A repeating event's choice is not asked of one that does not repeat.
    expect(form.queryByRole('combobox', { name: 'Change' })).toBeNull();
    expect(form.queryByRole('combobox', { name: 'Repeats' })).toBeNull();

    fireEvent.change(form.getByLabelText(/Starts/), { target: { value: '17:30' } });
    await userEvent.selectOptions(form.getByRole('combobox', { name: 'Calendar' }), 'Jo');
    await userEvent.click(form.getByRole('button', { name: 'Save' }));
    await screen.findByText('This month');
    expect(sent).toEqual([
      {
        id: '7',
        series: null,
        body: {
          title: 'Soccer practice',
          feedId: 2,
          start: '2026-12-14T23:30:00.000Z',
          end: '2026-12-15T00:00:00.000Z',
          isAllDay: false,
          location: 'Field 3',
          notes: 'Bring water',
        },
      },
    ]);
  });

  it('leaves an event on its calendar unless another is picked', async () => {
    const sent: CalendarEventInput[] = [];
    renderModule(calendarModule, {
      at: '/calendar',
      api: serving(practice, {
        'PUT /calendar/events/{id}': ({ body }) => {
          sent.push(body);
          return practice;
        },
      }),
    });
    await userEvent.click((await openPractice()).getByRole('button', { name: 'Change' }));
    const form = within(await screen.findByRole('dialog', { name: 'Change the event' }));
    await userEvent.type(await form.findByRole('textbox', { name: /Title/ }), ' for Finn');
    await userEvent.click(form.getByRole('button', { name: 'Save' }));
    await screen.findByText('This month');
    expect(sent).toHaveLength(1);
    expect(sent[0]?.title).toBe('Soccer practice for Finn');
    expect(sent[0]).not.toHaveProperty('feedId');
  });

  it('changes only one of a repeating event unless every one is chosen', async () => {
    const weekly = calendarEvent({ id: 'feed-7', entryId: 7, isEditable: true, isRepeating: true });
    const sent: (string | null)[] = [];
    renderModule(calendarModule, {
      at: '/calendar',
      api: serving(weekly, {
        'PUT /calendar/events/{id}': ({ query }) => {
          sent.push(query.get('series'));
          return weekly;
        },
      }),
    });
    for (const choice of ['Only this one', 'Every one in the series']) {
      await userEvent.click((await openPractice()).getByRole('button', { name: 'Change' }));
      const form = within(await screen.findByRole('dialog', { name: 'Change the event' }));
      // A repeating event stays on its calendar, so it cannot be moved.
      expect(await form.findByRole('combobox', { name: 'Change' })).toBeVisible();
      expect(form.queryByRole('combobox', { name: 'Calendar' })).toBeNull();
      await userEvent.selectOptions(form.getByRole('combobox', { name: 'Change' }), choice);
      await userEvent.click(form.getByRole('button', { name: 'Save' }));
      await screen.findByRole('dialog', { name: 'Soccer practice' });
      await userEvent.keyboard('{Escape}');
    }
    expect(sent).toEqual([null, 'true']);
  });

  it('asks before removing an event, and does not when the answer is no', async () => {
    const removed: string[] = [];
    renderModule(calendarModule, {
      at: '/calendar',
      api: serving(practice, {
        'DELETE /calendar/events/{id}': ({ path, query }) => {
          removed.push(`${path['id'] ?? ''} ${query.get('series') ?? 'one'}`);
        },
      }),
    });
    await userEvent.click((await openPractice()).getByRole('button', { name: 'Remove' }));
    const ask = within(await screen.findByRole('dialog', { name: 'Remove Soccer practice?' }));
    await userEvent.click(ask.getByRole('button', { name: 'Keep it' }));
    expect(removed).toEqual([]);

    await userEvent.click((await openPractice()).getByRole('button', { name: 'Remove' }));
    await userEvent.click(
      within(await screen.findByRole('dialog', { name: 'Remove Soccer practice?' })).getByRole(
        'button',
        { name: 'Remove' },
      ),
    );
    await screen.findByText('This month');
    expect(removed).toEqual(['7 one']);
  });

  it('removes every one of a repeating event when asked', async () => {
    const weekly = calendarEvent({ id: 'feed-7', entryId: 7, isEditable: true, isRepeating: true });
    const removed: string[] = [];
    renderModule(calendarModule, {
      at: '/calendar',
      api: serving(weekly, {
        'DELETE /calendar/events/{id}': ({ query }) => {
          removed.push(query.get('series') ?? 'one');
        },
      }),
    });
    await userEvent.click((await openPractice()).getByRole('button', { name: 'Remove' }));
    const ask = within(await screen.findByRole('dialog', { name: 'Remove Soccer practice?' }));
    expect(ask.getByText(/It repeats/)).toBeVisible();
    await userEvent.click(ask.getByRole('button', { name: 'Every one' }));
    await screen.findByText('This month');
    expect(removed).toEqual(['true']);
  });

  it('says what the server said when a write is refused', async () => {
    renderModule(calendarModule, {
      at: '/calendar',
      api: serving(practice, {
        'PUT /calendar/events/{id}': () => refuse(403, 'That calendar can only be read.'),
      }),
    });
    await userEvent.click((await openPractice()).getByRole('button', { name: 'Change' }));
    const form = within(await screen.findByRole('dialog', { name: 'Change the event' }));
    await userEvent.click(await form.findByRole('button', { name: 'Save' }));
    expect(await form.findByText('That calendar can only be read.')).toBeVisible();
  });

  it('offers no change or remove for an event that cannot be written to', async () => {
    renderModule(calendarModule, {
      at: '/calendar',
      api: serving(calendarEvent({ id: 'feed-7', entryId: 7, isEditable: false })),
    });
    const details = await openPractice();
    expect(await details.findByText('Field 3')).toBeVisible();
    expect(details.queryByRole('button', { name: 'Change' })).toBeNull();
    expect(details.queryByRole('button', { name: 'Remove' })).toBeNull();
  });

  it('asks the wall for a parent before it opens the form', async () => {
    renderModule(calendarModule, {
      at: '/calendar',
      who: 'wall',
      api: serving(practice),
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Add event' }));
    expect(await screen.findByRole('dialog', { name: /A parent's PIN/ })).toBeVisible();
    expect(screen.queryByRole('dialog', { name: 'Add an event' })).toBeNull();
  });
});
