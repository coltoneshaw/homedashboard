import { screen, waitFor, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import { dayItem, dayLink, personDay } from '@/test/wireFixtures';
import type { DayItem } from '@/lib/wire';
import { meModule } from './module';

// The default clock is Monday, December 14, 2026, 10:05 in the household's zone.
const D = '2026-12-14';
const at = (hour: number, day = D) => `${day}T${String(hour).padStart(2, '0')}:00:00-06:00`;

const timed = (id: string, title: string, from: string, to?: string): DayItem =>
  dayItem({
    id,
    title,
    startsAt: from,
    ...(to !== undefined && { endsAt: to }),
    link: dayLink({ module: 'calendar', id }),
  });

function show(
  items: DayItem[],
  options: { isMore?: boolean; personId?: number; day?: () => Response } = {},
) {
  const { isMore = false, personId = 2, day } = options;
  const asked: string[] = [];
  renderModule(meModule, {
    at: `/me/${String(personId)}`,
    who: 'parent',
    api: {
      'GET /today/day': ({ query }) => {
        asked.push(query.get('personId') ?? '');
        return day ? day() : personDay({ items, isMoreForParents: isMore });
      },
    },
  });
  return asked;
}

const tile = async () => {
  const found = await screen.findByText('My day');
  const element = found.closest('[data-tile]');
  if (!(element instanceof HTMLElement)) throw new TypeError('no tile');
  return within(element);
};

const rows = (mine: Awaited<ReturnType<typeof tile>>) =>
  mine.getAllByText(/^(All day|\d+:\d\d)/).map((each) => each.textContent);

describe('My day', () => {
  it('lists all-day first, then by the clock, with what is over left to a line of words', async () => {
    show([
      dayItem({
        id: 'h',
        title: 'Holiday',
        isAllDay: true,
        startsAt: at(0),
        endsAt: at(0, '2026-12-15'),
        link: dayLink({ module: 'calendar', id: 'h' }),
      }),
      timed('a', 'Dentist', at(9), at(10)),
      timed('b', 'Lunch', at(12), at(13)),
    ]);
    const mine = await tile();
    await mine.findByText('Lunch');
    expect(rows(mine)).toEqual(['All day', '12:00 to 1:00']);
    expect(mine.getByText('1 earlier')).toBeVisible();
  });

  it.each([
    { name: 'now', title: 'Standup', from: at(10), to: at(11), shown: ['Now'], gone: ['Next'] },
    { name: 'next', title: 'Lunch', from: at(12), to: at(13), shown: ['Next'], gone: ['Now'] },
    { name: 'over', title: 'Dentist', from: at(9), to: at(10), shown: [], gone: ['Now', 'Next'] },
    {
      name: 'all day',
      title: 'Holiday',
      from: at(0),
      to: at(0, '2026-12-15'),
      allDay: true,
      shown: [],
      gone: ['Now', 'Next'],
    },
  ])('marks $name', async ({ title, from, to, shown, gone, allDay }) => {
    show([
      dayItem({
        id: 'x',
        title,
        startsAt: from,
        endsAt: to,
        isAllDay: allDay === true,
        link: dayLink({ module: 'calendar', id: 'x' }),
      }),
    ]);
    const mine = await tile();
    const row = await mine.findByRole('button', { name: new RegExp(title) });
    for (const word of shown) expect(within(row).getByText(word)).toBeVisible();
    for (const word of gone) expect(within(row).queryByText(word)).toBeNull();
  });

  it.each([
    { name: 'began yesterday', from: at(22, '2026-12-13'), to: at(7), words: '12:00 to 7:00' },
    {
      name: 'runs into tomorrow',
      from: at(23),
      to: at(2, '2026-12-15'),
      words: '11:00 to 12:00',
    },
  ])('clips an event that $name to today', async ({ from, to, words }) => {
    show([timed('x', 'Overnight', from, to)]);
    const mine = await tile();
    expect(await mine.findByText(words)).toBeVisible();
  });

  it.each([
    {
      name: 'a dinner the person cooks',
      item: { isCook: true, cookPersonId: 2 },
      says: 'You cook',
    },
    {
      name: 'a dinner someone else cooks',
      item: { isCook: false, cookPersonId: 1 },
      says: 'Alex cooks',
    },
  ])('says who cooks for $name', async ({ item, says }) => {
    // A dinner has no end.
    const { endsAt: _end, ...dinner } = dayItem({
      kind: 'dinner',
      id: '2026-12-14',
      title: 'Tacos',
      startsAt: at(18),
      personIds: [],
      link: dayLink({ module: 'meals', id: D }),
      ...item,
    });
    show([dinner]);
    const mine = await tile();
    expect(await mine.findByText(says)).toBeVisible();
    expect(mine.getByText('6:00')).toBeVisible();
  });

  it('shows a masked item as plain Busy, not a button, beside one that opens', async () => {
    show([
      dayItem({ id: 'm', title: 'Busy', feedName: 'Busy', startsAt: at(14), endsAt: at(15) }),
      timed('a', 'Lunch', at(12), at(13)),
    ]);
    const mine = await tile();
    expect(await mine.findByText('Busy')).toBeVisible();
    expect(mine.queryByRole('button', { name: /Busy/ })).toBeNull();
    expect(mine.getByRole('button', { name: /Lunch/ })).toBeVisible();
  });

  it.each([
    {
      name: 'some are over and some are to come',
      items: [
        timed('a', 'Dentist', at(8), at(9)),
        timed('b', 'Gym', at(9), at(10)),
        timed('c', 'Lunch', at(12), at(13)),
      ],
      shown: ['12:00 to 1:00'],
      earlier: '2 earlier',
    },
    {
      name: 'all are over',
      items: [timed('a', 'Dentist', at(8), at(9)), timed('b', 'Gym', at(9), at(10))],
      shown: ['8:00 to 9:00', '9:00 to 10:00'],
      earlier: undefined,
    },
  ])('keeps what is next in view when $name', async ({ items, shown, earlier }) => {
    show(items);
    const mine = await tile();
    await mine.findByText(shown[0] ?? '');
    expect(rows(mine)).toEqual(shown);
    if (earlier === undefined) expect(mine.queryByText(/earlier$/)).toBeNull();
    else expect(mine.getByText(earlier)).toBeVisible();
  });

  it('says Nothing today when the day is empty', async () => {
    show([]);
    expect(await screen.findByText('Nothing today')).toBeVisible();
  });

  it('says there is more for the parents', async () => {
    show([timed('a', 'Lunch', at(12), at(13))], { isMore: true });
    expect(await screen.findAllByText(/More for parents/)).not.toHaveLength(0);
  });

  it('shows a failure, and asks for the person whose page it is', async () => {
    const asked = show([], { personId: 2, day: () => refuse(500, 'Nope') });
    await waitFor(() => {
      expect(asked).toContain('2');
    });
    expect(await screen.findAllByRole('alert')).not.toHaveLength(0);
  });
});

describe("What's next", () => {
  it.each([
    {
      name: 'the next timed item, past the all-day one',
      items: [
        dayItem({
          id: 'h',
          title: 'Holiday',
          isAllDay: true,
          startsAt: at(0),
          endsAt: at(0, '2026-12-15'),
        }),
        timed('b', 'Lunch', at(12), at(13)),
      ],
      title: 'Lunch',
      when: 'at 12:00',
    },
    {
      name: 'nothing when all is over',
      items: [timed('a', 'Dentist', at(9), at(10))],
      title: 'No more events',
      when: 'Nothing else on the calendar',
    },
  ])('shows $name', async ({ items, title, when }) => {
    show(items, { personId: 3 });
    expect(await screen.findByRole('heading', { name: title })).toBeVisible();
    expect(screen.getByRole('heading', { name: when })).toBeVisible();
  });
});
