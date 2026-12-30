import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useLocation } from 'react-router';
import { describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderModule';
import { renderUi } from '@/test/renderUi';
import { refuse, stubApi } from '@/test/stubApi';
import {
  calendarEvent,
  calendarEventDetail,
  calendarFeed,
  personList,
  session,
} from '@/test/wireFixtures';
import { DayTile, WeekTile } from './CalendarTiles';
import { calendarModule } from './module';

describe('CalendarPage', () => {
  it('shows today, the week and the month from the calendar', async () => {
    const asked: string[] = [];
    renderModule(calendarModule, {
      at: '/calendar',
      api: {
        'GET /calendar/events': ({ query }) => {
          asked.push(`${query.get('from') ?? ''} to ${query.get('to') ?? ''}`);
          return {
            events: [
              calendarEvent({ id: 'feed-1', title: 'Soccer practice' }),
              calendarEvent({
                id: 'feed-2',
                title: 'Busy',
                isMasked: true,
                isFamily: false,
                personIds: [1],
                start: '2026-12-16T15:30:00Z',
                end: '2026-12-16T16:15:00Z',
                timeLabel: '9:30 to 10:15',
              }),
              calendarEvent({
                id: 'feed-3',
                title: 'Grandma visits',
                isAllDay: true,
                start: '2026-12-18T06:00:00Z',
                end: '2026-12-20T06:00:00Z',
                timeLabel: 'All day',
              }),
            ],
          };
        },
      },
    });
    expect(await screen.findByRole('heading', { name: 'Calendar' })).toBeVisible();
    expect(await screen.findByText('This month')).toBeVisible();
    // Today's practice is in the day, the week and the month.
    const practices = await screen.findAllByText(/Soccer practice/);
    expect(practices.length).toBeGreaterThanOrEqual(3);
    // The week writes a timed event with when it starts.
    expect(screen.getByText('Busy 9:30')).toBeVisible();
    // An all-day visit is on both of its days, in the week and in the month,
    // and not on the day after.
    expect(screen.getAllByText('Grandma visits')).toHaveLength(4);
    // Each view asks for its own days: today, the week from today, the month.
    expect(asked).toEqual(
      expect.arrayContaining([
        '2026-12-14 to 2026-12-14',
        '2026-12-14 to 2026-12-20',
        '2026-11-30 to 2027-01-03',
      ]),
    );
  });

  it('shows what the calendar says about an event when it is pressed', async () => {
    renderModule(calendarModule, {
      at: '/calendar',
      api: {
        'GET /calendar/events': () => ({
          events: [calendarEvent({ id: 'feed-7', entryId: 7, title: 'Soccer practice' })],
        }),
        'GET /calendar/events/{id}': ({ path }) =>
          calendarEventDetail({
            event: calendarEvent({
              id: 'feed-7',
              entryId: Number(path['id']),
              title: 'Soccer practice',
            }),
          }),
      },
    });
    // The week writes it with when it starts.
    const practice = await screen.findByRole('button', { name: 'Soccer practice 5:00' });
    await userEvent.click(practice);
    const details = within(await screen.findByRole('dialog', { name: 'Soccer practice' }));
    expect(await details.findByText('Field 3')).toBeVisible();
    expect(details.getByText('Bring water')).toBeVisible();
    expect(details.getByText('Jo')).toBeVisible();
    expect(details.getByText('Going')).toBeVisible();
    expect(details.getByRole('link', { name: 'Open in Google Calendar' })).toBeVisible();
  });

  it('says so when the calendar cannot be read', async () => {
    renderModule(calendarModule, {
      at: '/calendar',
      api: { 'GET /calendar/events': () => refuse(500, 'internal error') },
    });
    const alerts = await screen.findAllByRole('alert');
    expect(alerts.length).toBeGreaterThan(0);
  });

  it('shows empty tiles, not stand-in events, when the calendar has none', async () => {
    renderModule(calendarModule, {
      at: '/calendar',
      api: { 'GET /calendar/events': () => ({ events: [] }) },
    });
    expect(await screen.findByText('This month')).toBeVisible();
    expect(screen.queryByText('Soccer practice')).not.toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('narrows the day tile to the people a parent picks in its settings', async () => {
    renderModule(calendarModule, {
      at: '/calendar',
      api: { 'GET /calendar/events': () => ({ events: [] }) },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await userEvent.click(await screen.findByRole('button', { name: "Everyone's day" }));
    await userEvent.click(
      await screen.findByRole('button', { name: "Settings for Everyone's day" }),
    );
    const panel = await screen.findByRole('dialog');
    const [first] = within(within(panel).getByRole('group', { name: 'Whose day' })).getAllByRole(
      'button',
    );
    if (!first) throw new Error('nobody to pick');
    const name = first.getAttribute('aria-label') ?? '';
    await userEvent.click(first);
    await userEvent.click(within(panel).getByRole('button', { name: 'Save' }));
    // On the tile, and in the arrange bar while it stays picked.
    expect(await screen.findAllByText(`${name}: today`)).toHaveLength(2);
    expect(
      within(screen.getByRole('toolbar', { name: 'Arranging' })).getByText(`${name}: today`),
    ).toBeVisible();
  });
});

describe('a day of the month', () => {
  // Today is Monday, Dec 14; Saturday, Jan 2 is in the grid's last week.
  const practice = calendarEvent({ id: 'feed-7', entryId: 7, title: 'Soccer practice' });
  const events = [
    practice,
    calendarEvent({
      id: 'feed-8',
      title: 'Skating',
      start: '2027-01-02T16:00:00Z',
      end: '2027-01-02T17:00:00Z',
      timeLabel: '10:00 to 11:00',
      startLabel: '10:00',
    }),
  ];

  it.each([
    { who: 'parent' as const, adds: 1 },
    { who: 'kid' as const, adds: 0 },
  ])('opens in a pop-out for a $who', async ({ who, adds }) => {
    renderModule(calendarModule, {
      at: '/calendar',
      who,
      api: { 'GET /calendar/events': () => ({ events }) },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Dec 14: 1 on the calendar' }));
    const day = within(await screen.findByRole('dialog', { name: 'Monday, December 14' }));
    expect(day.getByText('5:00')).toBeVisible();
    expect(day.getByText('Soccer practice')).toBeVisible();
    expect(day.queryAllByRole('button', { name: 'Add event' })).toHaveLength(adds);
  });

  it("shows next month's days with their events", async () => {
    renderModule(calendarModule, {
      at: '/calendar',
      api: { 'GET /calendar/events': () => ({ events }) },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Jan 2: 1 on the calendar' }));
    const day = within(await screen.findByRole('dialog', { name: 'Saturday, January 2' }));
    expect(day.getByText('Skating')).toBeVisible();
  });

  it.each([
    { press: /Soccer practice/, opens: 'Soccer practice' },
    { press: 'Add event', opens: 'Add event' },
  ])('closes for $opens when it is pressed', async ({ press, opens }) => {
    renderModule(calendarModule, {
      at: '/calendar',
      api: {
        'GET /calendar/events': () => ({ events }),
        'GET /calendar/events/{id}': () => calendarEventDetail({ event: practice }),
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Dec 14: 1 on the calendar' }));
    const day = await screen.findByRole('dialog', { name: 'Monday, December 14' });
    await userEvent.click(within(day).getByRole('button', { name: press }));
    expect(await screen.findByRole('dialog', { name: opens })).toBeVisible();
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'Monday, December 14' })).toBeNull();
    });
  });
});

describe("the month's today", () => {
  it.each([
    { at: '11 pm', serverTime: '2026-12-23T05:00:00Z', today: '22' },
    { at: 'just after midnight', serverTime: '2026-12-23T06:10:00Z', today: '23' },
    { at: 'noon', serverTime: '2026-12-22T18:00:00Z', today: '22' },
  ])("is the household's day at $at, not the browser's", async ({ serverTime, today }) => {
    renderModule(calendarModule, {
      at: '/calendar',
      api: {
        'GET /session': () => session({ serverTime }),
        'GET /calendar/events': () => ({ events: [] }),
      },
    });
    await screen.findByText('This month');
    await waitFor(() => {
      const ringed = screen.getAllByText(today);
      expect(ringed.filter((each) => each.getAttribute('aria-current') === 'date')).toHaveLength(1);
    });
  });
});

describe('a parent whose Google calendar is not connected', () => {
  // The server tells only a parent the readOnly reason; a kid is told never and lost at most.
  it.each([
    { who: 'kid' as const, notConnected: [{ personId: 1, reason: 'never' as const }] },
    { who: 'kid' as const, notConnected: [{ personId: 2, reason: 'lost' as const }] },
    { who: 'kid' as const, notConnected: [] },
    { who: 'parent' as const, notConnected: [{ personId: 1, reason: 'lost' as const }] },
    { who: 'parent' as const, notConnected: [{ personId: 1, reason: 'readOnly' as const }] },
  ])('leaves the calendar whole for a $who: $notConnected', async ({ who, notConnected }) => {
    renderModule(calendarModule, {
      at: '/calendar',
      who,
      api: {
        'GET /calendar/events': () => ({
          events: [calendarEvent({ id: 'feed-1', title: 'Soccer practice' })],
          notConnected,
        }),
      },
    });
    const shown = await screen.findAllByText('Soccer practice');
    expect(shown.length).toBeGreaterThan(0);
    expect(screen.getByText('This month')).toBeVisible();
    expect(screen.queryByText(/did not load/)).toBeNull();
  });
});

describe('back, next and Today on the Calendar page', () => {
  // Today is Monday, Dec 14 in the tests.
  it.each([
    {
      tile: 'day',
      back: 'Previous day',
      next: 'Next day',
      asks: ['2026-12-13 to 2026-12-13', '2026-12-15 to 2026-12-15'],
    },
    {
      tile: 'week',
      back: 'Last week',
      next: 'Next week',
      asks: ['2026-12-07 to 2026-12-13', '2026-12-21 to 2026-12-27'],
    },
  ])('step the $tile and Today comes home', async ({ back, next, asks }) => {
    const asked: string[] = [];
    renderModule(calendarModule, {
      at: '/calendar',
      api: {
        'GET /calendar/events': ({ query }) => {
          asked.push(`${query.get('from') ?? ''} to ${query.get('to') ?? ''}`);
          return { events: [] };
        },
      },
    });
    const todays = () => screen.getAllByRole('button', { name: 'Today' });
    await screen.findByText('This month');
    expect(todays().every((button) => button.hasAttribute('disabled'))).toBe(true);
    await userEvent.click(await screen.findByRole('button', { name: back }));
    await userEvent.click(await screen.findByRole('button', { name: next }));
    await userEvent.click(await screen.findByRole('button', { name: next }));
    await waitFor(() => {
      expect(asked).toEqual(expect.arrayContaining(asks));
    });
    const live = todays().filter((button) => !button.hasAttribute('disabled'));
    expect(live).toHaveLength(1);
    await userEvent.click(live[0] ?? document.body);
    expect(todays().every((button) => button.hasAttribute('disabled'))).toBe(true);
  });
});

describe('the day and week tiles off the Calendar page', () => {
  it.each([
    { page: 'Today', at: '/' },
    { page: "a person's page", at: '/me/1' },
  ])('on $page have no back, next or Today', async ({ at }) => {
    stubApi({ 'GET /calendar/events': () => ({ events: [] }) });
    renderUi(
      <>
        <DayTile settings={{ people: [], day: '' }} size="2x3" />
        <WeekTile />
      </>,
      { route: at, modules: [calendarModule] },
    );
    await screen.findByText("Everyone's day");
    for (const name of ['Previous day', 'Next day', 'Last week', 'Next week', 'Today']) {
      expect(screen.queryByRole('button', { name })).toBeNull();
    }
  });

  it.each([
    { name: 'today', day: '', label: "Everyone's day", asked: '2026-12-14' },
    { name: 'a set day', day: '2026-12-19', label: "Everyone's day: Dec 19", asked: '2026-12-19' },
    { name: 'a past day', day: '2026-12-10', label: "Everyone's day: Dec 10", asked: '2026-12-10' },
    { name: 'an impossible day', day: '2026-02-31', label: "Everyone's day", asked: '2026-12-14' },
    { name: 'words, not a day', day: 'soon', label: "Everyone's day", asked: '2026-12-14' },
    {
      name: 'a set day with everyone picked',
      day: '2026-12-19',
      people: [1, 2, 3, 4],
      label: "Everyone's day: Dec 19",
      asked: '2026-12-19',
    },
    {
      name: 'a set day with one picked',
      day: '2026-12-19',
      people: [2],
      label: 'Jo: Dec 19',
      asked: '2026-12-19',
    },
  ])('on $name is titled $label', async ({ day, people = [], label, asked }) => {
    const days: string[] = [];
    stubApi({
      'GET /people': () => personList(),
      'GET /calendar/events': ({ query }) => {
        days.push(query.get('from') ?? '');
        return { events: [] };
      },
    });
    renderUi(<DayTile settings={{ people, day }} size="2x3" />, {
      route: '/',
      modules: [calendarModule],
    });
    expect(await screen.findByText(label)).toBeVisible();
    expect(days).toContain(asked);
  });

  it.each([
    { name: 'today', day: '', shown: 'Mon, Dec 14, 2026' },
    { name: 'a set day', day: '2026-12-19', shown: 'Sat, Dec 19, 2026' },
  ])('starts Add event on $name', async ({ day, shown }) => {
    stubApi({
      'GET /calendar/events': () => ({ events: [] }),
      'GET /calendar/feeds': () => ({ feeds: [calendarFeed({ id: 1, canWrite: true })] }),
      'GET /session': () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' }),
    });
    renderUi(<DayTile settings={{ people: [], day }} size="2x3" />, {
      route: '/',
      modules: [calendarModule],
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Add event' }));
    const add = within(await screen.findByRole('dialog', { name: 'Add event' }));
    expect(add.getByRole('textbox', { name: 'Day' })).toHaveValue(shown);
  });
});

// Today is Monday, Dec 14 in the household's zone (UTC-6).
const whole = (id: string, title: string, kind: 'project' | 'travel' | 'goal' | 'event') =>
  calendarEvent({
    id,
    title,
    kind,
    isAllDay: true,
    start: '2026-12-14T06:00:00Z',
    end: '2026-12-15T06:00:00Z',
    timeLabel: 'All day',
  });

describe("the day tile's whole-day lines", () => {
  const all = [
    whole('project-1', 'Hosting friends', 'project'),
    whole('trip-1', 'Lake trip', 'travel'),
    whole('goal-1', 'Reading night', 'goal'),
  ];

  it.each([
    { name: 'one', events: all.slice(0, 1), shown: ['Hosting friends'], more: null },
    { name: 'two', events: all.slice(0, 2), shown: ['Hosting friends', 'Lake trip'], more: null },
    { name: 'three', events: all, shown: ['Hosting friends', 'Lake trip'], more: '+1 more' },
  ])('with $name on the day shows at most two, then a count', async ({ events, shown, more }) => {
    stubApi({ 'GET /calendar/events': () => ({ events }) });
    renderUi(<DayTile settings={{ people: [], day: '' }} size="2x3" />, {
      route: '/',
      modules: [calendarModule],
    });
    for (const title of shown) expect(await screen.findByText(title)).toBeVisible();
    expect(screen.queryByText('Reading night')).toBeNull();
    if (more === null) expect(screen.queryByText(/more$/)).toBeNull();
    else expect(screen.getByText(more)).toBeVisible();
  });
});

function Where() {
  return <p data-testid="where">{useLocation().pathname}</p>;
}

describe('a date another page put on the day', () => {
  it.each([
    { name: 'a project', id: 'project-1', page: '/boards/hosting', where: '/boards/hosting' },
    { name: 'a trip', id: 'trip-1', page: '/chores/travel', where: '/chores/travel' },
    { name: 'a goal night, which has no page yet', id: 'goal-1', page: undefined, where: '/' },
  ])('opens its page when pressed: $name', async ({ id, page, where }) => {
    const event = calendarEvent({
      id,
      title: 'The date',
      kind: 'project',
      isAllDay: true,
      start: '2026-12-14T06:00:00Z',
      end: '2026-12-15T06:00:00Z',
      timeLabel: 'All day',
      ...(page !== undefined && { page }),
    });
    stubApi({ 'GET /calendar/events': () => ({ events: [event] }) });
    renderUi(
      <>
        <DayTile settings={{ people: [], day: '' }} size="2x3" />
        <Where />
      </>,
      { route: '/', modules: [calendarModule] },
    );
    await userEvent.click(await screen.findByText('The date'));
    expect(screen.getByTestId('where')).toHaveTextContent(where);
  });
});
